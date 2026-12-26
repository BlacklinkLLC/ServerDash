package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"serverdash/internal/plugins"
	"serverdash/internal/store"
)

// What the page does: read what a plugin needs, and send that back as the
// approval. It has to work for a plugin that needs nothing, too.
func TestApprovingAPlugin(t *testing.T) {
	s, dir := testServer(t), t.TempDir()
	for id, permissions := range map[string]string{"nothing": "[]", "online": `["network"]`} {
		if err := os.MkdirAll(filepath.Join(dir, id), 0o755); err != nil {
			t.Fatal(err)
		}
		manifest := `{"id":"` + id + `","name":"x","permissions":` + permissions + `}`
		if err := os.WriteFile(filepath.Join(dir, id, "plugin.json"), []byte(manifest), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s.plugins = plugins.New(s.store, dir, "", nil)
	h, admin := s.Routes(), signedIn(t, s, "ana", store.RoleAdmin)

	var page struct {
		Plugins []struct {
			ID       string                `json:"id"`
			Needs    *[]plugins.Permission `json:"needs"`
			Approval string                `json:"approval"`
		} `json:"plugins"`
	}
	load := func() {
		t.Helper()
		if err := json.Unmarshal(call(h, "GET", "/api/plugins", "", admin).Body.Bytes(), &page); err != nil || len(page.Plugins) != 2 {
			t.Fatalf("plugins = %+v, %v", page, err)
		}
	}
	load()
	for _, p := range page.Plugins {
		if p.Needs == nil || p.Approval != plugins.ApprovalNeeded {
			t.Fatalf("%s: needs %v, approval %s", p.ID, p.Needs, p.Approval)
		}
		if w := call(h, "PUT", "/api/plugins/"+p.ID, `{"enabled":true}`, admin); w.Code != http.StatusConflict {
			t.Errorf("%s: turned on without approval (%d)", p.ID, w.Code)
		}
		ids := []string{}
		for _, n := range *p.Needs {
			ids = append(ids, n.ID)
		}
		body, _ := json.Marshal(map[string]any{"enabled": true, "approve": ids})
		if w := call(h, "PUT", "/api/plugins/"+p.ID, string(body), admin); w.Code != http.StatusNoContent {
			t.Errorf("%s: %d %s", p.ID, w.Code, w.Body)
		}
	}
	load()
	for _, p := range page.Plugins {
		if p.Approval != plugins.ApprovalOK {
			t.Errorf("%s: approval = %s", p.ID, p.Approval)
		}
	}
}
