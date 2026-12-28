package api

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"

	"serverdash/internal/auth"
	"serverdash/internal/store"
	"serverdash/internal/twostep"
)

const (
	stepCookie = "serverdash_step"
	// stepFor is how long someone has, once their password was right.
	stepFor = 5 * time.Minute
	// Someone who gets this far has the password, so there are few tries,
	// whatever address they come from.
	guessesPerCode = 10
)

var errStepExpired = errors.New("that took too long, so please sign in again")

// steps remembers people between their password and their second step, and
// between starting to add one and confirming it. It's lost in a restart,
// which only means starting over.
type steps struct {
	mu   sync.Mutex
	open map[string]step
}

type step struct {
	userID    int64
	until     time.Time
	challenge twostep.Bytes // for a passkey
	secret    string        // for an app being added
}

func (q *steps) put(key string, s step) {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := time.Now()
	if q.open == nil {
		q.open = map[string]step{}
	}
	for k, old := range q.open {
		if now.After(old.until) {
			delete(q.open, k)
		}
	}
	s.until = now.Add(stepFor)
	q.open[key] = s
}

func (q *steps) get(key string) (step, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	s, ok := q.open[key]
	return s, ok && time.Now().Before(s.until)
}

// take is get, for once only.
func (q *steps) take(key string) (step, bool) {
	s, ok := q.get(key)
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, still := q.open[key]; !still {
		return s, false
	}
	delete(q.open, key)
	return s, ok
}

func setStepCookie(w http.ResponseWriter, r *http.Request, token string) {
	age := int(stepFor.Seconds())
	if token == "" {
		age = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name: stepCookie, Value: token, Path: "/api/auth", MaxAge: age,
		HttpOnly: true, Secure: auth.IsHTTPS(r), SameSite: http.SameSiteStrictMode,
	})
}

// --- Signing in ---

type passkeyRef struct {
	ID   string `json:"id"`
	Host string `json:"host"` // the only address it works at
}

type stepNeeded struct {
	App       bool          `json:"app"`
	Passkeys  []passkeyRef  `json:"passkeys"`
	Challenge twostep.Bytes `json:"challenge"`
}

// askSecondStep answers a right password when that isn't enough.
func (s *Server) askSecondStep(w http.ResponseWriter, r *http.Request, user store.User, t store.TwoStep) {
	token, challenge := oauth2.GenerateVerifier(), twostep.NewChallenge()
	s.steps.put("sign-in "+token, step{userID: user.ID, challenge: challenge})
	setStepCookie(w, r, token)
	auditOf(r).Action = "auth.password-accepted"
	auditOf(r).Detail = "waiting for the second step"
	out := stepNeeded{App: t.App, Passkeys: []passkeyRef{}, Challenge: challenge}
	for _, p := range t.Passkeys {
		out.Passkeys = append(out.Passkeys, passkeyRef{p.ID, p.Host})
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"twoStep": out})
}

func (s *Server) handleSecondStep(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code    string             `json:"code"`
		Passkey *twostep.Assertion `json:"passkey"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	token := ""
	if c, err := r.Cookie(stepCookie); err == nil {
		token = "sign-in " + c.Value
	}
	pending, ok := s.steps.get(token)
	if !ok {
		auditOf(r).Result, auditOf(r).Detail = store.AuditDenied, "second step came too late"
		setStepCookie(w, r, "")
		writeError(w, http.StatusGone, errStepExpired)
		return
	}
	user, err := s.store.UserByID(r.Context(), pending.userID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, errInvalidCredentials)
		return
	}
	entry := auditOf(r)
	entry.Target = user.Username
	guess := fmt.Sprint("second step ", user.ID)
	if wait, ok := s.guesses.try(guess, guessesPerCode); !ok {
		tooManyGuesses(w, r, wait)
		return
	}
	how, err := s.checkSecondStep(r.Context(), user, pending.challenge, req.Code, req.Passkey)
	entry.Detail = "password and " + how
	if err != nil {
		writeError(w, http.StatusUnauthorized, err)
		return
	}
	// Two requests with one right answer sign in once.
	if _, ok := s.steps.take(token); !ok {
		writeError(w, http.StatusGone, errStepExpired)
		return
	}
	s.guesses.forget(guess)
	setStepCookie(w, r, "")
	if err := s.startSession(w, r, user, "password"); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	entry.User, entry.Role, entry.Target = user.Username, string(user.Role), ""
	writeJSON(w, http.StatusOK, s.userResponse(r.Context(), user))
}

// checkSecondStep also says, for the audit log, what was tried.
func (s *Server) checkSecondStep(ctx context.Context, user store.User, challenge twostep.Bytes, code string, a *twostep.Assertion) (how string, err error) {
	if a != nil {
		how = "passkey"
		t, err := s.store.TwoStep(ctx, user.ID)
		if err != nil {
			return how, err
		}
		id := passkeyID(a.ID)
		for _, p := range t.Passkeys {
			if p.ID != id {
				continue
			}
			count, err := p.Verify(challenge, *a)
			if err != nil {
				return how, err
			}
			if ok, err := s.store.UsedPasskey(ctx, p.ID, p.Count, count); err != nil || !ok {
				return how, errors.Join(errors.New("that passkey didn't work; try again"), err)
			}
			return how, nil
		}
		return how, errors.New("that passkey isn't on your account")
	}
	code = twostep.Tidy(code)
	ok := false
	if len(code) == 6 {
		how = "app code"
		ok, err = s.store.UseAppCode(ctx, user, code)
	} else {
		how = "recovery code"
		ok, err = s.store.UseRecoveryCode(ctx, user.ID, code)
	}
	if err == nil && !ok {
		err = errors.New("that code isn't right. Each one works only once, so wait for the next if you just used it")
	}
	return how, err
}

func passkeyID(id twostep.Bytes) string {
	raw, _ := id.MarshalJSON()
	return strings.Trim(string(raw), `"`)
}

