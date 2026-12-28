package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"serverdash/internal/cluster"
	"serverdash/internal/plugins"
	"serverdash/internal/store"
)

// What viewers and operators could reach before permissions existed. Everyone
// keeps exactly that. A new route belongs in a list only if they should all
// get it; anything not listed has to be out of their reach.
var (
	viewerRoutes = []string{
		"POST /api/auth/logout",
		"GET /api/auth/me",
		"GET /api/system",
		"GET /api/runtime",
		"GET /api/system/history",
		"GET /api/host",
		"GET /api/system/interfaces",
		"GET /api/containers",
		"GET /api/containers/{id}/logs",
		"GET /api/images",
		"GET /api/k8s/status",
		"GET /api/k8s/pods",
		"GET /api/k8s/deployments",
		"GET /api/k8s/services",
		"GET /api/k8s/pods/{namespace}/{name}/logs",
		"GET /api/plugins",
		"GET /api/plugins/{id}/widgets/{widget}",
		"GET /api/cluster",
		"/api/cluster/nodes/{id}/proxy/{path...}",
		"GET /api/preferences",
		"PUT /api/preferences",
		"DELETE /api/preferences",
		"GET /api/users/{id}/avatar",
		"GET /api/profile/avatar",
		"PUT /api/profile/avatar",
		"DELETE /api/profile/avatar",
		"POST /api/profile/avatar/sign-in",
		"GET /api/profile/sessions",
		"DELETE /api/profile/sessions",
		"DELETE /api/profile/sessions/{id}",
		"GET /api/profile/two-step",
		"POST /api/profile/two-step/app",
		"POST /api/profile/two-step/app/confirm",
		"POST /api/profile/two-step/passkey",
		"POST /api/profile/two-step/passkey/confirm",
		"POST /api/profile/two-step/recovery",
		"POST /api/profile/two-step/remove",
	}
	operatorRoutes = []string{
		"GET /api/services",
		"GET /api/journal",
		"GET /api/system/processes",
		"GET /api/system/ports",
		"POST /api/containers/create",
		"POST /api/containers/{id}/start",
		"POST /api/containers/{id}/stop",
		"POST /api/containers/{id}/restart",
		"GET /api/managed-containers",
		"POST /api/managed-containers",
		"POST /api/managed-containers/adopt",
		"PUT /api/managed-containers/{id}",
		"POST /api/managed-containers/{id}/deploy",
		"POST /api/managed-containers/{id}/rollback",
		"POST /api/managed-containers/{id}/{action}",
		"POST /api/images/pull",
		"PUT /api/containers/{id}/nickname",
		"DELETE /api/containers/{id}/nickname",
		"DELETE /api/k8s/pods/{namespace}/{name}",
		"POST /api/k8s/deployments/{namespace}/{name}/scale",
		"POST /api/k8s/deployments/{namespace}/{name}/restart",
		"POST /api/k8s/pods/{namespace}/{name}/restart",
		"PUT /api/k8s/pods/{namespace}/{name}/nickname",
		"DELETE /api/k8s/pods/{namespace}/{name}/nickname",
		"POST /api/plugins/{id}/actions/{action}",
	}
)

func TestOriginalRolesKeepTheirAccess(t *testing.T) {
	s := testServer(t)
	s.Routes()
	for _, pattern := range s.routes.patterns {
		need := s.routes.access[pattern]
		if need == public || pattern == "POST /api/plugins/{id}/actions/{action}" {
			continue // actions: see TestPluginActionsByPermission
		}
		for role, want := range map[store.Role]bool{
			store.RoleViewer:   slices.Contains(viewerRoutes, pattern),
			store.RoleOperator: slices.Contains(viewerRoutes, pattern) || slices.Contains(operatorRoutes, pattern),
			store.RoleAdmin:    true,
		} {
			info, _ := s.store.GetRole(context.Background(), role)
			if got := need == anyUser || info.Permissions.Has(need); got != want {
				t.Errorf("%s may use %s: %v, want %v", role, pattern, got, want)
			}
		}
	}
}

func TestRoutesAskForRealPermissions(t *testing.T) {
	s := testServer(t)
	s.Routes()
	for pattern, need := range s.routes.access {
		if need == public {
			if !publicPaths[pattern] && pattern != "POST /api/hooks/{token}" {
				t.Errorf("%s says it's public but isn't in publicPaths", pattern)
			}
		} else if publicPaths[pattern] {
			t.Errorf("%s is in publicPaths but asks for %s", pattern, need)
		} else if need != anyUser && !store.AllPermissions().Has(need) {
			t.Errorf("%s asks for %q, which nobody can have", pattern, need)
		}
	}
}

