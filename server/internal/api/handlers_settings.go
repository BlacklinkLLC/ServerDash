package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	defaultAppName   = "ServerDash"
	defaultAccent    = "#ffb020"
	maxAppNameLength = 60
)

var (
	accentColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	errAccentColor     = errors.New("accent color must be a 6-digit hex code like #ffb020")
)

type settingsResponse struct {
	AppName           string              `json:"appName"`
	LogoURL           *string             `json:"logoUrl,omitempty"`
	LogoLightURL      *string             `json:"logoLightUrl,omitempty"`
	FaviconURL        *string             `json:"faviconUrl,omitempty"`
	SignInImageURL    *string             `json:"signInImageUrl,omitempty"`
	HeaderText        string              `json:"headerText"`
	Announcement      string              `json:"announcement"`
	AnnouncementLevel string              `json:"announcementLevel"`
	HelpLabel         string              `json:"helpLabel"`
	HelpURL           string              `json:"helpUrl"`
	AccentColor       string              `json:"accentColor"`
	Theme             string              `json:"theme"`
	SharedThemes      []customTheme       `json:"sharedThemes"`
	Density           string              `json:"density"`
	FontFamily        string              `json:"fontFamily"`
	BorderRadius      string              `json:"borderRadius"`
	BackgroundPattern string              `json:"backgroundPattern"`
	RefreshSeconds    float64             `json:"refreshSeconds"`
	WarnThreshold     int                 `json:"warnThreshold"`
	CritThreshold     int                 `json:"critThreshold"`
	LogoHeight        int                 `json:"logoHeight"`
	ShowSystem        bool                `json:"showSystem"`
	ShowContainers    bool                `json:"showContainers"`
	Widgets           []string            `json:"widgets"`
	WidgetLayout      []widgetLayout      `json:"widgetLayout,omitempty"`
	WidgetCatalog     []widgetCatalogItem `json:"widgetCatalog"`
	FooterText        string              `json:"footerText"`
	FooterLinks       []footerLink        `json:"footerLinks"`
	Tagline           string              `json:"tagline"`
	LoginMessage      string              `json:"loginMessage"`
	ShowBrandBadge    bool                `json:"showBrandBadge"`
	FaviconFromLogo   bool                `json:"faviconFromLogo"`
}

func settingString(s *Server, r *http.Request, key, def string) string {
	if v, ok, _ := s.store.GetSetting(r.Context(), key); ok && v != "" {
		return v
	}
	return def
}

func settingInt(s *Server, r *http.Request, key string, def int) int {
	if v, ok, _ := s.store.GetSetting(r.Context(), key); ok {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func settingFloat(s *Server, r *http.Request, key string, def float64) float64 {
	if v, ok, _ := s.store.GetSetting(r.Context(), key); ok {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			return n
		}
	}
	return def
}

func settingBool(s *Server, r *http.Request, key string, def bool) bool {
	v, ok, _ := s.store.GetSetting(r.Context(), key)
	if !ok {
		return def
	}
	return v == "true"
}

func (s *Server) currentSettings(r *http.Request) settingsResponse {
	catalog := s.widgetCatalog(r)
	widgets := append([]string(nil), builtinWidgetOrder...)
	layout := s.currentWidgetLayout(r)
	if len(layout) > 0 {
		widgets = widgetLayoutIDs(layout)
	} else if v, ok, _ := s.store.GetSetting(r.Context(), "overview_widgets"); ok {
		var legacy []string
		if json.Unmarshal([]byte(v), &legacy) == nil {
			widgets = legacy
		}
	}

	resp := settingsResponse{
		AppName:           settingString(s, r, "app_name", defaultAppName),
		LogoURL:           s.brandImageURL(r, "logo"),
		LogoLightURL:      s.brandImageURL(r, "logo-light"),
		FaviconURL:        s.brandImageURL(r, "favicon"),
		SignInImageURL:    s.brandImageURL(r, "sign-in-image"),
		HeaderText:        defaultHeaderText,
		Announcement:      settingString(s, r, "announcement", ""),
		AnnouncementLevel: settingString(s, r, "announcement_level", "info"),
		HelpLabel:         settingString(s, r, "help_label", ""),
		HelpURL:           settingString(s, r, "help_url", ""),
		AccentColor:       settingString(s, r, "accent_color", defaultAccent),
		ShowSystem:        settingBool(s, r, "dashboard_show_system", true),
		ShowContainers:    settingBool(s, r, "dashboard_show_containers", true),
		Theme:             settingString(s, r, "theme", "dark"),
		SharedThemes:      s.sharedThemes(r),
		Density:           settingString(s, r, "density", "comfortable"),
		FontFamily:        settingString(s, r, "font_family", defaultFontFamily),
		BorderRadius:      settingString(s, r, "border_radius", defaultBorderRadius),
		BackgroundPattern: settingString(s, r, "background_pattern", defaultBackgroundPattern),
		RefreshSeconds:    settingFloat(s, r, "refresh_seconds", 5),
		WarnThreshold:     settingInt(s, r, "warn_threshold", 75),
		CritThreshold:     settingInt(s, r, "crit_threshold", 90),
		LogoHeight:        settingInt(s, r, "logo_height", defaultLogoHeight),
		Widgets:           widgets,
		WidgetLayout:      layout,
		WidgetCatalog:     sortedCatalog(catalog),
		FooterText:        fmt.Sprintf("ServerDash by Blacklink Enterprise. ©%d Blacklink, Inc. All Rights Reserved.", time.Now().Year()),
		FooterLinks:       defaultFooterLinks(),
		Tagline:           "Built on Blacklink Enterprise",
		LoginMessage:      settingString(s, r, "login_message", "Sign in to continue."),
		ShowBrandBadge:    true,
		FaviconFromLogo:   settingBool(s, r, "favicon_from_logo", true),
	}
	// Empty means no text there, which isn't the same as never set.
	if v, ok, _ := s.store.GetSetting(r.Context(), "header_text"); ok {
		resp.HeaderText = v
	}
	return resp
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.currentSettings(r))
}

func (s *Server) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var req updateSettingsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	name := strings.TrimSpace(req.AppName)
	if name == "" {
		name = defaultAppName
	}
	if len(name) > maxAppNameLength {
		writeError(w, http.StatusBadRequest, fmt.Errorf("app name must be %d characters or fewer", maxAppNameLength))
		return
	}
	accent := strings.TrimSpace(req.AccentColor)
	if accent != "" && !accentColorPattern.MatchString(accent) {
		writeError(w, http.StatusBadRequest, errAccentColor)
		return
	}
	appearance, err := validateAppearancePatch(req.appearancePatch(), s.widgetCatalog(r))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := req.brandText.validate(appearance); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.checkSharedThemes(r, req.SharedThemes, appearance); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	for _, locked := range []string{"tagline", "footer_text", "footer_links", "show_brand_badge"} {
		delete(appearance, locked)
	}

	if err := s.store.SetSetting(r.Context(), "app_name", name); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if accent != "" {
		if err := s.store.SetSetting(r.Context(), "accent_color", accent); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
	}
	if req.ShowSystem != nil {
		if err := s.store.SetSetting(r.Context(), "dashboard_show_system", strconv.FormatBool(*req.ShowSystem)); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
	}
	if req.ShowContainers != nil {
		if err := s.store.SetSetting(r.Context(), "dashboard_show_containers", strconv.FormatBool(*req.ShowContainers)); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
	}
	for k, v := range appearance {
		if err := s.store.SetSetting(r.Context(), k, v); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
	}

	writeJSON(w, http.StatusOK, s.currentSettings(r))
}
