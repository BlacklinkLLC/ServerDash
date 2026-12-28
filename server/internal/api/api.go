// Package api wires up ServerDash's HTTP and WebSocket endpoints.
package api

import (
	"encoding/json"
	"log"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"serverdash/internal/alerts"
	"serverdash/internal/auth"
	"serverdash/internal/automation"
	"serverdash/internal/cluster"
	"serverdash/internal/config"
	"serverdash/internal/containers"
	"serverdash/internal/history"
	"serverdash/internal/kubernetes"
	"serverdash/internal/plugins"
	"serverdash/internal/sso"
	"serverdash/internal/store"
	"serverdash/internal/system"
)

type Server struct {
	cfg        config.Config
	docker     *containers.Client
	store      *store.Store
	kube       *kubernetes.Client
	automation *automation.Runner
	sampler    *system.Sampler
	history    *history.Recorder
	alerts     *alerts.Manager
	sso        *sso.Manager
	waiting    waitingRoom

	routes         *auditedMux
	anon           anonLimit
	guesses        guessLimit
	steps          steps
	accessSeen     sync.Map // identity -> when its sign-in was last logged
	avatarSeen     sync.Map // user id -> when their picture was last fetched
	trustedProxies []netip.Prefix
	agent          *cluster.Agent
	plugins        *plugins.Manager
	upgrader       websocket.Upgrader
}

