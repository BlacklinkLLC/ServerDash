package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxCustomThemes = 30
	maxThemeName    = 40
)

var (
	customThemeID = regexp.MustCompile(`^custom-[a-z0-9]{6,32}$`)
	// The value says whether a theme can't do without the color. The browser
	// works out the others (web/src/lib/themes.js).
	customThemeColors = map[string]bool{
		"bg": true, "surface": true, "text": true, "accent": true,
		"muted": false, "border": false, "success": false, "warning": false, "danger": false,
	}
)

// customTheme is a theme somebody made, either for everyone (a setting) or
// for themselves (a preference).
type customTheme struct {
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Colors map[string]string `json:"colors"`
}

// validateCustomThemes tidies the themes in place. The colors end up in style
// attributes, so nothing but hex codes gets through.
func validateCustomThemes(themes []customTheme) error {
	if len(themes) > maxCustomThemes {
		return fmt.Errorf("at most %d custom themes are allowed", maxCustomThemes)
	}
	seen := map[string]bool{}
	for i := range themes {
		t := &themes[i]
		if !customThemeID.MatchString(t.ID) || seen[t.ID] {
			return errors.New("a custom theme has an invalid or repeated id")
		}
		seen[t.ID] = true
		t.Name = strings.TrimSpace(t.Name)
		if t.Name == "" || utf8.RuneCountInString(t.Name) > maxThemeName || strings.ContainsFunc(t.Name, unicode.IsControl) {
			return fmt.Errorf("theme names must be 1 to %d characters", maxThemeName)
		}
		for key, color := range t.Colors {
			if _, ok := customThemeColors[key]; !ok {
				return fmt.Errorf("theme %q has an unknown color %q", t.Name, key)
			}
			if !accentColorPattern.MatchString(color) {
				return fmt.Errorf("theme %q: colors must be hex codes like #ffb020", t.Name)
			}
		}
		for key, required := range customThemeColors {
			if required && t.Colors[key] == "" {
				return fmt.Errorf("theme %q needs a %s color", t.Name, key)
			}
		}
	}
	return nil
}

func (s *Server) sharedThemes(r *http.Request) []customTheme {
	themes := []customTheme{}
	if raw, ok, _ := s.store.GetSetting(r.Context(), "shared_themes"); ok {
		_ = json.Unmarshal([]byte(raw), &themes)
	}
	return themes
}

// checkSharedThemes validates a settings change that involves custom themes
// and adds what to save to out. The default theme always has to exist, so
// deleting the one in use goes back to the standard one.
func (s *Server) checkSharedThemes(r *http.Request, changed *[]customTheme, out map[string]string) error {
	themes := s.sharedThemes(r)
	if changed != nil {
		themes = *changed
		if err := validateCustomThemes(themes); err != nil {
			return err
		}
		raw, _ := json.Marshal(themes)
		out["shared_themes"] = string(raw)
	}
	theme, picked := out["theme"]
	if !picked {
		theme = settingString(s, r, "theme", "dark")
	}
	if validThemes[theme] {
		return nil
	}
	for _, t := range themes {
		if t.ID == theme {
			return nil
		}
	}
	if picked {
		return errors.New("that theme doesn't exist on this server")
	}
	out["theme"] = "dark"
	return nil
}
