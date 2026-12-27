package api

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"serverdash/internal/plugins"
	"serverdash/internal/store"
)

func themeJSON(id, name, extra string) string {
	return fmt.Sprintf(`{"id":%q,"name":%q,"colors":{"bg":"#101020","surface":"#181830","text":"#eeeeff","accent":"#55b5ff"%s}}`, id, name, extra)
}

func TestSharedThemes(t *testing.T) {
	s := testServer(t)
	s.plugins = plugins.New(s.store, filepath.Join(t.TempDir(), "plugins"), "", nil)
	h := s.Routes()
	admin := signedIn(t, s, "admin", store.RoleAdmin)
	viewer := signedIn(t, s, "viewer", store.RoleViewer)
	ocean := themeJSON("custom-ocean1", "Ocean", "")
	settings := func() string { return call(h, "GET", "/api/settings", "", "").Body.String() }

	if !strings.Contains(settings(), `"sharedThemes":[]`) {
		t.Error("no themes should be an empty list")
	}
	want(t, h, http.StatusBadRequest, "PUT", "/api/settings", `{"theme":"custom-ocean1"}`, admin)
	want(t, h, http.StatusForbidden, "PUT", "/api/settings", `{"sharedThemes":[`+ocean+`]}`, viewer)
	want(t, h, http.StatusOK, "PUT", "/api/settings", `{"theme":"custom-ocean1","sharedThemes":[`+ocean+`]}`, admin)
	want(t, h, http.StatusOK, "PUT", "/api/settings", `{"refreshSeconds":10}`, admin)
	if got := settings(); !strings.Contains(got, `"theme":"custom-ocean1"`) || !strings.Contains(got, `"name":"Ocean"`) {
		t.Errorf("theme was not kept: %s", got)
	}
	// The default can't point at a theme that's gone.
	want(t, h, http.StatusOK, "PUT", "/api/settings", `{"sharedThemes":[]}`, admin)
	if got := settings(); !strings.Contains(got, `"theme":"dark"`) {
		t.Errorf("default theme after deleting it: %s", got)
	}
}

func TestOwnThemesAreCheckedAndPrivate(t *testing.T) {
	s := testServer(t)
	s.plugins = plugins.New(s.store, filepath.Join(t.TempDir(), "plugins"), "", nil)
	h := s.Routes()
	ann := signedIn(t, s, "ann", store.RoleViewer)
	ben := signedIn(t, s, "ben", store.RoleViewer)
	put := func(status int, themes ...string) {
		t.Helper()
		want(t, h, status, "PUT", "/api/preferences", `{"theme":"custom-aaaaaa","myThemes":[`+strings.Join(themes, ",")+`]}`, ann)
	}
	good := themeJSON("custom-aaaaaa", "Rosé", `,"muted":"#8888aa"`)
	put(http.StatusOK, good)
	for _, cookie := range []string{ben, ""} {
		if body := call(h, "GET", "/api/preferences", "", cookie).Body.String() + call(h, "GET", "/api/settings", "", cookie).Body.String(); strings.Contains(body, "Rosé") {
			t.Error("someone else can see ann's theme")
		}
	}

	put(http.StatusBadRequest, good, good)
	put(http.StatusBadRequest, themeJSON("dark", "Dark", ""))
	put(http.StatusBadRequest, themeJSON("custom-bbbbbb", " ", ""))
	put(http.StatusBadRequest, themeJSON("custom-bbbbbb", strings.Repeat("x", 41), ""))
	put(http.StatusBadRequest, themeJSON("custom-bbbbbb", "x", `,"muted":"red;} body{display:none"`))
	put(http.StatusBadRequest, themeJSON("custom-bbbbbb", "x", `,"font":"#112233"`))
	put(http.StatusBadRequest, `{"id":"custom-bbbbbb","name":"x","colors":{"bg":"#101020"}}`)
	many := make([]string, maxCustomThemes+1)
	for i := range many {
		many[i] = themeJSON(fmt.Sprintf("custom-%06d", i), "x", "")
	}
	put(http.StatusBadRequest, many...)
}
