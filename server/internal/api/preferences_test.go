package api

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"serverdash/internal/plugins"
	"serverdash/internal/store"
)

func TestPreferencesBelongToOnePersonAndHoldOnlyTheirChoices(t *testing.T) {
	s := testServer(t)
	s.plugins = plugins.New(s.store, filepath.Join(t.TempDir(), "plugins"), "", nil)
	h := s.Routes()
	ann := signedIn(t, s, "ann", store.RoleViewer)
	ben := signedIn(t, s, "ben", store.RoleViewer)

	want(t, h, http.StatusOK, "PUT", "/api/preferences", `{"theme":"auto","accentColor":"#2dd4bf"}`, ann)
	get := func(cookie string) map[string]any {
		out := map[string]any{}
		if err := json.Unmarshal(call(h, "GET", "/api/preferences", "", cookie).Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	if got := get(ann); len(got) != 2 || got["theme"] != "auto" || got["accentColor"] != "#2dd4bf" {
		t.Errorf("ann's preferences: %v", got)
	}
	if got := get(ben); len(got) != 0 {
		t.Errorf("ben sees someone else's preferences: %v", got)
	}
	if body := call(h, "GET", "/api/settings", "", "").Body.String(); strings.Contains(body, "#2dd4bf") {
		t.Error("one person's color changed everyone's")
	}

	for _, bad := range []string{`{"accentColor":"red"}`, `{"accentColor":"#fff;x"}`, `{"theme":"neon"}`} {
		want(t, h, http.StatusBadRequest, "PUT", "/api/preferences", bad, ann)
	}
	want(t, h, http.StatusNoContent, "DELETE", "/api/preferences", "", ann)
	if got := get(ann); len(got) != 0 {
		t.Errorf("still there after a reset: %v", got)
	}
}