// userWith makes a role with these permissions and someone who has it.
func userWith(t *testing.T, s *Server, name string, perms ...store.Permission) (cookie string, role store.Role) {
	t.Helper()
	r, err := s.store.CreateRole(context.Background(), store.RoleInfo{Name: name + " role", Permissions: perms})
	if err != nil {
		t.Fatal(err)
	}
	return signedIn(t, s, name, r.ID), r.ID
}

func idOf(t *testing.T, s *Server, name string) int64 {
	t.Helper()
	users, err := s.store.ListUsers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range users {
		if u.Username == name {
			return u.ID
		}
	}
	t.Fatalf("no user %s", name)
	return 0
}

func want(t *testing.T, h http.Handler, status int, method, path, body, cookie string) {
	t.Helper()
	if w := call(h, method, path, body, cookie); w.Code != status {
		t.Errorf("%s %s %s: %d, want %d: %s", method, path, body, w.Code, status, w.Body)
	}
}

func TestCustomRoleAllowsOnlyWhatItLists(t *testing.T) {
	s := testServer(t)
	h := s.Routes()
	admin := signedIn(t, s, "admin", store.RoleAdmin)
	cookie, role := userWith(t, s, "ana", store.PermAuditView)
	want(t, h, 200, "GET", "/api/audit", "", cookie)
	want(t, h, 200, "GET", "/api/preferences", "", cookie)
	for _, p := range []string{"/api/users", "/api/containers", "/api/containers/x/logs", "/api/scripts", "/api/host/terminal"} {
		want(t, h, 403, "GET", p, "", cookie)
	}

	var me struct {
		RoleName    string
		Permissions []store.Permission
	}
	_ = json.Unmarshal(call(h, "GET", "/api/auth/me", "", cookie).Body.Bytes(), &me)
	if me.RoleName != "ana role" || !slices.Equal(me.Permissions, []store.Permission{store.PermAuditView}) {
		t.Errorf("me: %+v", me)
	}

	// A change applies to someone who is already signed in, and is logged.
	want(t, h, 200, "PUT", "/api/roles/"+string(role), `{"name":"Scripts","permissions":["automation.scripts"]}`, admin)
	want(t, h, 403, "GET", "/api/audit", "", cookie)
	want(t, h, 200, "GET", "/api/scripts", "", cookie)
	e := entries(t, s, store.AuditFilter{})
	i := slices.IndexFunc(e, func(e store.AuditEntry) bool { return e.Action == "user.role-update" })
	if i < 0 || e[i].Target != "ana role" || e[i].Detail != "renamed to Scripts; added automation.scripts; removed audit.view" {
		t.Errorf("audit: %+v", e)
	}
}

func TestNobodyCanGrantMoreThanTheyHave(t *testing.T) {
	s := testServer(t)
	h := s.Routes()
	ctx := context.Background()
	signedIn(t, s, "admin", store.RoleAdmin)
	signedIn(t, s, "vic", store.RoleViewer)
	manager, own := userWith(t, s, "manager", append(store.PermissionSet{store.PermUsersManage}, store.KnownPermissions([]store.Permission{store.PermContainersView, store.PermContainersLogs, store.PermKubernetesView, store.PermKubernetesLogs})...)...)
	_, stronger := userWith(t, s, "strong", store.PermServerTerminal)
	admin, vic := idOf(t, s, "admin"), idOf(t, s, "vic")

	want(t, h, 201, "POST", "/api/users", `{"username":"new","password":"password1","role":"viewer"}`, manager)
	want(t, h, 201, "POST", "/api/roles", `{"name":"Looker","permissions":["containers.view"]}`, manager)
	want(t, h, 200, "PUT", fmt.Sprintf("/api/users/%d/role", vic), `{"role":"looker"}`, manager)

	for _, c := range [][3]string{
		{"POST", "/api/users", `{"username":"evil","password":"password1","role":"admin"}`},
		{"POST", "/api/users", `{"username":"evil","password":"password1","role":"` + string(stronger) + `"}`},
		{"POST", "/api/roles", `{"name":"Evil","permissions":["server.terminal"]}`},
		{"PUT", "/api/roles/looker", `{"name":"Looker","permissions":["server.terminal"]}`},
		{"PUT", "/api/roles/" + string(stronger), `{"name":"Weak","permissions":[]}`},
		{"DELETE", "/api/roles/" + string(stronger), ""},
		{"PUT", fmt.Sprintf("/api/users/%d/role", vic), `{"role":"admin"}`},
		{"PUT", fmt.Sprintf("/api/users/%d/role", admin), `{"role":"viewer"}`},
		{"PUT", fmt.Sprintf("/api/users/%d/password", admin), `{"password":"password2"}`},
		{"DELETE", fmt.Sprintf("/api/users/%d", admin), ""},
	} {
		want(t, h, 403, c[0], c[1], c[2], manager)
	}
	// Your own role is off limits, however little the change adds.
	want(t, h, 400, "PUT", "/api/roles/"+string(own), `{"name":"Mine","permissions":["users.manage"]}`, manager)
	want(t, h, 400, "PUT", "/api/roles/viewer", `{"name":"Viewer","permissions":[]}`, manager)
	want(t, h, 400, "POST", "/api/roles", `{"name":"Typo","permissions":["containers.veiw"]}`, manager)

	// Sign-in requests are another way to become someone else.
	for _, sub := range []string{"one", "two"} {
		if err := s.store.SeenIdentity(ctx, store.Identity{Issuer: "i", Subject: sub}); err != nil {
			t.Fatal(err)
		}
	}
	list, _ := s.store.ListIdentities(ctx)
	one, two := list[0].ID, list[1].ID
	want(t, h, 403, "POST", fmt.Sprintf("/api/identities/%d/approve", one), fmt.Sprintf(`{"userId":%d}`, admin), manager)
	want(t, h, 403, "POST", fmt.Sprintf("/api/identities/%d/approve", one), `{"role":"admin"}`, manager)
	want(t, h, 200, "POST", fmt.Sprintf("/api/identities/%d/approve", one), `{"role":"looker"}`, manager)
	if err := s.store.LinkIdentity(ctx, two, admin); err != nil {
		t.Fatal(err)
	}
	want(t, h, 403, "DELETE", fmt.Sprintf("/api/identities/%d", two), "", manager)
}

