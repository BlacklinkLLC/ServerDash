package api

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"serverdash/internal/auth"
	"serverdash/internal/sso"
	"serverdash/internal/store"
)

// How often a provider is asked again for a picture whose address is the same.
const avatarRefresh = 24 * time.Hour

func avatarURL(userID int64, a store.Avatar) string {
	if a.Version == 0 || a.Source == store.AvatarNone {
		return ""
	}
	return "/api/users/" + strconv.FormatInt(userID, 10) + "/avatar?v=" + strconv.FormatInt(a.Version, 36)
}

// refreshAvatar gets someone's picture from the provider they just signed in
// with, unless they chose another one here. It doesn't hold up the request.
func (s *Server) refreshAvatar(user store.User, issuer, picture string) {
	if picture == "" {
		return
	}
	type fetched struct {
		picture string
		at      time.Time
	}
	if last, ok := s.avatarSeen.Load(user.ID); ok && last.(fetched).picture == picture && time.Since(last.(fetched).at) < avatarRefresh {
		return
	}
	s.avatarSeen.Store(user.ID, fetched{picture, time.Now()})
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := s.fetchAvatar(ctx, user.ID, issuer, picture); err != nil {
			log.Printf("sso: no profile picture for %s: %v", user.Username, err)
		}
	}()
}

func (s *Server) fetchAvatar(ctx context.Context, userID int64, issuer, picture string) error {
	if a, err := s.store.GetAvatar(ctx, userID); err == nil && a.Source != store.AvatarSSO {
		return nil
	}
	contentType, data, err := sso.FetchPicture(ctx, issuer, picture)
	if err != nil {
		return err
	}
	return s.store.SetAvatar(ctx, userID, store.Avatar{Source: store.AvatarSSO, Type: contentType, Data: data})
}

func (s *Server) handleGetAvatar(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	// Who else has an account is only for those who manage them.
	if user, _ := auth.UserFromContext(r.Context()); user.ID != id && !user.Can(store.PermUsersManage) {
		writeError(w, http.StatusNotFound, store.ErrNotFound)
		return
	}
	a, err := s.store.GetAvatar(r.Context(), id)
	if err != nil || len(a.Data) == 0 {
		writeError(w, http.StatusNotFound, store.ErrNotFound)
		return
	}
	w.Header().Set("Content-Type", a.Type)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(a.Data)
}

type profileAvatar struct {
	Source string `json:"source"` // upload | sso | none, or "" when there never was one
	// SignIn means the sign-in provider has a picture to go back to.
	SignIn bool `json:"signIn"`
}

func (s *Server) writeProfileAvatar(w http.ResponseWriter, r *http.Request, userID int64) {
	a, err := s.store.GetAvatar(r.Context(), userID)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	_, picture, _ := s.store.IdentityPicture(r.Context(), userID)
	writeJSON(w, http.StatusOK, profileAvatar{a.Source, picture != ""})
}

func (s *Server) handleProfileAvatar(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	s.writeProfileAvatar(w, r, user.ID)
}

// handleUploadAvatar takes the image itself as the request's body.
func (s *Server) handleUploadAvatar(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, sso.MaxPicture))
	if err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, errors.New("the picture must be 1 MB or smaller"))
		return
	}
	contentType := sso.ImageType(data)
	if contentType == "" {
		writeError(w, http.StatusBadRequest, errors.New("use a PNG, JPEG, GIF or WebP picture"))
		return
	}
	if err := s.store.SetAvatar(r.Context(), user.ID, store.Avatar{Source: store.AvatarUpload, Type: contentType, Data: data}); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.writeProfileAvatar(w, r, user.ID)
}

func (s *Server) handleRemoveOwnAvatar(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	if err := s.store.SetAvatar(r.Context(), user.ID, store.Avatar{Source: store.AvatarNone}); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.writeProfileAvatar(w, r, user.ID)
}

// handleUseSignInAvatar goes back to the provider's picture.
func (s *Server) handleUseSignInAvatar(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	issuer, picture, err := s.store.IdentityPicture(r.Context(), user.ID)
	if err == nil && picture == "" {
		writeError(w, http.StatusNotFound, errors.New("your sign-in provider didn't send a picture"))
		return
	}
	if err == nil {
		err = s.store.ForgetAvatar(r.Context(), user.ID)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if err := s.fetchAvatar(r.Context(), user.ID, issuer, picture); err != nil {
		log.Printf("sso: no profile picture for %s: %v", user.Username, err)
		writeError(w, http.StatusBadGateway, errors.New("couldn't get the picture from your sign-in provider"))
		return
	}
	s.writeProfileAvatar(w, r, user.ID)
}

// handleRemoveAvatar lets an admin take down someone else's picture.
func (s *Server) handleRemoveAvatar(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if _, err := s.manageable(r, id); err != nil {
		writeError(w, statusForRoleErr(err), err)
		return
	}
	if err := s.store.SetAvatar(r.Context(), id, store.Avatar{Source: store.AvatarNone}); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
