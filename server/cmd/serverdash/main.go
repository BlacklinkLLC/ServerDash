// Command serverdash runs ServerDash's Go backend: it collects host metrics,
// controls Docker/Podman containers over the Engine API and Kubernetes pods
// via kubectl, runs scheduled automation/scripts, and exposes all of it
// through an authenticated HTTP + WebSocket API for the web dashboard.
package main

import (
	"context"
	"log"
	"net/http"
	"net/netip"
	"path/filepath"
	"time"
	_ "time/tzdata" // embeds the IANA zone database in the binary: the Alpine base image doesn't ship it, and without this, a workflow's "CRON_TZ=America/Chicago ..." trigger silently fails to register

	"serverdash/internal/alerts"
	"serverdash/internal/api"
	"serverdash/internal/automation"
	"serverdash/internal/cluster"
	"serverdash/internal/config"
	"serverdash/internal/containers"
	"serverdash/internal/history"
	"serverdash/internal/kubernetes"
	"serverdash/internal/plugins"
	"serverdash/internal/secrets"
	"serverdash/internal/sso"
	"serverdash/internal/store"
	"serverdash/internal/system"
)

func main() {
	cfg := config.Load()

	dockerClient, err := containers.New(cfg.DockerHost)
	if err != nil {
		log.Fatalf("serverdash: %v", err)
	}
	defer dockerClient.Close()

	db, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("serverdash: %v", err)
	}
	defer db.Close()

	log.Printf("serverdash: data (users, sessions, nicknames, settings, scripts, workflows) stored at %s", cfg.DBPath)
	if cfg.DBPath == "./serverdash.db" {
		log.Printf("serverdash: WARNING: using the default relative DB path — set SERVERDASH_DB_PATH to a location on a" +
			" persistent volume (docker-compose.yml's serverdash-data volume does this for you), or all data is lost" +
			" whenever this container is recreated, including by an update")
	}

	kubeClient := kubernetes.New(cfg.Kubeconfig)

	pluginEnv := []string{"SERVERDASH_DB_PATH=" + cfg.DBPath, "SERVERDASH_DATA_DIR=" + cfg.DataDir}
	if cfg.HostRoot != "" {
		pluginEnv = append(pluginEnv, "SERVERDASH_HOST_ROOT="+cfg.HostRoot)
	}
	pluginManager := plugins.New(db, cfg.PluginsDir, filepath.Join(cfg.DataDir, "plugins"), pluginEnv)
	log.Printf("serverdash: %d plugins found (bundled: %q, yours: %q)", len(pluginManager.List()), pluginManager.BundledDir, pluginManager.UserDir)

	runner := automation.NewRunner(db, dockerClient, cfg.ComposeCmd, cfg.HostRoot)
	runner.SetPlugins(pluginManager)
	runner.SetAudit(db.RecordAudit)
	runner.Start(context.Background())
	defer runner.Stop()

	// 5s samples × 720 = one hour of chart history for the overview.
	sampler := system.NewSampler(5*time.Second, 720, cfg.HostRoot)
	sampler.Start(context.Background())
	recorder := history.NewRecorder(db, sampler, cfg.HistoryDetailedDays, cfg.HistoryHourlyDays)
	recorder.Start(context.Background())

	var srv *api.Server
	agent := cluster.NewAgent(db, func(ctx context.Context) cluster.Status { return srv.CollectStatus(ctx) })
	srv = api.New(cfg, dockerClient, db, kubeClient, runner, sampler, agent, pluginManager)
	srv.SetHistory(recorder)
	go srv.PruneAuditLog(cfg.AuditDays)
	trusted, err := api.ParseTrustedProxies(cfg.TrustedProxies)
	if err != nil {
		log.Printf("serverdash: ignoring SERVERDASH_TRUSTED_PROXIES: %v", err)
	}
	if cfg.WebDir == "" {
		// The container's own Node server sits in front, on loopback.
		trusted = append(trusted, netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("::1/128"))
	}
	srv.SetTrustedProxies(trusted)
	if box, err := secrets.Open(filepath.Join(cfg.DataDir, "secret.key")); err != nil {
		log.Printf("serverdash: email alerts are unavailable: %v", err)
	} else {
		alertManager := alerts.NewManager(db, box, sampler, dockerClient)
		alertManager.Start(context.Background())
		srv.SetAlerts(alertManager)
	}
	// A mistake in the SSO settings turns SSO off rather than stopping the
	// dashboard: signing in with a password still works.
	oidcLogin, err := sso.NewOIDC(sso.OIDCConfig{
		Issuer: cfg.OIDCIssuer, ClientID: cfg.OIDCClientID, ClientSecret: cfg.OIDCClientSecret,
		RedirectURL: cfg.OIDCRedirectURL, Name: cfg.OIDCName,
	}, cfg.PublicHost)
	if err != nil {
		log.Printf("serverdash: OIDC sign-in is off: %v", err)
	} else if oidcLogin != nil {
		log.Printf("serverdash: OIDC sign-in is on (redirect URL: %s)", oidcLogin.RedirectURL())
	}
	access, err := sso.NewAccess(cfg.AccessTeamDomain, cfg.AccessAudience)
	if err != nil {
		log.Printf("serverdash: Cloudflare Access sign-in is off: %v", err)
	} else if access != nil {
		log.Printf("serverdash: Cloudflare Access sign-in is on (%s)", cfg.AccessTeamDomain)
	}
	srv.SetSSO(oidcLogin, access)
	// Started only once srv exists: the first heartbeat runs immediately
	// and calls back into it for this server's status.
	agent.Start(context.Background())

	log.Printf("serverdash API listening on %s (container runtime: %s, kubernetes: %v, public host: %s)",
		cfg.ListenAddr, cfg.DockerHost, kubernetes.Available(), cfg.PublicHost)
	if err := http.ListenAndServe(cfg.ListenAddr, srv.Routes()); err != nil {
		log.Fatalf("serverdash: %v", err)
	}
}
