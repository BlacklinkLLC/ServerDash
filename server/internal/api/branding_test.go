package api

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"serverdash/internal/auth"
	"serverdash/internal/plugins"
	"serverdash/internal/store"
)

func uploadImage(t *testing.T, h http.Handler, name, contentType, data, cookie string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreatePart(textproto.MIMEHeader{"Content-Disposition": {fmt.Sprintf(`form-data; name=%q; filename="x"`, name)}, "Content-Type": {contentType}})
	if err != nil {
		t.Fatal(err)
	}
	part.Write([]byte(data))
	form.Close()
	r := httptest.NewRequest("POST", "/api/settings/"+name, &body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	r.AddCookie(&http.Cookie{Name: auth.CookieName, Value: cookie})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func brandingServer(t *testing.T) (*Server, http.Handler) {
	s := testServer(t)
	s.cfg.DataDir = t.TempDir()
	s.plugins = plugins.New(s.store, filepath.Join(t.TempDir(), "plugins"), "", nil)
	return s, s.Routes()
}

func TestBrandImages(t *testing.T) {
	s, h := brandingServer(t)
	admin, viewer := signedIn(t, s, "admin", store.RoleAdmin), signedIn(t, s, "viewer", store.RoleViewer)
	for name, img := range brandImages {
		path := "/api/branding/" + name
		want(t, h, 404, "GET", path, "", "")
		if w := uploadImage(t, h, name, "image/png", testPNG, viewer); w.Code != 403 {
			t.Errorf("viewer uploads %s: %d", name, w.Code)
		}
		if w := uploadImage(t, h, name, "text/html", "<script>", admin); w.Code != 400 {
			t.Errorf("html as %s: %d", name, w.Code)
		}
		if w := uploadImage(t, h, name, "image/png", strings.Repeat("x", int(img.limit)+(65<<10)), admin); w.Code != 400 {
			t.Errorf("huge %s: %d", name, w.Code)
		}
		if w := uploadImage(t, h, name, "image/png", testPNG, admin); w.Code != 200 || !strings.Contains(w.Body.String(), path+"?v=") {
			t.Errorf("upload %s: %d %s", name, w.Code, w.Body)
		}
		// Another format takes the first one's place.
		if w := uploadImage(t, h, name, "image/svg+xml", "<svg/>", admin); w.Code != 200 {
			t.Errorf("replace %s: %d", name, w.Code)
		}
		w := call(h, "GET", path, "", "")
		if w.Body.String() != "<svg/>" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") {
			t.Errorf("%s: %q %v", name, w.Body, w.Header())
		}
	}
	files, _ := os.ReadDir(s.brandingDir())
	if len(files) != len(brandImages) {
		t.Errorf("left over files: %v", files)
	}
	want(t, h, 200, "DELETE", "/api/settings/logo-light", "", admin)
	want(t, h, 404, "GET", "/api/branding/logo-light", "", "")
	want(t, h, 200, "GET", "/api/branding/logo", "", "")
}

func TestBrandText(t *testing.T) {
	s, h := brandingServer(t)
	admin := signedIn(t, s, "admin", store.RoleAdmin)
	settings := func() string { return call(h, "GET", "/api/settings", "", "").Body.String() }
	if got := settings(); !strings.Contains(got, `"headerText":"Server dashboard"`) || !strings.Contains(got, `"announcement":""`) {
		t.Errorf("defaults: %s", got)
	}
	for _, bad := range []string{
		`{"announcementLevel":"loud"}`, `{"helpUrl":"javascript:alert(1)"}`, `{"helpUrl":"help.example.com"}`, `{"helpUrl":"mailto:"}`,
		`{"announcement":"` + strings.Repeat("x", 301) + `"}`,
	} {
		want(t, h, 400, "PUT", "/api/settings", bad, admin)
	}
	want(t, h, 200, "PUT", "/api/settings", `{"headerText":" ","announcement":"Back at 10","announcementLevel":"warning","helpUrl":"mailto:help@example.com"}`, admin)
	want(t, h, 200, "PUT", "/api/settings", `{"refreshSeconds":10}`, admin)
	for _, part := range []string{`"headerText":""`, `"announcement":"Back at 10"`, `"announcementLevel":"warning"`, `"helpUrl":"mailto:help@example.com"`} {
		if got := settings(); !strings.Contains(got, part) {
			t.Errorf("%s missing from %s", part, got)
		}
	}
	want(t, h, 200, "PUT", "/api/settings", `{"announcement":"","helpUrl":""}`, admin)
	if got := settings(); !strings.Contains(got, `"announcement":""`) || !strings.Contains(got, `"helpUrl":""`) {
		t.Errorf("not cleared: %s", got)
	}
}