func TestLastAdminStays(t *testing.T) {
	s := testServer(t)
	h := s.Routes()
	signedIn(t, s, "admin", store.RoleAdmin)
	// Has every permission, but isn't an admin.
	other, role := userWith(t, s, "other", store.AllPermissions()...)
	admin := fmt.Sprintf("/api/users/%d", idOf(t, s, "admin"))
	want(t, h, 409, "PUT", admin+"/role", `{"role":"viewer"}`, other)
	want(t, h, 409, "DELETE", admin, "", other)
	want(t, h, 200, "PUT", admin+"/role", `{"role":"admin"}`, other)
	want(t, h, 404, "DELETE", "/api/users/999", "", other)

	signedIn(t, s, "admin2", store.RoleAdmin)
	want(t, h, 200, "PUT", admin+"/role", `{"role":"auditor"}`, other)
	want(t, h, 200, "DELETE", admin, "", other)

	// A role can't go while someone has it.
	third := signedIn(t, s, "third", store.RoleAdmin)
	want(t, h, 409, "DELETE", "/api/roles/"+string(role), "", third)
	want(t, h, 200, "DELETE", fmt.Sprintf("/api/users/%d", idOf(t, s, "other")), "", third)
	want(t, h, 200, "DELETE", "/api/roles/"+string(role), "", third)
	want(t, h, 404, "DELETE", "/api/roles/"+string(role), "", third)
}

func TestLosingAccessClosesOpenTerminals(t *testing.T) {
	defer func(d time.Duration) { recheckEvery = d }(recheckEvery)
	recheckEvery = 10 * time.Millisecond
	s := testServer(t)
	s.Routes()
	open := func(name string) (*websocket.Conn, int64) {
		userWith(t, s, name, store.PermServerTerminal)
		id := idOf(t, s, name)
		user, _ := s.store.UserByID(context.Background(), id)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w, done := s.watchAccess(w, r, user, store.PermServerTerminal)
			defer done()
			conn, err := s.upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			defer conn.Close()
			_, _, _ = conn.ReadMessage()
		}))
		t.Cleanup(srv.Close)
		conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		return conn, id
	}
	closed := func(c *websocket.Conn, wait time.Duration) bool {
		_ = c.SetReadDeadline(time.Now().Add(wait))
		_, _, err := c.ReadMessage()
		return err != nil && !strings.Contains(err.Error(), "timeout")
	}
	kept, _ := open("kept")
	demoted, id := open("demoted")
	deleted, id2 := open("deleted")
	if err := s.store.SetUserRole(context.Background(), id, store.RoleOperator); err != nil {
		t.Fatal(err)
	}
	if err := s.store.DeleteUser(context.Background(), id2); err != nil {
		t.Fatal(err)
	}
	if !closed(demoted, 5*time.Second) || !closed(deleted, 5*time.Second) {
		t.Error("a terminal outlived its user's access")
	}
	if closed(kept, 100*time.Millisecond) {
		t.Error("closed a terminal that was still allowed")
	}
}

