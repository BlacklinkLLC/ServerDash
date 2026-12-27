package api

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"serverdash/internal/auth"
	"serverdash/internal/sso"
	"serverdash/internal/store"
)

const flowCookie = "serverdash_oidc"

func (s *Server) setFlowCookie(w http.ResponseWriter, r *http.Request, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: flowCookie, Value: value, Path: "/api/auth/oidc", MaxAge: maxAge,
		HttpOnly: true, Secure: auth.IsHTTPS(r), SameSite: http.SameSiteLaxMode,
	})
}

// signInPage returns to the sign-in page with a fixed code, never a message
// from the provider: anyone can put text in a link.
func signInPage(w http.ResponseWriter, r *http.Request, code string) {
	http.Redirect(w, r, "/?sso="+code, http.StatusSeeOther)
}

// ssoPending is a visitor a provider vouches for, but no admin has approved.
type ssoPending struct {
	Name string `json:"name"` // their own email or name
	Via  string `json:"via"`  // access | oidc
	// Approved means signing in again will work now.
	Approved bool `json:"approved"`
}

// handleAuthProviders tells the sign-in page what it can offer. The waiting
// page keeps asking, so this must not add anyone to the admin's list:
// otherwise a dismissed request would come straight back.
func (s *Server) handleAuthProviders(w http.ResponseWriter, r *http.Request) {
	out := struct {
		OIDC    string      `json:"oidc,omitempty"` // button label
		Pending *ssoPending `json:"pending,omitempty"`
	}{}
	approved := func(id sso.Identity) bool {
		_, err := s.store.UserByIdentity(r.Context(), id.Issuer, id.Subject)
		return err == nil
	}
	if o := s.sso.OIDC(); o != nil {
		out.OIDC = o.Name()
		if id, ok := s.waiting.find(r); ok {
			out.Pending = &ssoPending{id.Label(), "oidc", approved(id)}
		}
	}
	if a := s.sso.Access(); a != nil && out.Pending == nil {
		if id, ok, _ := a.Identify(r); ok {
			out.Pending = &ssoPending{id.Label(), "access", approved(id)}
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleOIDCLogin(w http.ResponseWriter, r *http.Request) {
	provider := s.sso.OIDC()
	if provider == nil {
		writeError(w, http.StatusNotFound, errors.New("single sign-on isn't set up"))
		return
	}
	target, flow, err := provider.Begin()
	if err != nil {
		log.Printf("sso: can't reach the provider: %v", err)
		signInPage(w, r, "unavailable")
		return
	}
	s.setFlowCookie(w, r, flow.Encode(), 600)
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func (s *Server) handleOIDCCallback(w http.ResponseWriter, r *http.Request) {
	provider := s.sso.OIDC()
	if provider == nil {
		writeError(w, http.StatusNotFound, errors.New("single sign-on isn't set up"))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	var flow sso.Flow
	ok := false
	if c, err := r.Cookie(flowCookie); err == nil {
		flow, ok = sso.DecodeFlow(c.Value)
	}
	entry := auditOf(r)
	entry.Detail, entry.Result = "OIDC", store.AuditFailed
	s.setFlowCookie(w, r, "", -1) // each attempt can be used once
	if !ok {
		signInPage(w, r, "expired")
		return
	}
	q := r.URL.Query()
	if q.Get("error") != "" {
		signInPage(w, r, "cancelled")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	id, err := provider.Finish(ctx, flow, q.Get("state"), q.Get("code"))
	if errors.Is(err, sso.ErrState) {
		signInPage(w, r, "expired")
		return
	} else if err != nil {
		log.Printf("sso: sign-in failed: %v", err)
		signInPage(w, r, "failed")
		return
	}
	user, err := s.userForIdentity(r.Context(), id)
	entry.Target = id.Label()
	if errors.Is(err, store.ErrNotFound) {
		entry.Result, entry.Detail = store.AuditDenied, "OIDC, waiting for approval"
		if token, ok := s.waiting.add(id); ok {
			setWaitingCookie(w, r, token)
		}
		signInPage(w, r, "pending")
		return
	}
	var sess store.Session
	if err == nil {
		sess, err = s.store.CreateSession(r.Context(), user.ID)
	}
	if err != nil {
		log.Printf("sso: %v", err)
		signInPage(w, r, "failed")
		return
	}
	entry.User, entry.Role, entry.Result = user.Username, string(user.Role), store.AuditSuccess
	setWaitingCookie(w, r, "")
	auth.SetSessionCookie(w, r, sess)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// userForIdentity finds the approved account for a verified identity. Anyone
// else is put on the admin's waiting list and gets ErrNotFound.
func (s *Server) userForIdentity(ctx context.Context, id sso.Identity) (store.User, error) {
	user, err := s.store.UserByIdentity(ctx, id.Issuer, id.Subject)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return user, err
	}
	if serr := s.store.SeenIdentity(ctx, store.Identity{
		Issuer: id.Issuer, Subject: id.Subject, Email: id.Email, EmailVerified: id.EmailVerified, Name: id.Name, Picture: id.Picture,
	}); serr != nil {
		log.Printf("sso: %v", serr)
	}
	if err == nil {
		s.refreshAvatar(user, id.Issuer, id.Picture)
	}
	return user, err
}

// accessUser signs in requests that came through Cloudflare Access.
func (s *Server) accessUser(r *http.Request) (store.User, bool) {
	access := s.sso.Access()
	if access == nil {
		return store.User{}, false
	}
	id, ok, err := access.Identify(r)
	if err != nil {
		log.Printf("sso: rejected a Cloudflare Access token from %s: %v", r.RemoteAddr, err)
	}
	if !ok {
		return store.User{}, false
	}
	user, err := s.userForIdentity(r.Context(), id)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		log.Printf("sso: %v", err)
		return store.User{}, false
	}
	s.auditAccess(r, id, user, err == nil)
	return user, err == nil
}

// auditAccess logs an Access sign-in. Access vouches for every request, so
// there's no single moment of signing in: the first request in 12 hours is
// the closest thing.
func (s *Server) auditAccess(r *http.Request, id sso.Identity, user store.User, ok bool) {
	key := fmt.Sprint(id.Issuer, " ", id.Subject, " ", ok)
	now := time.Now()
	if last, seen := s.accessSeen.Load(key); seen && now.Sub(last.(time.Time)) < 12*time.Hour {
		return
	}
	s.accessSeen.Store(key, now)
	e := store.AuditEntry{Action: "auth.login", Target: id.Label(), IP: s.clientIP(r), Result: store.AuditDenied, Detail: "Cloudflare Access, waiting for approval"}
	if ok {
		e.User, e.Role, e.Result, e.Detail = user.Username, string(user.Role), store.AuditSuccess, "Cloudflare Access"
	}
	s.audit(e)
}

// --- Settings ---

type ssoView struct {
	sso.View
	// Detected suggests settings from the admin's own connection.
	Detected *sso.AccessSettings `json:"detected,omitempty"`
	// You is who Cloudflare Access says the admin is.
	You *identityDTO `json:"you,omitempty"`
}

func (s *Server) handleGetSSO(w http.ResponseWriter, r *http.Request) {
	out := ssoView{View: s.sso.View()}
	if d, ok := sso.Detect(r); ok {
		out.Detected = &d
	}
	if a := s.sso.Access(); a != nil {
		if id, ok, _ := a.Identify(r); ok {
			// Admins usually have a session, so nothing has put them on the
			// list yet.
			if _, err := s.userForIdentity(r.Context(), id); err != nil && !errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusInternalServerError, err)
				return
			}
			list, err := s.store.ListIdentities(r.Context())
			if err != nil {
				writeError(w, http.StatusInternalServerError, err)
				return
			}
			for _, i := range list {
				if i.Issuer == id.Issuer && i.Subject == id.Subject {
					dto := newIdentityDTO(i)
					out.You = &dto
				}
			}
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleUpdateOIDC(w http.ResponseWriter, r *http.Request) {
	var req struct {
		sso.OIDCSettings
		ClientSecret *string `json:"clientSecret"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.ClientSecret != nil {
		auditOf(r).Detail += ", client secret changed" // never the value
	}
	s.ssoSaved(w, r, s.sso.SaveOIDC(r.Context(), req.OIDCSettings, req.ClientSecret))
}

func (s *Server) handleUpdateAccess(w http.ResponseWriter, r *http.Request) {
	var req sso.AccessSettings
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.ssoSaved(w, r, s.sso.SaveAccess(r.Context(), req, r))
}

func (s *Server) ssoSaved(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, sso.ErrInEnv), errors.Is(err, sso.ErrLockout):
		writeError(w, http.StatusConflict, err)
	case err != nil:
		writeError(w, http.StatusBadRequest, err)
	default:
		s.handleGetSSO(w, r)
	}
}

// --- Managing linked accounts (admin) ---

type identityDTO struct {
	ID            int64  `json:"id"`
	Issuer        string `json:"issuer"`
	Subject       string `json:"subject"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"emailVerified"`
	Name          string `json:"name"`
	UserID        int64  `json:"userId,omitempty"`
	Username      string `json:"username,omitempty"`
	LastSeen      string `json:"lastSeen"`
}

func newIdentityDTO(i store.Identity) identityDTO {
	return identityDTO{i.ID, i.Issuer, i.Subject, i.Email, i.EmailVerified, i.Name, i.UserID, i.Username, i.LastSeen.Format(timeFormat)}
}

func (s *Server) handleListIdentities(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListIdentities(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	out := make([]identityDTO, 0, len(list))
	for _, i := range list {
		out = append(out, newIdentityDTO(i))
	}
	writeJSON(w, http.StatusOK, out)
}

// handleApproveIdentity links a waiting identity to an existing account
// (userId), or creates one with the given role.
func (s *Server) handleApproveIdentity(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		UserID int64  `json:"userId"`
		Role   string `json:"role"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	// Linking lets whoever is waiting sign in as that account, so it needs
	// as much as changing the account does.
	var role store.RoleInfo
	if req.UserID != 0 {
		_, err = s.manageable(r, req.UserID)
	} else {
		role, err = s.grantable(r, req.Role)
	}
	if err != nil {
		writeError(w, statusForRoleErr(err), err)
		return
	}
	if req.UserID != 0 {
		err = s.store.LinkIdentity(r.Context(), id, req.UserID)
	} else {
		_, err = s.store.ApproveIdentity(r.Context(), id, role.ID)
	}
	if err != nil {
		writeError(w, statusForStoreErr(err), err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleDeleteIdentity(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	// Unlinking signs the account out.
	list, err := s.store.ListIdentities(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	for _, i := range list {
		if i.ID == id && i.UserID != 0 {
			if _, err := s.manageable(r, i.UserID); err != nil {
				writeError(w, statusForRoleErr(err), err)
				return
			}
		}
	}
	if err := s.store.DeleteIdentity(r.Context(), id); err != nil {
		writeError(w, statusForStoreErr(err), err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
