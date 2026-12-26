package plugins

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"serverdash/internal/store"
)

func TestValidateDefaults(t *testing.T) {
	mf := Manifest{
		ID: "demo", Name: "Demo",
		Widgets: []Widget{{ID: "w1", Command: "echo hi"}},
		Actions: []Action{{ID: "a1", Command: "true", Role: "root"}},
	}
	if err := mf.validate(); err != nil {
		t.Fatal(err)
	}
	if mf.Widgets[0].Format != "text" || mf.Widgets[0].Interval != 60 {
		t.Fatalf("widget defaults not applied: %+v", mf.Widgets[0])
	}
	if mf.Actions[0].Role != "admin" {
		t.Fatalf("unknown role should fall back to admin, got %q", mf.Actions[0].Role)
	}
}

func TestValidateRejects(t *testing.T) {
	bad := []Manifest{
		{ID: "Bad ID", Name: "x"},
		{ID: "ok", Name: ""},
		{ID: "ok", Name: "x", Widgets: []Widget{{ID: "w", Command: "true", Format: "html"}}},
		{ID: "ok", Name: "x", Widgets: []Widget{{ID: "ww", Command: "true"}, {ID: "ww", Command: "true"}}},
		{ID: "ok", Name: "x", Settings: []Setting{{Key: "bad key"}}},
		{ID: "ok", Name: "x", Permissions: &[]string{"root"}},
		{ID: "ok", Name: "x", Permissions: &[]string{PermFull}},
	}
	for i, mf := range bad {
		if err := mf.validate(); err == nil {
			t.Errorf("case %d: expected an error", i)
		}
	}
}

// Bundled plugins must all load, so a broken manifest fails the build.
func TestBundledPluginsLoad(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "plugins")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Skip("no bundled plugins folder")
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := load(filepath.Join(dir, e.Name())); err != nil {
			t.Errorf("%s: %v", e.Name(), err)
		}
	}
}