// joined makes node a member of primary, reachable at the returned server.
func joined(t *testing.T, primary, node *Server) {
	t.Helper()
	ctx := context.Background()
	srv := httptest.NewServer(node.Routes())
	t.Cleanup(srv.Close)
	if err := primary.store.CreateClusterNode(ctx, store.ClusterNode{ID: "n1", Name: "node", URL: srv.URL, Role: "node", Secret: "s3cret"}); err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{"cluster_mode": "node", "cluster_node_id": "n1", "cluster_role": "node", "cluster_secret": "s3cret"} {
		if err := node.store.SetSetting(ctx, k, v); err != nil {
			t.Fatal(err)
		}
	}
	if m := cluster.LoadMembership(ctx, node.store); m.Mode != "node" || m.Secret() == "" {
		t.Fatalf("membership: %+v", m)
	}
}

func TestCustomRolesThroughACluster(t *testing.T) {
	primary, node := testServer(t), testServer(t)
	joined(t, primary, node)
	h := primary.Routes()
	files, _ := userWith(t, primary, "files", store.PermServerFiles)
	viewer := signedIn(t, primary, "viewer", store.RoleViewer)
	const proxy = "/api/cluster/nodes/n1/proxy/api"
	dir := "?path=" + filepath.ToSlash(t.TempDir())

	// The node has never heard of this role.
	want(t, h, 200, "GET", proxy+"/files"+dir, "", files)
	want(t, h, 403, "GET", proxy+"/system/ports", "", files)
	want(t, h, 403, "GET", proxy+"/containers/x/logs", "", files)
	want(t, h, 403, "GET", proxy+"/files"+dir, "", viewer)
	want(t, h, 200, "GET", proxy+"/system/interfaces", "", viewer)
	want(t, h, 404, "GET", proxy+"/system/nothing", "", files)
	want(t, h, 403, "GET", proxy+"/users", "", signedIn(t, primary, "admin", store.RoleAdmin))

	// The node checks for itself too, and understands older primaries.
	for _, c := range []struct {
		role, perms string
		status      int
	}{
		{"viewer", "server.files", 200}, {"admin", "containers.view", 403}, {"admin", "", 403},
		{"admin", "none", 200}, {"operator", "none", 403}, {"made-up", "none", 403},
	} {
		r := httptest.NewRequest("GET", "/api/files"+dir, nil)
		r.Header.Set(cluster.AuthHeader, "n1:s3cret")
		r.Header.Set(cluster.RoleHeader, c.role)
		if c.perms != "none" {
			r.Header.Set(cluster.PermissionsHeader, c.perms)
		}
		w := httptest.NewRecorder()
		node.Routes().ServeHTTP(w, r)
		if w.Code != c.status {
			t.Errorf("%+v: got %d %s", c, w.Code, w.Body)
		}
	}
}

func TestReplicasMirrorRoles(t *testing.T) {
	primary, replica, ctx := testServer(t).store, testServer(t).store, context.Background()
	r, err := primary.CreateRole(ctx, store.RoleInfo{Name: "Logs", Permissions: store.PermissionSet{store.PermServerLogs}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := primary.CreateUser(ctx, "ana", "password1", r.ID); err != nil {
		t.Fatal(err)
	}
	users, _ := primary.ExportUsers(ctx)
	roles, _ := primary.ExportRoles(ctx)
	// Older replicas read only this, and refuse a role they don't know.
	if users[0].Role != "viewer" {
		t.Errorf("an older replica would see the role %q", users[0].Role)
	}
	if err := replica.ReplaceUsers(ctx, users, roles); err != nil {
		t.Fatal(err)
	}
	got, err := replica.VerifyPassword(ctx, "ana", "password1")
	if err != nil || got.Role != r.ID || !got.Can(store.PermServerLogs) || got.Can(store.PermContainersView) {
		t.Errorf("on the replica: %+v, %v", got, err)
	}
}

func TestPluginActionsByPermission(t *testing.T) {
	op := plugins.Action{Role: "operator"}
	adm := plugins.Action{Role: "admin"}
	for _, c := range []struct {
		perms   store.PermissionSet
		op, adm bool
	}{
		{nil, false, false},
		{store.PermissionSet{store.PermPluginsRun}, true, false},
		{store.PermissionSet{store.PermPluginsManage}, true, true},
	} {
		if op.AllowedFor(c.perms) != c.op || adm.AllowedFor(c.perms) != c.adm {
			t.Errorf("%v: operator %v, admin %v", c.perms, op.AllowedFor(c.perms), adm.AllowedFor(c.perms))
		}
	}
}
