package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"serverdash/internal/alerts"
)

var errAlertsUnavailable = errors.New("email alerts are unavailable; see the ServerDash log")

func (s *Server) handleGetAlerts(w http.ResponseWriter, r *http.Request) {
	if s.alerts == nil {
		writeError(w, http.StatusServiceUnavailable, errAlertsUnavailable)
		return
	}
	v, err := s.alerts.View(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleUpdateAlerts(w http.ResponseWriter, r *http.Request) {
	if s.alerts == nil {
		writeError(w, http.StatusServiceUnavailable, errAlertsUnavailable)
		return
	}
	req := struct {
		alerts.Settings
		alerts.Secrets
	}{Settings: alerts.Defaults()}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	for name, v := range map[string]*string{"Resend key": req.ResendKey, "SMTP password": req.SMTPPassword} {
		if v != nil {
			auditOf(r).Detail += ", " + name + " changed" // never the value
		}
	}
	if err := s.alerts.Save(r.Context(), req.Settings, req.Secrets); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleGetAlerts(w, r)
}

func (s *Server) handleTestAlert(w http.ResponseWriter, r *http.Request) {
	if s.alerts == nil {
		writeError(w, http.StatusServiceUnavailable, errAlertsUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	if err := s.alerts.SendTest(ctx); err != nil {
		// Not 502: proxies such as Cloudflare may replace that response with
		// their own page, hiding the provider's error.
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "sent"})
}
