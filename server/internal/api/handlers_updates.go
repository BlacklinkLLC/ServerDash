package api

import (
	"context"
	"errors"
	"net/http"

	"serverdash/internal/selfupdate"
)

// checkout is ServerDash's own git checkout. found is false when it's known
// but this container can't see it.
func (s *Server) checkout(ctx context.Context) (dir string, found bool) {
	if s.cfg.InstallDir != "" {
		return s.cfg.InstallDir, true
	}
	if s.cfg.HostRoot == "" {
		return "", false // not a container
	}
	dir = selfupdate.ComposeDir(ctx)
	return dir, selfupdate.IsCheckout(dir)
}

func (s *Server) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	dir, found := s.checkout(r.Context())
	if !found {
		writeJSON(w, http.StatusOK, selfupdate.Status{Directory: dir})
		return
	}
	writeJSON(w, http.StatusOK, selfupdate.CheckStatus(r.Context(), dir))
}

func (s *Server) handleUpdateProgress(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, selfupdate.CurrentProgress())
}

func (s *Server) handleApplyUpdate(w http.ResponseWriter, r *http.Request) {
	dir, found := s.checkout(r.Context())
	if !found {
		dir = ""
	}
	if err := selfupdate.Apply(r.Context(), dir, s.cfg.DockerSocket, s.cfg.ComposeCmd, s.cfg.UpdateCmd); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, selfupdate.ErrRunning) {
			status = http.StatusConflict
		}
		writeError(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "updating",
	})
}