// manager returns a Manager with one user plugin, and a function to rewrite it.
func manager(t *testing.T, manifest string) (*Manager, func(string)) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	folder := filepath.Join(dir, "plugins", "demo")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(s string) {
		if err := os.WriteFile(filepath.Join(folder, "plugin.json"), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(manifest)
	m := New(st, "", filepath.Join(dir, "plugins"), []string{"SERVERDASH_DB_PATH=/secret.db", "SERVERDASH_HOST_ROOT=/rootfs"})
	if len(m.List()) != 1 {
		t.Fatal("the plugin didn't load")
	}
	return m, func(s string) { write(s); m.Reload() }
}

func demo(permissions, command string) string {
	if permissions != "" {
		permissions = `"permissions": ` + permissions + `,`
	}
	return `{"id": "demo", "name": "Demo", ` + permissions + `
		"widgets": [{"id": "main", "title": "x", "command": "` + command + `"}],
		"actions": [{"id": "go", "label": "x", "command": "` + command + `"}]}`
}

func TestPermissionsMustBeApproved(t *testing.T) {
	m, rewrite := manager(t, demo(`["network"]`, "echo hi"))
	ctx, on := context.Background(), State{Enabled: true}

	if err := m.SetState(ctx, "demo", on, nil); !errors.Is(err, ErrNeedsApproval) {
		t.Fatalf("turned on without approval: %v", err)
	}
	if err := m.SetState(ctx, "demo", on, []string{}); err == nil {
		t.Fatal("approved without having seen the permission")
	}
	if err := m.SetState(ctx, "demo", on, []string{"network"}); err != nil {
		t.Fatal(err)
	}
	if res, err := m.Widget(ctx, "demo", "main", true); err != nil || res.Text != "hi\n" {
		t.Fatalf("approved plugin: %+v, %v", res, err)
	}

	// An update that wants more has to be approved again before it runs.
	rewrite(demo(`["network", "docker"]`, "echo hi"))
	if _, err := m.Widget(ctx, "demo", "main", true); !errors.Is(err, ErrNeedsApproval) {
		t.Fatalf("widget ran with a new permission: %v", err)
	}
	if _, err := m.RunAction(ctx, "demo", "go", store.AllPermissions()); !errors.Is(err, ErrNeedsApproval) {
		t.Fatalf("action ran with a new permission: %v", err)
	}
	if err := m.SetState(ctx, "demo", on, nil); err != nil {
		t.Fatalf("couldn't save other settings meanwhile: %v", err)
	}
	if _, err := m.Widget(ctx, "demo", "main", true); !errors.Is(err, ErrNeedsApproval) {
		t.Fatal("saving settings approved it")
	}
	// One that wants less doesn't.
	rewrite(demo(`[]`, "echo hi"))
	if _, err := m.Widget(ctx, "demo", "main", true); err != nil {
		t.Fatal(err)
	}
}

func TestPluginsFromBeforePermissionsKeepRunning(t *testing.T) {
	t.Setenv("SOME_TOKEN", "abc")
	m, _ := manager(t, demo("", "echo $SOME_TOKEN $SERVERDASH_DB_PATH"))
	ctx := context.Background()
	// As an older version stored it.
	if err := m.store.SetSetting(ctx, stateKey("demo"), `{"enabled":true,"dashboard":true,"settings":{}}`); err != nil {
		t.Fatal(err)
	}
	p, _ := m.Get("demo")
	if a := p.Approval(m.State(ctx, "demo")); a != ApprovalLegacy {
		t.Fatalf("approval = %s", a)
	}
	if res, err := m.Widget(ctx, "demo", "main", true); err != nil || res.Text != "abc /secret.db\n" {
		t.Fatalf("%+v, %v", res, err)
	}
	if err := m.SetState(ctx, "demo", State{Enabled: true}, nil); err != nil {
		t.Fatalf("changing a setting demanded approval: %v", err)
	}
	if p.Approval(m.State(ctx, "demo")) != ApprovalLegacy {
		t.Fatal("changing a setting counted as a review")
	}
	if err := m.SetState(ctx, "demo", State{Enabled: true}, []string{PermFull}); err != nil {
		t.Fatal(err)
	}
	if p.Approval(m.State(ctx, "demo")) != ApprovalOK {
		t.Fatal("the review wasn't saved")
	}
}

func TestEnvironmentFollowsPermissions(t *testing.T) {
	t.Setenv("SOME_TOKEN", "abc")
	t.Setenv("KUBECONFIG", "/kube")
	t.Setenv("DOCKER_HOST", "unix:///d.sock")
	const show = "echo $SOME_TOKEN,$SERVERDASH_DB_PATH,$SERVERDASH_HOST_ROOT,$KUBECONFIG,$DOCKER_HOST"
	for perms, want := range map[string]string{
		`[]`:                            ",,,/dev/null,unix:///nonexistent/plugin-has-no-docker-permission.sock",
		`["docker"]`:                    ",,,/dev/null,unix:///d.sock",
		`["kubernetes", "host-files"]`:  ",,/rootfs,/kube,unix:///nonexistent/plugin-has-no-docker-permission.sock",
		`["serverdash-data", "docker"]`: ",/secret.db,,/dev/null,unix:///d.sock",
	} {
		m, _ := manager(t, demo(perms, show))
		p, _ := m.Get("demo")
		if err := m.SetState(context.Background(), "demo", State{Enabled: true}, append([]string{}, p.needs()...)); err != nil {
			t.Fatal(err)
		}
		res, err := m.Widget(context.Background(), "demo", "main", true)
		if err != nil || strings.TrimSpace(res.Text) != want {
			t.Errorf("%s: got %+v, %v", perms, res, err)
		}
	}
}

func TestMisbehavingPluginsAreContained(t *testing.T) {
	m, _ := manager(t, demo(`[]`, "true"))
	p, _ := m.Get("demo")
	st := State{Enabled: true, Approved: []string{}}
	timed := func(command string, timeout time.Duration) (string, error, time.Duration) {
		start := time.Now()
		out, err := m.run(context.Background(), p, st, command, timeout)
		return out, err, time.Since(start)
	}

	// A background process that keeps the output open.
	if out, err, took := timed("sleep 30 & echo ok", 20*time.Second); err != nil || out != "ok\n" || took > 6*time.Second {
		t.Errorf("background process: %q, %v after %s", out, err, took)
	}
	marker := filepath.Join(t.TempDir(), "alive")
	if _, err, took := timed("(sleep 1.5; touch "+marker+") & sleep 30", 300*time.Millisecond); err == nil || took > 6*time.Second {
		t.Errorf("timeout: %v after %s", err, took)
	}
	time.Sleep(1700 * time.Millisecond)
	if _, err := os.Stat(marker); err == nil {
		t.Error("a child outlived the timeout")
	}
	if _, err, _ := timed("kill -SEGV $$", time.Second); err == nil {
		t.Error("a crash looked like success")
	}
	if out, err, _ := timed("head -c 3000000 /dev/zero", 5*time.Second); err != nil || len(out) != maxOutput {
		t.Errorf("kept %d bytes of output, %v", len(out), err)
	}
}

func TestWidgetShapes(t *testing.T) {
	for raw, ok := range map[string]bool{
		`{"items":[{"label":"a","value":1}]}`:                true,
		`{"columns":["a"],"rows":[["x",1]],"status":["ok"]}`: true,
		`{}`:                 true,
		`{"items":[null]}`:   false,
		`{"items":"no"}`:     false,
		`{"rows":[{"a":1}]}`: false,
		`[1]`:                false,
		`oops`:               false,
	} {
		if err := checkShape("stats", []byte(raw)); (err == nil) != ok {
			t.Errorf("%s: %v", raw, err)
		}
	}
}

// The example in the docs has to keep working.
func TestExamplePlugin(t *testing.T) {
	if _, err := exec.LookPath("curl"); err != nil {
		t.Skip("curl isn't installed")
	}
	site := httptest.NewServer(http.NotFoundHandler())
	defer site.Close()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	bundled, _ := filepath.Abs(filepath.Join("..", "..", "..", "examples", "plugins"))
	m := New(st, bundled, filepath.Join(dir, "plugins"), nil)
	ctx := context.Background()
	if err := m.SetState(ctx, "url-check", State{Enabled: true, Settings: map[string]string{"url": site.URL}}, []string{PermNetwork}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []struct{ widget, text string }{{"now", `"Error 404"`}, {"history", `"Error 404"`}} {
		res, err := m.Widget(ctx, "url-check", want.widget, true)
		if err != nil || res.Error != "" || !strings.Contains(string(res.Data), want.text) {
			t.Fatalf("%s: %+v, %v", want.widget, res, err)
		}
	}
	if out, err := m.RunAction(ctx, "url-check", "clear", store.PermissionSet{store.PermPluginsRun}); err != nil || !strings.Contains(out, "cleared") {
		t.Fatalf("clear: %q, %v", out, err)
	}
	if res, _ := m.Widget(ctx, "url-check", "history", true); !strings.Contains(string(res.Data), `"rows":[]`) {
		t.Fatalf("after clearing: %s", res.Data)
	}
}