func New(cfg config.Config, docker *containers.Client, st *store.Store, kube *kubernetes.Client, runner *automation.Runner, sampler *system.Sampler, agent *cluster.Agent, pm *plugins.Manager) *Server {
	return &Server{
		plugins:    pm,
		sampler:    sampler,
		agent:      agent,
		sso:        sso.Fixed(nil, nil),
		cfg:        cfg,
		docker:     docker,
		store:      st,
		kube:       kube,
		automation: runner,
		upgrader: websocket.Upgrader{
			// Already done, for every route, by withOriginCheck.
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

// SetHistory lets the API serve saved metrics as well as the last hour.
func (s *Server) SetHistory(h *history.Recorder) { s.history = h }

// SetTrustedProxies names the proxies whose X-Forwarded-For is believed.
func (s *Server) SetTrustedProxies(p []netip.Prefix) { s.trustedProxies = p }

func (s *Server) SetSSO(m *sso.Manager) { s.sso = m }

func (s *Server) SetAlerts(a *alerts.Manager) { s.alerts = a }

// publicPaths bypass authentication entirely: health checks; the two
// endpoints that exist specifically to let an unauthenticated caller become
// authenticated (first-run setup, login); and branding (read-only), so the
// setup/login screens can render the operator's app name and logo before
// anyone has signed in. Keyed by "METHOD /path" (not bare path) so a route
// with both a public GET and an admin-only PUT/POST on the same path — like
// /api/settings — only exposes the read.
var publicPaths = map[string]bool{
	"GET /api/health":                 true,
	"GET /api/setup/status":           true,
	"POST /api/setup":                 true,
	"POST /api/auth/login":            true,
	"POST /api/auth/two-step":         true,
	"GET /api/settings":               true,
	"GET /api/branding/logo":          true,
	"GET /api/branding/logo-light":    true,
	"GET /api/branding/favicon":       true,
	"GET /api/branding/sign-in-image": true,
	// Cluster: authenticated by a single-use join token / node secret
	// instead of a session.
	"POST /api/cluster/register":  true,
	"POST /api/cluster/heartbeat": true,
	"GET /api/auth/providers":     true,
	"GET /api/auth/oidc/login":    true,
	"GET " + sso.CallbackPath:     true,
}

func (s *Server) Routes() http.Handler {
	mux := &auditedMux{ServeMux: http.NewServeMux(), s: s, access: map[string]access{}}
	s.routes = mux

	mux.HandleFunc("GET /api/health", public, s.handleHealth)

	// --- Auth / setup ---
	mux.HandleFunc("GET /api/setup/status", public, s.handleSetupStatus)
	mux.HandleFunc("POST /api/setup", public, s.handleSetup)
	mux.HandleFunc("POST /api/auth/login", public, s.handleLogin)
	mux.HandleFunc("POST /api/auth/two-step", public, s.handleSecondStep)
	mux.HandleFunc("POST /api/auth/logout", anyUser, s.handleLogout)
	mux.HandleFunc("GET /api/auth/me", anyUser, s.handleMe)
	mux.HandleFunc("GET /api/auth/providers", public, s.handleAuthProviders)
	mux.HandleFunc("GET /api/auth/oidc/login", public, s.handleOIDCLogin)
	mux.HandleFunc("GET "+sso.CallbackPath, public, s.handleOIDCCallback)

	// --- Users ---
	mux.HandleFunc("GET /api/identities", store.PermUsersManage, s.handleListIdentities)
	mux.HandleFunc("POST /api/identities/{id}/approve", store.PermUsersManage, s.handleApproveIdentity)
	mux.HandleFunc("DELETE /api/identities/{id}", store.PermUsersManage, s.handleDeleteIdentity)
	mux.HandleFunc("GET /api/roles", store.PermUsersManage, s.handleListRoles)
	mux.HandleFunc("POST /api/roles", store.PermUsersManage, s.handleCreateRole)
	mux.HandleFunc("PUT /api/roles/{id}", store.PermUsersManage, s.handleUpdateRole)
	mux.HandleFunc("DELETE /api/roles/{id}", store.PermUsersManage, s.handleDeleteRole)
	mux.HandleFunc("GET /api/users", store.PermUsersManage, s.handleListUsers)
	mux.HandleFunc("POST /api/users", store.PermUsersManage, s.handleCreateUser)
	mux.HandleFunc("PUT /api/users/{id}/role", store.PermUsersManage, s.handleSetUserRole)
	mux.HandleFunc("PUT /api/users/{id}/password", store.PermUsersManage, s.handleSetUserPassword)
	mux.HandleFunc("DELETE /api/users/{id}", store.PermUsersManage, s.handleDeleteUser)
	mux.HandleFunc("DELETE /api/users/{id}/sessions", store.PermUsersManage, s.handleEndUserSessions)
	mux.HandleFunc("DELETE /api/users/{id}/two-step", store.PermUsersManage, s.handleRemoveUserTwoStep)

	// --- Your own sign-in: devices and the second step ---
	mux.HandleFunc("GET /api/profile/sessions", anyUser, s.handleListSessions)
	mux.HandleFunc("DELETE /api/profile/sessions", anyUser, s.handleEndOtherSessions)
	mux.HandleFunc("DELETE /api/profile/sessions/{id}", anyUser, s.handleEndSession)
	mux.HandleFunc("GET /api/profile/two-step", anyUser, s.handleGetTwoStep)
	mux.HandleFunc("POST /api/profile/two-step/app", anyUser, s.handleStartApp)
	mux.HandleFunc("POST /api/profile/two-step/app/confirm", anyUser, s.handleConfirmApp)
	mux.HandleFunc("POST /api/profile/two-step/passkey", anyUser, s.handleStartPasskey)
	mux.HandleFunc("POST /api/profile/two-step/passkey/confirm", anyUser, s.handleConfirmPasskey)
	mux.HandleFunc("POST /api/profile/two-step/recovery", anyUser, s.handleNewRecoveryCodes)
	mux.HandleFunc("POST /api/profile/two-step/remove", anyUser, s.handleRemoveStep)

	// --- Profile pictures ---
	mux.HandleFunc("GET /api/users/{id}/avatar", anyUser, s.handleGetAvatar)
	mux.HandleFunc("DELETE /api/users/{id}/avatar", store.PermUsersManage, s.handleRemoveAvatar)
	mux.HandleFunc("GET /api/profile/avatar", anyUser, s.handleProfileAvatar)
	mux.HandleFunc("PUT /api/profile/avatar", anyUser, s.handleUploadAvatar)
	mux.HandleFunc("DELETE /api/profile/avatar", anyUser, s.handleRemoveOwnAvatar)
	mux.HandleFunc("POST /api/profile/avatar/sign-in", anyUser, s.handleUseSignInAvatar)

	// --- System / runtime ---
	mux.HandleFunc("GET /api/system", anyUser, s.handleSystem)
	mux.HandleFunc("GET /api/runtime", anyUser, s.handleRuntimeInfo)
	mux.HandleFunc("GET /api/system/history", anyUser, s.handleSystemHistory)
	mux.HandleFunc("GET /api/host", anyUser, s.handleHostInfo)
	// Browsing the whole filesystem and opening a host shell are as powerful
	// as Scripts, so both stay admin-only.
	mux.HandleFunc("GET /api/files", store.PermServerFiles, s.handleFileList)
	mux.HandleFunc("GET /api/files/content", store.PermServerFiles, s.handleFileContent)
	mux.HandleFunc("GET /api/host/terminal", store.PermServerTerminal, s.handleHostTerminal)
	mux.HandleFunc("/api/browser/chromium", store.PermServerBrowser, s.handleChromiumBrowser)
	// The proxy fallback (handleBrowserProxy, handleBrowserWebSocket and
	// handleClearBrowserCookies) is deliberately not routed: it serves other
	// sites' pages from ServerDash's own origin, so their scripts could call
	// this API, including the host shell, with the admin's session. It needs
	// a separate origin before it can be turned on.
	// --- Host services / journal (native installs with systemd) ---
	mux.HandleFunc("GET /api/services", store.PermServicesView, s.handleListServices)
	mux.HandleFunc("POST /api/services/{name}/{action}", store.PermServicesControl, s.handleServiceAction)
	mux.HandleFunc("GET /api/journal", store.PermServerLogs, s.handleJournal)
	mux.HandleFunc("GET /api/system/interfaces", anyUser, s.handleInterfaces)
	// Process command lines and socket owners can leak secrets (tokens in
	// argv), so these tools are limited to operators and admins; sending
	// signals is admin-only, matching the terminal.
	mux.HandleFunc("GET /api/system/processes", store.PermServerProcesses, s.handleProcesses)
	mux.HandleFunc("GET /api/system/ports", store.PermServerProcesses, s.handlePorts)
	mux.HandleFunc("POST /api/system/processes/{pid}/signal", store.PermServerSignal, s.handleSignalProcess)

	// --- Containers (Docker/Podman) ---
	mux.HandleFunc("GET /api/containers", store.PermContainersView, s.handleListContainers)
	mux.HandleFunc("POST /api/containers/create", store.PermContainersDeploy, s.handleCreateContainer)
	mux.HandleFunc("DELETE /api/containers/{id}", store.PermContainersDelete, s.handleRemoveContainer)
	mux.HandleFunc("POST /api/containers/{id}/start", store.PermContainersControl, s.handleStart)
	mux.HandleFunc("POST /api/containers/{id}/stop", store.PermContainersControl, s.handleStop)
	mux.HandleFunc("POST /api/containers/{id}/restart", store.PermContainersControl, s.handleRestart)
	mux.HandleFunc("GET /api/containers/{id}/logs", store.PermContainersLogs, s.handleLogs)
	// --- ServerDash Containers (native installs only) ---
	mux.HandleFunc("GET /api/managed-containers", store.PermContainersDeploy, s.handleListManagedContainers)
	mux.HandleFunc("POST /api/managed-containers", store.PermContainersDeploy, s.handleCreateManagedContainer)
	mux.HandleFunc("POST /api/managed-containers/adopt", store.PermContainersDeploy, s.handleAdoptManagedContainer)
	mux.HandleFunc("PUT /api/managed-containers/{id}", store.PermContainersDeploy, s.handleUpdateManagedContainer)
	mux.HandleFunc("DELETE /api/managed-containers/{id}", store.PermContainersDelete, s.handleDeleteManagedContainer)
	mux.HandleFunc("POST /api/managed-containers/{id}/deploy", store.PermContainersDeploy, s.handleDeployManagedContainer)
	mux.HandleFunc("POST /api/managed-containers/{id}/rollback", store.PermContainersDeploy, s.handleRollbackManagedContainer)
	mux.HandleFunc("POST /api/managed-containers/{id}/{action}", store.PermContainersControl, s.handleManagedContainerAction)
	// --- Images (Docker/Podman) ---
	mux.HandleFunc("GET /api/images", store.PermContainersView, s.handleListImages)
	mux.HandleFunc("POST /api/images/pull", store.PermContainersDeploy, s.handlePullImage)
	mux.HandleFunc("DELETE /api/images/{id}", store.PermContainersDelete, s.handleRemoveImage)
	mux.HandleFunc("PUT /api/containers/{id}/nickname", store.PermContainersControl, s.handleSetContainerNickname)
	mux.HandleFunc("DELETE /api/containers/{id}/nickname", store.PermContainersControl, s.handleDeleteContainerNickname)
	// A shell in a container is as powerful as Scripts (arbitrary code
	// execution), so it's gated the same way: admin only.
	mux.HandleFunc("GET /api/containers/{id}/terminal", store.PermContainersTerminal, s.handleContainerTerminal)

	// --- Kubernetes ---
	mux.HandleFunc("GET /api/k8s/status", store.PermKubernetesView, s.handleK8sStatus)
	mux.HandleFunc("GET /api/k8s/pods", store.PermKubernetesView, s.handleK8sListPods)
	mux.HandleFunc("DELETE /api/k8s/pods/{namespace}/{name}", store.PermKubernetesManage, s.handleK8sDeletePod)
	mux.HandleFunc("GET /api/k8s/deployments", store.PermKubernetesView, s.handleK8sListDeployments)
	mux.HandleFunc("POST /api/k8s/deployments/{namespace}/{name}/scale", store.PermKubernetesManage, s.handleK8sScaleDeployment)
	mux.HandleFunc("POST /api/k8s/deployments/{namespace}/{name}/restart", store.PermKubernetesManage, s.handleK8sRestartDeployment)
	mux.HandleFunc("GET /api/k8s/services", store.PermKubernetesView, s.handleK8sListServices)
	mux.HandleFunc("POST /api/k8s/pods/{namespace}/{name}/restart", store.PermKubernetesManage, s.handleK8sRestartPod)
	mux.HandleFunc("GET /api/k8s/pods/{namespace}/{name}/logs", store.PermKubernetesLogs, s.handleK8sPodLogs)
	mux.HandleFunc("PUT /api/k8s/pods/{namespace}/{name}/nickname", store.PermKubernetesManage, s.handleSetK8sNickname)
	mux.HandleFunc("DELETE /api/k8s/pods/{namespace}/{name}/nickname", store.PermKubernetesManage, s.handleDeleteK8sNickname)

	// --- Automation ---
	mux.HandleFunc("GET /api/automation/rules", store.PermRules, s.handleListAutomationRules)
	mux.HandleFunc("PUT /api/automation/rules/{id}", store.PermRules, s.handleUpdateAutomationRule)
	mux.HandleFunc("POST /api/automation/prune", store.PermRules, s.handlePruneNow)

	// --- Scripts ---
	mux.HandleFunc("GET /api/scripts", store.PermScripts, s.handleListScripts)
	mux.HandleFunc("POST /api/scripts", store.PermScripts, s.handleCreateScript)
	mux.HandleFunc("PUT /api/scripts/{id}", store.PermScripts, s.handleUpdateScript)
	mux.HandleFunc("DELETE /api/scripts/{id}", store.PermScripts, s.handleDeleteScript)
	mux.HandleFunc("POST /api/scripts/{id}/run", store.PermScripts, s.handleRunScript)
	mux.HandleFunc("GET /api/scripts/{id}/runs", store.PermScripts, s.handleListScriptRuns)

	// --- Test runner ---
	mux.HandleFunc("POST /api/tests/run", store.PermScripts, s.handleRunTest)

	// --- Workflows: block-based scheduled deployment automations ---
	mux.HandleFunc("GET /api/workflows", store.PermWorkflows, s.handleListWorkflows)
	mux.HandleFunc("POST /api/workflows", store.PermWorkflows, s.handleCreateWorkflow)
	mux.HandleFunc("PUT /api/workflows/{id}", store.PermWorkflows, s.handleUpdateWorkflow)
	mux.HandleFunc("DELETE /api/workflows/{id}", store.PermWorkflows, s.handleDeleteWorkflow)
	mux.HandleFunc("POST /api/workflows/{id}/run", store.PermWorkflows, s.handleRunWorkflow)
	mux.HandleFunc("GET /api/workflows/{id}/runs", store.PermWorkflows, s.handleListWorkflowRuns)
	mux.HandleFunc("GET /api/workflow-runs", store.PermWorkflows, s.handleRecentWorkflowRuns)
	mux.HandleFunc("POST /api/hooks/{token}", public, s.handleWorkflowHook)

	// --- Plugins: widgets for everyone signed in. RunAction checks the
	// permission for actions, because each one declares who may run it.
	mux.HandleFunc("GET /api/plugins", anyUser, s.handleListPlugins)
	mux.HandleFunc("POST /api/plugins/reload", store.PermPluginsManage, s.handleReloadPlugins)
	mux.HandleFunc("PUT /api/plugins/{id}", store.PermPluginsManage, s.handleUpdatePlugin)
	mux.HandleFunc("GET /api/plugins/{id}/widgets/{widget}", anyUser, s.handlePluginWidget)
	mux.HandleFunc("POST /api/plugins/{id}/actions/{action}", anyUser, s.handlePluginAction)

	// --- Cluster: primaries, nodes, replicas ---
	mux.HandleFunc("GET /api/cluster", anyUser, s.handleClusterOverview)
	mux.HandleFunc("PUT /api/cluster/mode", store.PermCluster, s.handleClusterMode)
	mux.HandleFunc("POST /api/cluster/tokens", store.PermCluster, s.handleCreateJoinToken)
	mux.HandleFunc("POST /api/cluster/register", public, s.handleClusterRegister)
	mux.HandleFunc("POST /api/cluster/heartbeat", public, s.handleClusterHeartbeat)
	mux.HandleFunc("PUT /api/cluster/nodes/{id}", store.PermCluster, s.handleUpdateClusterNode)
	mux.HandleFunc("DELETE /api/cluster/nodes/{id}", store.PermCluster, s.handleDeleteClusterNode)
	mux.HandleFunc("/api/cluster/nodes/{id}/proxy/{path...}", anyUser, s.handleClusterProxy)
	mux.HandleFunc("POST /api/cluster/join", store.PermCluster, s.handleClusterJoin)
	mux.HandleFunc("POST /api/cluster/leave", store.PermCluster, s.handleClusterLeave)
	mux.HandleFunc("PUT /api/cluster/self", store.PermCluster, s.handleClusterSelf)

	// --- Personal preferences (any signed-in user) ---
	mux.HandleFunc("GET /api/preferences", anyUser, s.handleGetPreferences)
	mux.HandleFunc("PUT /api/preferences", anyUser, s.handleUpdatePreferences)
	mux.HandleFunc("DELETE /api/preferences", anyUser, s.handleResetPreferences)

	// --- Settings / branding ---
	mux.HandleFunc("GET /api/settings", public, s.handleGetSettings)
	mux.HandleFunc("PUT /api/settings", store.PermSettings, s.handleUpdateSettings)
	for name := range brandImages {
		mux.HandleFunc("POST /api/settings/"+name, store.PermSettings, s.handleUploadBrandImage(name))
		mux.HandleFunc("DELETE /api/settings/"+name, store.PermSettings, s.handleDeleteBrandImage(name))
		mux.HandleFunc("GET /api/branding/"+name, public, s.handleServeBrandImage(name))
	}

	// --- Audit log: reading only, there is no way to change it ---
	mux.HandleFunc("GET /api/audit", store.PermAuditView, s.handleListAudit)
	mux.HandleFunc("GET /api/audit/export", store.PermAuditView, s.handleExportAudit)

	// --- Email alerts ---
	mux.HandleFunc("GET /api/alerts", store.PermAlerts, s.handleGetAlerts)
	mux.HandleFunc("PUT /api/alerts", store.PermAlerts, s.handleUpdateAlerts)
	mux.HandleFunc("POST /api/alerts/test", store.PermAlerts, s.handleTestAlert)

	// --- Single sign-on settings ---
	mux.HandleFunc("GET /api/sso", store.PermSSO, s.handleGetSSO)
	mux.HandleFunc("PUT /api/sso/oidc", store.PermSSO, s.handleUpdateOIDC)
	mux.HandleFunc("PUT /api/sso/access", store.PermSSO, s.handleUpdateAccess)

	// --- Self-update ---
	mux.HandleFunc("GET /api/updates/status", store.PermUpdates, s.handleUpdateStatus)
	mux.HandleFunc("GET /api/updates/progress", store.PermUpdates, s.handleUpdateProgress)
	mux.HandleFunc("POST /api/updates/apply", store.PermUpdates, s.handleApplyUpdate)

	authMW := &auth.Middleware{
		Store:       s.store,
		PublicPaths: publicPaths,
		// Workflow webhooks: the random token in the path is the credential.
		PublicPrefixes: []string{"POST /api/hooks/"},
		ClusterAuth:    s.clusterAuth,
		External:       s.accessUser,
		Seen:           s.sawSession,
	}
	return withLogging(withStatic(s.cfg.WebDir, withCORS(s.cfg.PublicHost, withOriginCheck(s.cfg.PublicHost, authMW.Wrap(mux)))))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, loggedPath(r.URL.Path), time.Since(start))
	})
}

// loggedPath leaves out a webhook's token: whoever reads the log could
// otherwise start the workflow. Anything after the prefix goes, however many
// slashes someone put in front.
func loggedPath(p string) string {
	if before, _, ok := strings.Cut(p, "/hooks/"); ok {
		return before + "/hooks/…"
	}
	return p
}

// withCORS allows the web dashboard's origin (its public hostname, over
// http/https, at any port) to call this API from the browser, with
// credentials (the session cookie) included.
func withCORS(publicHost string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if originIsPublicHost(origin, publicHost) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func decodeJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}
