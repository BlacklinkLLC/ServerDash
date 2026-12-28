package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"serverdash/internal/cluster"

	"serverdash/internal/auth"
	"serverdash/internal/sso"
	"serverdash/internal/store"
)

func (s *Server) handleSetupStatus(w http.ResponseWriter, r *http.Request) {
	count, err := s.store.UserCount(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"needsSetup": count == 0, "codeRequired": count == 0 && s.cfg.SetupCode != ""})
}

type setupRequest struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	SetupCode string `json:"setupCode,omitempty"`
}

// handleSetup creates the first admin account. It's only ever valid once —
// as soon as any user exists, this endpoint refuses, so it can't be used to
// mint a second admin without going through normal authenticated user
// management.
func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	count, err := s.store.UserCount(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if count > 0 {
		writeError(w, http.StatusConflict, errSetupAlreadyDone)
		return
	}

	var req setupRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	guess := "setup " + s.guessAddress(r)
	if wait, ok := s.guesses.try(guess, guessesPerName); !ok {
		tooManyGuesses(w, r, wait)
		return
	}
	if s.cfg.SetupCode != "" && !cluster.SecretsEqual(normalizeCode(req.SetupCode), normalizeCode(s.cfg.SetupCode)) {
		writeError(w, http.StatusForbidden, errors.New("that setup code isn't right; it was shown when ServerDash was installed (run `serverdash setup-code` to see it again)"))
		return
	}
	s.guesses.right(guess)
	if err := validateCredentials(req.Username, req.Password); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	user, err := s.store.CreateUser(r.Context(), req.Username, req.Password, store.RoleAdmin)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	if err := s.startSession(w, r, user, "password"); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	auditOf(r).User, auditOf(r).Role = user.Username, string(user.Role)
	writeJSON(w, http.StatusCreated, s.userResponse(r.Context(), user))
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req setupRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	entry := auditOf(r)
	entry.Detail = "password"
	address := "sign-in " + s.guessAddress(r)
	account := address + " " + req.Username[:min(len(req.Username), 100)]
	wait, ok := s.guesses.try(account, guessesPerName)
	if ok {
		wait, ok = s.guesses.try(address, guessesPerAddress)
	}
	if !ok {
		if s.usernameExists(r.Context(), req.Username) {
			entry.Target = req.Username
		}
		tooManyGuesses(w, r, wait)
		return
	}
	user, err := s.store.VerifyPassword(r.Context(), req.Username, req.Password)
	if err != nil {
		// People sometimes type their password in the username box, so a
		// name is only recorded if it belongs to an account.
		entry.Target = "unknown username"
		if s.usernameExists(r.Context(), req.Username) {
			entry.Target = req.Username
		}
		writeError(w, http.StatusUnauthorized, errInvalidCredentials)
		return
	}

	s.guesses.forget(account)
	s.guesses.right(address)
	entry.User, entry.Role = user.Username, string(user.Role)

	twoStep, err := s.store.TwoStep(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if twoStep.On() {
		s.askSecondStep(w, r, user, twoStep)
		return
	}
	if err := s.startSession(w, r, user, "password"); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, s.userResponse(r.Context(), user))
}

func (s *Server) usernameExists(ctx context.Context, name string) bool {
	users, _ := s.store.ListUsers(ctx)
	for _, u := range users {
		if u.Username == name {
			return true
		}
	}
	return false
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(auth.CookieName); err == nil {
		if user, err := s.store.UserBySession(r.Context(), cookie.Value); err == nil {
			auditOf(r).User, auditOf(r).Role = user.Username, string(user.Role)
		}
		_ = s.store.DeleteSession(r.Context(), cookie.Value)
	}
	auth.ClearSessionCookie(w, r)
	out := map[string]string{"status": "ok"}
	if user, ok := s.accessUser(r); ok {
		if auditOf(r).User == "" {
			auditOf(r).User, auditOf(r).Role = user.Username, string(user.Role)
		}
		// Otherwise Access would sign them straight back in.
		out["redirect"] = sso.AccessLogoutPath
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, errNotAuthenticated)
		return
	}
	writeJSON(w, http.StatusOK, s.userResponse(r.Context(), user))
}

type userDTO struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	RoleName string `json:"roleName"`
	// Permissions decide what the dashboard shows. The server checks them
	// again on every request.
	Permissions store.PermissionSet `json:"permissions"`
	CreatedAt   string              `json:"createdAt"`
	AvatarURL   string              `json:"avatarUrl,omitempty"`
}

func (s *Server) userResponse(ctx context.Context, u store.User) userDTO {
	a, _ := s.store.GetAvatar(ctx, u.ID)
	return newUserDTO(u, a)
}

func newUserDTO(u store.User, a store.Avatar) userDTO {
	return userDTO{ID: u.ID, Username: u.Username, Role: string(u.Role), RoleName: u.RoleName, Permissions: u.Permissions, CreatedAt: u.CreatedAt.Format(timeFormat), AvatarURL: avatarURL(u.ID, a)}
}

// normalizeCode makes setup-code entry forgiving: case, spaces, and the
// dashes the installer groups it with don't matter.
func normalizeCode(c string) string {
	return strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(c)))
}
