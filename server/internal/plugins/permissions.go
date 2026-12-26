package plugins

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

// Permissions a plugin can ask for in plugin.json. ServerDash withholds what
// it hands out itself (paths, the Docker and Kubernetes connections) unless
// the matching one is approved. It can't confine what a script does beyond
// that: commands run as the same user as ServerDash. So this tells an admin
// what a plugin says it needs, and keeps honest plugins to it. It's not a
// sandbox for hostile ones.
const (
	PermNetwork     = "network"
	PermDocker      = "docker"
	PermKubernetes  = "kubernetes"
	PermHostFiles   = "host-files"
	PermHostControl = "host-control"
	PermData        = "serverdash-data"
	// PermFull can't be asked for. It stands in for a manifest that has no
	// "permissions" at all, as every plugin did before they existed.
	PermFull = "full-access"
)

var permissionLabels = map[string]string{
	PermNetwork:     "Connect to other servers and the internet",
	PermDocker:      "Control containers through Docker or Podman, which is as powerful as root",
	PermKubernetes:  "Use the Kubernetes cluster",
	PermHostFiles:   "Read this server's files",
	PermHostControl: "Change this server: services, packages or files",
	PermData:        "Read ServerDash's own database, including accounts and settings",
	PermFull:        "Everything ServerDash can do. This plugin doesn't say what it needs.",
}

type Permission struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Needs lists the plugin's permissions with their descriptions.
func (p *Plugin) Needs() []Permission {
	out := []Permission{}
	for _, id := range p.needs() {
		out = append(out, Permission{id, permissionLabels[id]})
	}
	return out
}

func (p *Plugin) needs() []string {
	if p.Permissions == nil {
		return []string{PermFull}
	}
	return *p.Permissions
}

func validatePermissions(list []string) error {
	seen := map[string]bool{}
	for _, id := range list {
		if _, ok := permissionLabels[id]; !ok || id == PermFull || seen[id] {
			return fmt.Errorf("permission %q is unknown or repeated", id)
		}
		seen[id] = true
	}
	return nil
}

func covers(approved, needs []string) bool {
	if slices.Contains(approved, PermFull) {
		return true
	}
	for _, n := range needs {
		if !slices.Contains(approved, n) {
			return false
		}
	}
	return true
}

// Approval states.
const (
	ApprovalOK     = "approved"
	ApprovalNeeded = "needed"
	// ApprovalLegacy: turned on before permissions existed. It keeps running
	// as it did, so that updating ServerDash doesn't break it, until an
	// admin reviews it.
	ApprovalLegacy = "review"
)

func (p *Plugin) Approval(st State) string {
	switch {
	case st.Approved == nil && st.Enabled:
		return ApprovalLegacy
	case st.Approved != nil && covers(st.Approved, p.needs()):
		return ApprovalOK
	}
	return ApprovalNeeded
}

var ErrNeedsApproval = errors.New("an admin has to approve what this plugin needs first, under Plugins → Manage")

// runnable returns why a plugin may not run, if it may not.
func (p *Plugin) runnable(st State) error {
	if !st.Enabled {
		return fmt.Errorf("plugin %s is disabled", p.Name)
	}
	if p.Approval(st) == ApprovalNeeded {
		return ErrNeedsApproval
	}
	return nil
}

// approve applies an admin's approval to st. seen is what the admin was
// shown, nil if they weren't approving anything. A plugin that changed after
// the page loaded needs another look.
func (m *Manager) approve(ctx context.Context, p *Plugin, st *State, seen []string) error {
	prev := m.State(ctx, p.ID)
	st.Approved = prev.Approved
	if seen != nil {
		if !covers(seen, p.needs()) {
			return errors.New("this plugin's permissions changed; reload the page and review them again")
		}
		st.Approved = append([]string{}, p.needs()...)
	}
	if st.Enabled && !prev.Enabled && (st.Approved == nil || !covers(st.Approved, p.needs())) {
		return ErrNeedsApproval
	}
	return nil
}

// passEnv lists what every plugin may see of ServerDash's own environment.
// The rest stays out: it can hold credentials meant for something else.
var passEnv = []string{
	"PATH", "HOME", "USER", "LOGNAME", "SHELL", "TERM", "TZ", "TMPDIR", "LANG", "LANGUAGE", "LC_*", "XDG_*",
	"HOST_PROC", "HOST_SYS", "SSL_CERT_FILE", "SSL_CERT_DIR",
	"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "ALL_PROXY", "http_proxy", "https_proxy", "no_proxy", "all_proxy",
}

func passes(name string, allowed []string) bool {
	for _, a := range allowed {
		if prefix, ok := strings.CutSuffix(a, "*"); a == name || ok && strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// baseEnv is the environment for a plugin before its own settings.
func (m *Manager) baseEnv(p *Plugin, st State) []string {
	if p.Approval(st) == ApprovalLegacy || p.Permissions == nil {
		return append(os.Environ(), m.Env...)
	}
	has := func(perm string) bool { return slices.Contains(*p.Permissions, perm) }
	allowed := slices.Clone(passEnv)
	if has(PermDocker) {
		allowed = append(allowed, "DOCKER_*", "CONTAINER_*")
	}
	if has(PermKubernetes) {
		allowed = append(allowed, "KUBE*")
	}
	if has(PermHostFiles) || has(PermHostControl) {
		allowed = append(allowed, "SERVERDASH_HOST_ROOT")
	}
	if has(PermData) {
		allowed = append(allowed, "SERVERDASH_DB_PATH", "SERVERDASH_DATA_DIR")
	}
	var env []string
	for _, kv := range append(os.Environ(), m.Env...) {
		if name, _, _ := strings.Cut(kv, "="); passes(name, allowed) {
			env = append(env, kv)
		}
	}
	// Without these the command-line tools would find the defaults anyway.
	if !has(PermDocker) {
		const none = "unix:///nonexistent/plugin-has-no-docker-permission.sock"
		env = append(env, "DOCKER_HOST="+none, "CONTAINER_HOST="+none)
	}
	if !has(PermKubernetes) {
		env = append(env, "KUBECONFIG=/dev/null")
	}
	return env
}
