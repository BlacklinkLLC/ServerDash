// Package config loads ServerDash's runtime configuration from environment variables.
package config

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	// ListenAddr is the address the Go API server binds to, e.g. ":8080".
	ListenAddr string
	// DockerHost is the Docker/Podman Engine API socket to connect to.
	// Podman's socket is API-compatible with Docker's, so the same client works for both.
	DockerHost string
	// DockerSocket is where that socket is on the host, when ServerDash runs
	// in a container that has it mounted. Self-update mounts it again.
	DockerSocket string
	// PublicHost is the externally reachable hostname the dashboard is served from,
	// used for CORS allow-listing and links generated in API responses.
	PublicHost string
	// HostRoot is where the host's root filesystem is bind-mounted, if at
	// all (e.g. "/rootfs" in the container deployment). Empty when running
	// directly on the host.
	HostRoot string
	// DBPath is where the SQLite database (users, sessions, nicknames,
	// automation rules, scripts) is stored.
	DBPath string
	// Kubeconfig is passed to kubectl as --kubeconfig; empty uses kubectl's
	// own default resolution (KUBECONFIG env, ~/.kube/config, in-cluster).
	Kubeconfig string
	// DataDir holds files that aren't right for SQLite (an uploaded logo,
	// today) — defaults to the SQLite database's own directory so both
	// live under the same mounted volume without extra configuration.
	DataDir string
	// ComposeCmd is the command a workflow's "compose_up" block (and the
	// self-update panel) runs, split on spaces (e.g. "docker compose" or
	// "podman-compose").
	ComposeCmd []string
	// InstallDir is ServerDash's own git checkout. A native install finds it
	// from where its program is. Empty means unknown: a container then looks
	// for its Compose directory (selfupdate.ComposeDir), and if that isn't
	// mounted either, the self-update panel says so.
	InstallDir string
	// WebDir, when set, is the built dashboard (web/dist) the Go server
	// serves itself — the native install's single-process mode.
	WebDir string
	// UpdateCmd is what self-update hands the rebuild to on a native
	// install (run via systemd-run so it outlives this process).
	UpdateCmd []string
	// SetupCode, when set, must be entered on the first-run setup screen
	// before the admin account can be created. The installer's web setup
	// option generates one, so whoever reaches the page first can't claim
	// the server.
	SetupCode string
	// PluginsDir holds the plugins that ship with ServerDash. Plugins an
	// admin adds go in DataDir/plugins instead.
	PluginsDir string
	// HistoryDetailedDays and HistoryHourlyDays are how long metrics history
	// is kept: every sample, and then only hourly averages.
	HistoryDetailedDays int
	HistoryHourlyDays   int

	// AuditDays is how long audit log entries are kept.
	AuditDays int
	// TrustedProxies lists proxies whose X-Forwarded-For header is believed.
	TrustedProxies string

	// Single sign-on. Each part is off unless its settings are filled in.
	OIDCIssuer, OIDCClientID, OIDCClientSecret string
	OIDCRedirectURL, OIDCName                  string
	AccessTeamDomain, AccessAudience           string
}

func Load() Config {
	dbPath := getEnv("SERVERDASH_DB_PATH", "./serverdash.db")
	// An empty value counts as not set. .env files made from older examples
	// have one, and systemd prefers it over the path in the service file.
	exe, _ := os.Executable()
	checkout := nativeCheckout(exe)
	return Config{
		ListenAddr:   listenAddr(),
		DockerHost:   resolveDockerHost(),
		DockerSocket: getEnv("SERVERDASH_DOCKER_SOCKET", "/var/run/docker.sock"),
		PublicHost:   getEnv("SERVERDASH_PUBLIC_HOST", ""),
		HostRoot:     getEnv("SERVERDASH_HOST_ROOT", ""),
		DBPath:       dbPath,
		Kubeconfig:   getEnv("SERVERDASH_KUBECONFIG", ""),
		DataDir:      getEnv("SERVERDASH_DATA_DIR", filepath.Dir(dbPath)),
		ComposeCmd:   strings.Fields(getEnv("SERVERDASH_COMPOSE_CMD", "docker compose")),
		InstallDir:   getEnv("SERVERDASH_INSTALL_DIR", checkout),
		WebDir:       getEnv("SERVERDASH_WEB_DIR", ""),
		UpdateCmd:    strings.Fields(getEnv("SERVERDASH_UPDATE_CMD", defaultUpdateCmd(checkout))),
		SetupCode:    takeSecretEnv("SERVERDASH_SETUP_CODE"),
		PluginsDir:   getEnv("SERVERDASH_PLUGINS_DIR", defaultPluginsDir()),

		HistoryDetailedDays: getEnvInt("SERVERDASH_HISTORY_DETAILED_DAYS", 7, 1, 90),
		HistoryHourlyDays:   getEnvInt("SERVERDASH_HISTORY_HOURLY_DAYS", 90, 1, 3650),

		AuditDays:      getEnvInt("SERVERDASH_AUDIT_DAYS", 365, 30, 3650),
		TrustedProxies: getEnv("SERVERDASH_TRUSTED_PROXIES", ""),

		OIDCIssuer:       getEnv("SERVERDASH_OIDC_ISSUER", ""),
		OIDCClientID:     getEnv("SERVERDASH_OIDC_CLIENT_ID", ""),
		OIDCClientSecret: takeSecretEnv("SERVERDASH_OIDC_CLIENT_SECRET"),
		OIDCRedirectURL:  getEnv("SERVERDASH_OIDC_REDIRECT_URL", ""),
		OIDCName:         getEnv("SERVERDASH_OIDC_NAME", ""),
		AccessTeamDomain: getEnv("SERVERDASH_ACCESS_TEAM_DOMAIN", ""),
		AccessAudience:   getEnv("SERVERDASH_ACCESS_AUD", ""),
	}
}

