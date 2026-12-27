package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"serverdash/internal/sso"
	"serverdash/internal/store"
)

const testPNG = "\x89PNG\x0d\x0a\x1a\x0a and the rest"

func TestOwnPicture(t *testing.T) {
	s := testServer(t)
	h := s.Routes()
	ann, ben := signedIn(t, s, "ann", store.RoleViewer), signedIn(t, s, "ben", store.RoleViewer)
	admin := signedIn(t, s, "admin", store.RoleAdmin)
	path := fmt.Sprintf("/api/users/%d/avatar", idOf(t, s, "ann"))

	want(t, h, 404, "GET", path, "", ann)
	want(t, h, 400, "PUT", "/api/profile/avatar", `<svg xmlns="http://www.w3.org/2000/svg"/>`, ann)
	want(t, h, 413, "PUT", "/api/profile/avatar", testPNG+strings.Repeat("x", sso.MaxPicture), ann)
	want(t, h, 200, "PUT", "/api/profile/avatar", testPNG, ann)
	w := call(h, "GET", path, "", ann)
	if w.Body.String() != testPNG || w.Header().Get("Content-Type") != "image/png" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("picture: %q %v", w.Body, w.Header())
	}
	if me := call(h, "GET", "/api/auth/me", "", ann).Body.String(); !strings.Contains(me, path+"?v=") {
		t.Errorf("me: %s", me)
	}
	want(t, h, 404, "GET", path, "", ben)
	want(t, h, 401, "GET", path, "", "")
	want(t, h, 403, "DELETE", path, "", ben)
	want(t, h, 200, "GET", path, "", admin)
	if list := call(h, "GET", "/api/users", "", admin).Body.String(); strings.Count(list, "avatarUrl") != 1 {
		t.Errorf("users: %s", list)
	}
	want(t, h, 204, "DELETE", path, "", admin)
	want(t, h, 404, "GET", path, "", ann)
	want(t, h, 404, "POST", "/api/profile/avatar/sign-in", "", ann) // never used single sign-on
}

func TestPictureFromSignIn(t *testing.T) {
	s := testServer(t)
	h := s.Routes()
	ctx := context.Background()
	fetches := 0
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fetches++; w.Write([]byte(testPNG)) }))
	defer provider.Close()

	cookie := signedIn(t, s, "ann", store.RoleViewer)
	user := idOf(t, s, "ann")
	id := sso.Identity{Issuer: provider.URL, Subject: "1", Picture: provider.URL + "/me.png"}
	if _, err := s.userForIdentity(ctx, id); err == nil {
		t.Fatal("not approved yet")
	}
	list, _ := s.store.ListIdentities(ctx)
	if err := s.store.LinkIdentity(ctx, list[0].ID, user); err != nil {
		t.Fatal(err)
	}
	if fetches != 0 {
		t.Error("fetched a picture for someone who isn't approved")
	}
	for range 3 { // Cloudflare Access does this on every request
		if _, err := s.userForIdentity(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	source := func() string { a, _ := s.store.GetAvatar(ctx, user); return a.Source }
	for i := 0; source() == "" && i < 200; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if source() != store.AvatarSSO || fetches != 1 {
		t.Fatalf("source %q after %d fetches", source(), fetches)
	}

	// Their own choice wins over the provider's.
	for _, choose := range [][2]string{{"PUT", testPNG + "!"}, {"DELETE", ""}} {
		want(t, h, 200, choose[0], "/api/profile/avatar", choose[1], cookie)
		before := source()
		if err := s.fetchAvatar(ctx, user, id.Issuer, id.Picture); err != nil {
			t.Fatal(err)
		}
		if err := s.store.SetAvatar(ctx, user, store.Avatar{Source: store.AvatarSSO, Type: "image/png", Data: []byte("x")}); err != nil {
			t.Fatal(err)
		}
		if source() != before {
			t.Errorf("signing in replaced %q", before)
		}
	}
	want(t, h, 200, "POST", "/api/profile/avatar/sign-in", "", cookie)
	if source() != store.AvatarSSO {
		t.Errorf("source %q after going back", source())
	}
}