// --- Your own second step ---

type passkeyDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Host      string `json:"host"`
	CreatedAt string `json:"createdAt"`
	LastUsed  string `json:"lastUsed,omitempty"`
}

func (s *Server) handleGetTwoStep(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	t, err := s.store.TwoStep(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	password, err := s.store.HasPassword(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	keys := []passkeyDTO{}
	for _, p := range t.Passkeys {
		d := passkeyDTO{ID: p.ID, Name: p.Name, Host: p.Host, CreatedAt: p.Created.Format(timeFormat)}
		if !p.LastUsed.IsZero() {
			d.LastUsed = p.LastUsed.Format(timeFormat)
		}
		keys = append(keys, d)
	}
	writeJSON(w, http.StatusOK, map[string]any{"hasPassword": password, "app": t.App, "passkeys": keys, "recovery": t.Recovery})
}

type twoStepRequest struct {
	Password string `json:"password"`
	Code     string `json:"code"`
	Remove   string `json:"remove"` // app, or a passkey's ID
	Name     string `json:"name"`

	Passkey twostep.NewPasskey `json:"passkey"`
}

func (s *Server) readTwoStep(w http.ResponseWriter, r *http.Request) (req twoStepRequest, user store.User, ok bool) {
	user, _ = auth.UserFromContext(r.Context())
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return req, user, false
	}
	w.Header().Set("Cache-Control", "no-store")
	return req, user, true
}

// samePerson asks for the password again before the second step is changed.
// Otherwise a browser left open would be enough to turn it off, or to add
// someone else's.
func (s *Server) samePerson(w http.ResponseWriter, r *http.Request, user store.User, password string) bool {
	guess := fmt.Sprint("password again ", user.ID)
	if wait, ok := s.guesses.try(guess, guessesPerName); !ok {
		tooManyGuesses(w, r, wait)
		return false
	}
	if _, err := s.store.VerifyPassword(r.Context(), user.Username, password); err != nil {
		// Not 401: the dashboard takes that for being signed out.
		writeError(w, http.StatusForbidden, errors.New("that isn't your password"))
		return false
	}
	s.guesses.forget(guess)
	return true
}

// handleStartApp hands out a secret, which counts once a code proves that
// the app has it.
func (s *Server) handleStartApp(w http.ResponseWriter, r *http.Request) {
	req, user, ok := s.readTwoStep(w, r)
	if !ok || !s.samePerson(w, r, user, req.Password) {
		return
	}
	secret := twostep.NewSecret()
	s.steps.put(fmt.Sprint("app ", user.ID), step{userID: user.ID, secret: secret})
	name := "ServerDash"
	if v, ok, _ := s.store.GetSetting(r.Context(), "app_name"); ok && v != "" {
		name = v
	}
	writeJSON(w, http.StatusOK, map[string]string{"secret": secret, "uri": twostep.AppURI(name, user.Username, secret)})
}

func (s *Server) handleConfirmApp(w http.ResponseWriter, r *http.Request) {
	req, user, ok := s.readTwoStep(w, r)
	if !ok {
		return
	}
	key := fmt.Sprint("app ", user.ID)
	pending, ok := s.steps.get(key)
	if !ok {
		writeError(w, http.StatusGone, errors.New("that took too long, so please start again"))
		return
	}
	at, ok := twostep.CheckCode(pending.secret, twostep.Tidy(req.Code), time.Now())
	if !ok {
		writeError(w, http.StatusBadRequest, errors.New("that code isn't right. If it keeps happening, check that the clocks of this server and your phone are right"))
		return
	}
	before, err := s.store.TwoStep(r.Context(), user.ID)
	if err == nil {
		err = s.store.SetApp(r.Context(), user, pending.secret, at)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.steps.take(key)
	s.addedStep(w, r, user, before)
}

func (s *Server) handleStartPasskey(w http.ResponseWriter, r *http.Request) {
	req, user, ok := s.readTwoStep(w, r)
	if !ok || !s.samePerson(w, r, user, req.Password) {
		return
	}
	t, err := s.store.TwoStep(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	// The browser then refuses to add the same one twice.
	have := []passkeyRef{}
	for _, p := range t.Passkeys {
		have = append(have, passkeyRef{p.ID, p.Host})
	}
	challenge := twostep.NewChallenge()
	s.steps.put(fmt.Sprint("passkey ", user.ID), step{userID: user.ID, challenge: challenge})
	writeJSON(w, http.StatusOK, map[string]any{"challenge": challenge, "user": twostep.Bytes(fmt.Sprint("serverdash ", user.ID)), "username": user.Username, "have": have})
}

func (s *Server) handleConfirmPasskey(w http.ResponseWriter, r *http.Request) {
	req, user, ok := s.readTwoStep(w, r)
	if !ok {
		return
	}
	pending, ok := s.steps.take(fmt.Sprint("passkey ", user.ID))
	if !ok {
		writeError(w, http.StatusGone, errors.New("that took too long, so please start again"))
		return
	}
	p, err := twostep.Register(pending.challenge, req.Passkey)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	name := []rune(strings.TrimSpace(req.Name))
	if len(name) == 0 {
		name = []rune("Passkey")
	}
	before, err := s.store.TwoStep(r.Context(), user.ID)
	if err == nil {
		err = s.store.AddPasskey(r.Context(), user.ID, p, string(name[:min(len(name), 60)]))
	}
	if errors.Is(err, store.ErrConflict) {
		writeError(w, http.StatusConflict, errors.New("that passkey is already in use, or you have too many"))
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.addedStep(w, r, user, before)
}

// addedStep hands out recovery codes along with someone's first way.
func (s *Server) addedStep(w http.ResponseWriter, r *http.Request, user store.User, before store.TwoStep) {
	codes := []string{}
	if !before.On() {
		var err error
		if codes, err = s.store.ReplaceRecoveryCodes(r.Context(), user.ID); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"recoveryCodes": codes})
}

func (s *Server) handleNewRecoveryCodes(w http.ResponseWriter, r *http.Request) {
	req, user, ok := s.readTwoStep(w, r)
	if !ok || !s.samePerson(w, r, user, req.Password) {
		return
	}
	t, err := s.store.TwoStep(r.Context(), user.ID)
	if err == nil && !t.On() {
		writeError(w, http.StatusConflict, errors.New("two-step sign-in is off"))
		return
	}
	codes := []string{}
	if err == nil {
		codes, err = s.store.ReplaceRecoveryCodes(r.Context(), user.ID)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"recoveryCodes": codes})
}

func (s *Server) handleRemoveStep(w http.ResponseWriter, r *http.Request) {
	req, user, ok := s.readTwoStep(w, r)
	if !ok || !s.samePerson(w, r, user, req.Password) {
		return
	}
	var err error
	if req.Remove == "app" {
		auditOf(r).Detail = "authenticator app"
		err = s.store.RemoveApp(r.Context(), user.ID)
	} else {
		auditOf(r).Detail = "passkey"
		err = s.store.RemovePasskey(r.Context(), user.ID, req.Remove)
	}
	if err != nil {
		writeError(w, statusForStoreErr(err), err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleRemoveUserTwoStep lets someone back in who lost their phone and
// their codes.
func (s *Server) handleRemoveUserTwoStep(w http.ResponseWriter, r *http.Request) {
	id, ok := s.otherUser(w, r)
	if !ok {
		return
	}
	if err := s.store.RemoveTwoStep(r.Context(), id); err != nil {
		log.Printf("two-step: %v", err)
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