// candidateDockerHosts is tried, in order, when SERVERDASH_DOCKER_HOST
// isn't set explicitly: standard Docker socket first, then Podman's
// rootless and rootful socket locations, so ServerDash works out of the
// box against either runtime without configuration.
func resolveDockerHost() string {
	if v, ok := os.LookupEnv("SERVERDASH_DOCKER_HOST"); ok && v != "" {
		return v
	}

	candidates := []string{"/var/run/docker.sock"}
	if runtimeDir := os.Getenv("XDG_RUNTIME_DIR"); runtimeDir != "" {
		candidates = append(candidates, runtimeDir+"/podman/podman.sock")
	}
	candidates = append(candidates, "/run/podman/podman.sock")

	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return "unix://" + path
		}
	}
	return "unix:///var/run/docker.sock"
}

// listenAddr prefers an explicit SERVERDASH_LISTEN_ADDR. A native install
// serves the UI from this process, so it listens on SERVERDASH_PORT (the
// same .env key docker-compose publishes) when that's all that's set.
func listenAddr() string {
	if v := os.Getenv("SERVERDASH_LISTEN_ADDR"); v != "" {
		return v
	}
	if os.Getenv("SERVERDASH_WEB_DIR") != "" {
		return ":" + getEnv("SERVERDASH_PORT", "9900")
	}
	return ":8080"
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// takeSecretEnv reads a secret and removes it from the environment, so
// plugins, scripts and terminals started later don't inherit it.
func takeSecretEnv(key string) string {
	v := strings.TrimSpace(os.Getenv(key))
	_ = os.Unsetenv(key)
	return v
}

// nativeCheckout returns the git checkout a native install runs from: its
// program is <checkout>/bin/serverdash. Anything else gives "".
func nativeCheckout(exe string) string {
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	bin := filepath.Dir(exe)
	dir := filepath.Dir(bin)
	if filepath.Base(bin) != "bin" {
		return ""
	}
	for _, need := range []string{".git", "server/go.mod", "scripts/build-native.sh"} {
		if _, err := os.Stat(filepath.Join(dir, need)); err != nil {
			return ""
		}
	}
	return dir
}

// defaultUpdateCmd is the command the installer sets up, if it's there.
func defaultUpdateCmd(checkout string) string {
	const cli = "/usr/local/bin/serverdash"
	if checkout == "" {
		return ""
	}
	if _, err := os.Stat(cli); err != nil {
		return ""
	}
	return cli + " update"
}

// getEnvInt falls back, with a log line, when the value isn't a whole number
// between lo and hi: a typo shouldn't stop the dashboard from starting.
func getEnvInt(key string, fallback, lo, hi int) int {
	v := getEnv(key, "")
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n < lo || n > hi {
		log.Printf("config: %s must be a whole number from %d to %d; using %d", key, lo, hi, fallback)
		return fallback
	}
	return n
}

// defaultPluginsDir finds the bundled plugins: /app/plugins in the
// container image, or <checkout>/plugins next to a native bin/serverdash.
func defaultPluginsDir() string {
	candidates := []string{"/app/plugins"}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates, filepath.Join(dir, "plugins"), filepath.Join(dir, "..", "plugins"))
	}
	candidates = append(candidates, "./plugins", "../plugins")
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			if abs, err := filepath.Abs(c); err == nil {
				return abs
			}
			return c
		}
	}
	return ""
}
