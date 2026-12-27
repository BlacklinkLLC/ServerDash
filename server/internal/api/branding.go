package api

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	defaultHeaderText     = "Server dashboard"
	maxAnnouncementLength = 300
)

// brandImage is a picture admins can upload. key names both the file in the
// data directory and the settings that go with it.
type brandImage struct {
	key   string
	label string
	limit int64
}

// brandImages are keyed by their path under /api/settings/ and /api/branding/.
var brandImages = map[string]brandImage{
	"logo":          {"logo", "logo", 2 << 20},
	"logo-light":    {"logo_light", "logo", 2 << 20},
	"favicon":       {"favicon", "icon", 1 << 20},
	"sign-in-image": {"sign_in_image", "picture", 8 << 20},
}

var brandImageTypes = map[string]string{
	"image/png":                "png",
	"image/jpeg":               "jpg",
	"image/svg+xml":            "svg",
	"image/webp":               "webp",
	"image/x-icon":             "ico",
	"image/vnd.microsoft.icon": "ico",
}

func (s *Server) brandingDir() string {
	return filepath.Join(s.cfg.DataDir, "branding")
}

func (s *Server) brandImageURL(r *http.Request, name string) *string {
	img := brandImages[name]
	if ext, ok, _ := s.store.GetSetting(r.Context(), img.key+"_ext"); !ok || ext == "" {
		return nil
	}
	version, _, _ := s.store.GetSetting(r.Context(), img.key+"_updated_at")
	url := "/api/branding/" + name + "?v=" + version
	return &url
}

func (s *Server) handleUploadBrandImage(name string) http.HandlerFunc {
	img := brandImages[name]
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, img.limit+(64<<10)) // the form around it
		file, header, err := r.FormFile(name)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("the %s is missing or larger than %d MB", img.label, img.limit>>20))
			return
		}
		defer file.Close()
		if r.MultipartForm != nil {
			defer r.MultipartForm.RemoveAll()
		}
		contentType := header.Header.Get("Content-Type")
		ext, ok := brandImageTypes[contentType]
		if !ok {
			writeError(w, http.StatusBadRequest, fmt.Errorf("unsupported image type %q (use PNG, JPEG, SVG, WebP, or ICO)", contentType))
			return
		}
		if err := s.saveBrandImage(r, img, ext, file); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, s.currentSettings(r))
	}
}

// saveBrandImage keeps the old image until the new one is completely written.
func (s *Server) saveBrandImage(r *http.Request, img brandImage, ext string, file io.Reader) error {
	dir := s.brandingDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, img.key+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, file)
	if err = errors.Join(err, tmp.Chmod(0o644), tmp.Close()); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), filepath.Join(dir, img.key+"."+ext)); err != nil {
		return err
	}
	removeBrandImage(dir, img, ext)
	if err := s.store.SetSetting(r.Context(), img.key+"_ext", ext); err != nil {
		return err
	}
	return s.store.SetSetting(r.Context(), img.key+"_updated_at", strconv.FormatInt(time.Now().UnixNano(), 36))
}

func (s *Server) handleDeleteBrandImage(name string) http.HandlerFunc {
	img := brandImages[name]
	return func(w http.ResponseWriter, r *http.Request) {
		removeBrandImage(s.brandingDir(), img, "")
		_ = s.store.DeleteSetting(r.Context(), img.key+"_ext")
		_ = s.store.DeleteSetting(r.Context(), img.key+"_updated_at")
		writeJSON(w, http.StatusOK, s.currentSettings(r))
	}
}

// removeBrandImage deletes the image in every format but keep.
func removeBrandImage(dir string, img brandImage, keep string) {
	for _, ext := range brandImageTypes {
		if ext != keep {
			_ = os.Remove(filepath.Join(dir, img.key+"."+ext))
		}
	}
}

func (s *Server) handleServeBrandImage(name string) http.HandlerFunc {
	img := brandImages[name]
	return func(w http.ResponseWriter, r *http.Request) {
		ext, ok, err := s.store.GetSetting(r.Context(), img.key+"_ext")
		if err != nil || !ok || ext == "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// An SVG opened on its own is a page, and could run scripts as
		// whoever is looking at it.
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
		http.ServeFile(w, r, filepath.Join(s.brandingDir(), img.key+"."+ext))
	}
}

// brandText is what admins can write in their own words.
type brandText struct {
	HeaderText        *string `json:"headerText"`
	Announcement      *string `json:"announcement"`
	AnnouncementLevel *string `json:"announcementLevel"`
	HelpLabel         *string `json:"helpLabel"`
	HelpURL           *string `json:"helpUrl"`
}

// validate adds the settings to save to out.
func (b brandText) validate(out map[string]string) error {
	for _, f := range []struct {
		value *string
		key   string
		label string
		limit int
	}{
		{b.HeaderText, "header_text", "header text", 40},
		{b.Announcement, "announcement", "announcement", maxAnnouncementLength},
		{b.HelpLabel, "help_label", "help link text", 40},
		{b.HelpURL, "help_url", "help link", 300},
	} {
		if f.value == nil {
			continue
		}
		v := strings.TrimSpace(*f.value)
		if len([]rune(v)) > f.limit {
			return fmt.Errorf("the %s must be %d characters or fewer", f.label, f.limit)
		}
		out[f.key] = v
	}
	if l := b.AnnouncementLevel; l != nil {
		if !slices.Contains([]string{"info", "warning", "critical"}, *l) {
			return fmt.Errorf("unknown announcement level %q", *l)
		}
		out["announcement_level"] = *l
	}
	if raw := out["help_url"]; raw != "" {
		u, err := url.Parse(raw)
		web := err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
		if !web && (err != nil || u.Scheme != "mailto" || u.Opaque == "") {
			return errors.New("the help link must start with https://, http:// or mailto:")
		}
	}
	return nil
}
