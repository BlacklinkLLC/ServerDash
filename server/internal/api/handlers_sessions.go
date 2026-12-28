package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"serverdash/internal/auth"
	"serverdash/internal/store"
)

// startSession signs someone in on this browser.
func (s *Server) startSession(w http.ResponseWriter, r *http.Request, user store.User, via string) error {
	sess, err := s.store.CreateSession(r.Context(), user.ID, store.Device{IP: s.clientIP(r), Agent: r.UserAgent(), Via: via})
	if err != nil {
		return err
	}
	auth.SetSessionCookie(w, r, sess)
	return nil
}

// seenEvery is how exact "last used" is. Every request would mean a write
// every few seconds for each open dashboard.
const seenEvery = 5 * time.Minute

func (s *Server) sawSession(r *http.Request, token string, last time.Time) {
	if time.Since(last) < seenEvery {
		return
	}
	if err := s.store.SawSession(r.Context(), token, s.clientIP(r)); err != nil {
		log.Printf("sessions: %v", err)
	}
}

// PruneSessions removes the ones that expired, now and then daily.
func (s *Server) PruneSessions(every time.Duration) {
	for {
		if err := s.store.DeleteExpiredSessions(context.Background()); err != nil {
			log.Printf("sessions: prune: %v", err)
		}
		time.Sleep(every)
	}
}

type sessionDTO struct {
	ID        string `json:"id"`
	Current   bool   `json:"current"`
	IP        string `json:"ip,omitempty"`
	Agent     string `json:"agent,omitempty"`
	Via       string `json:"via,omitempty"`
	CreatedAt string `json:"createdAt"`
	LastSeen  string `json:"lastSeen,omitempty"`
}

func sessionToken(r *http.Request) string {
	if c, err := r.Cookie(auth.CookieName); err == nil {
		return c.Value
	}
	return ""
}

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	list, err := s.store.Sessions(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	out := struct {
		Sessions []sessionDTO `json:"sessions"`
		// Access means Cloudflare Access also signs this person in, which
		// has no sessions here to end.
		Access bool `json:"access"`
	}{Sessions: make([]sessionDTO, 0, len(list))}
	for _, sess := range list {
		d := sessionDTO{ID: sess.PublicID(), Current: sess.Token == sessionToken(r), IP: sess.IP, Agent: sess.Agent, Via: sess.Via, CreatedAt: sess.CreatedAt.Format(timeFormat)}
		if !sess.LastSeen.IsZero() {
			d.LastSeen = sess.LastSeen.Format(timeFormat)
		}
		out.Sessions = append(out.Sessions, d)
	}
	if a := s.sso.Access(); a != nil {
		_, out.Access, _ = a.Identify(r)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleEndSession(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	list, err := s.store.Sessions(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	for _, sess := range list {
		if sess.PublicID() != r.PathValue("id") {
			continue
		}
		if err := s.store.DeleteSession(r.Context(), sess.Token); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		auditOf(r).Target = user.Username
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	writeError(w, http.StatusNotFound, errors.New("that device is already signed out"))
}

// handleEndOtherSessions keeps only the browser that asks.
func (s *Server) handleEndOtherSessions(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	if err := s.store.DeleteSessions(r.Context(), user.ID, sessionToken(r)); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleEndUserSessions signs someone else out everywhere.
func (s *Server) handleEndUserSessions(w http.ResponseWriter, r *http.Request) {
	id, ok := s.otherUser(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteSessions(r.Context(), id, ""); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// otherUser reads which account a request is about and checks that the
// caller may manage it. Their own is under Preferences.
func (s *Server) otherUser(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return 0, false
	}
	if actor, ok := auth.UserFromContext(r.Context()); ok && actor.ID == id {
		writeError(w, http.StatusBadRequest, errors.New("change your own under Preferences → Security"))
		return 0, false
	}
	if _, err := s.manageable(r, id); err != nil {
		writeError(w, statusForRoleErr(err), err)
		return 0, false
	}
	return id, true
}
