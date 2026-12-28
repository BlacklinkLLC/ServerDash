// Package selfupdate lets ServerDash check its own git checkout for
// upstream changes and, on request, pull and redeploy itself.
//
// The tricky part is that ServerDash runs inside the very container it
// would be replacing: a plain `git pull && docker compose up -d --build`
// run as a child of this process gets killed partway through when compose
// tears down the old container, since that child is still in this
// container's own process tree (even under pid: host, it's in this
// container's cgroup). Apply splits the two halves: the git pull runs
// synchronously here (safe — it only touches files, nothing gets torn
// down), then the actual rebuild+recreate is handed off to a detached
// sibling container, launched with `docker run -d`, which is independent
// of this container's lifecycle and keeps running (and finishes the
// recreate) even after this process is gone.
package selfupdate

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type Status struct {
	Enabled bool `json:"enabled"`
	// Directory is set while Enabled is false when the checkout was found on
	// the host but isn't mounted into this container.
	Directory     string   `json:"directory,omitempty"`
	Branch        string   `json:"branch,omitempty"`
	CurrentCommit string   `json:"currentCommit,omitempty"`
	RemoteCommit  string   `json:"remoteCommit,omitempty"`
	CommitsBehind int      `json:"commitsBehind"`
	Log           []string `json:"log,omitempty"`
	CheckedAt     string   `json:"checkedAt,omitempty"`
	Error         string   `json:"error,omitempty"`
}

const gitTimeout = 30 * time.Second

// safeDir is passed to every git invocation: ServerDash's container runs
// as root while the mounted checkout is typically host-user-owned, which
// git's ownership check refuses by default. Scoped to this one directory
// rather than a blanket `safe.directory = *`.
func gitArgs(dir string, args ...string) []string {
	return append([]string{"-c", "safe.directory=" + dir, "-C", dir}, args...)
}

// runGit runs git as whoever owns the checkout. ServerDash runs as root, and
// files root leaves in .git would stop the owner from using git there.
func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	if owner := checkoutOwner(dir); owner != nil {
		if out, err := gitAs(ctx, owner, dir, args...); err == nil {
			return out, nil
		}
		// Older versions did leave such files, and only root can get past
		// those.
	}
	return gitAs(ctx, nil, dir, args...)
}

// checkoutOwner is nil when there's no need, or no way, to switch user.
func checkoutOwner(dir string) *syscall.Credential {
	st, err := os.Stat(dir)
	if err != nil || os.Geteuid() != 0 {
		return nil
	}
	sys, ok := st.Sys().(*syscall.Stat_t)
	if !ok || sys.Uid == 0 {
		return nil
	}
	return &syscall.Credential{Uid: sys.Uid, Gid: sys.Gid}
}

func gitAs(ctx context.Context, owner *syscall.Credential, dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, gitTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", gitArgs(dir, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if owner != nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{Credential: owner}
		home := "/"
		if u, err := user.LookupId(strconv.FormatUint(uint64(owner.Uid), 10)); err == nil {
			home = u.HomeDir
		}
		cmd.Env = append(cmd.Env, "HOME="+home)
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %v: %w: %s", args, err, strings.TrimSpace(out.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

// ComposeDir finds the host directory this container was started from, which
// Docker Compose notes on every container it makes. Empty if it wasn't.
func ComposeDir(ctx context.Context) string {
	hostname, err := os.Hostname()
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "docker", "inspect", "--format", `{{index .Config.Labels "com.docker.compose.project.working_dir"}}`, hostname).Output()
	dir := strings.TrimSpace(string(out))
	if err != nil || !filepath.IsAbs(dir) {
		return ""
	}
	return dir
}

// IsCheckout reports whether dir is a git checkout this process can see.
func IsCheckout(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return dir != "" && err == nil
}

// builtCommit is the commit this program was built from, if Go noted it.
func builtCommit() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" {
				return s.Value
			}
		}
	}
	return ""
}

// runningCommit is what to compare with the remote. The checkout can be ahead
// of the running program, when it was pulled or pushed from without a rebuild.
func runningCommit(ctx context.Context, dir, built, remote string) string {
	if built != "" {
		if _, err := runGit(ctx, dir, "merge-base", "--is-ancestor", built, remote); err == nil {
			return built
		}
	}
	return "HEAD"
}

// CheckStatus fetches from origin and reports how far the running version
// is behind it. dir == "" means the checkout is unknown, reported as
// Enabled: false rather than an error.
func CheckStatus(ctx context.Context, dir string) Status {
	if dir == "" {
		return Status{Enabled: false}
	}
	status := Status{Enabled: true, CheckedAt: time.Now().Format(time.RFC3339)}

	if _, err := os.Stat(dir); err != nil {
		status.Error = fmt.Sprintf("install directory not accessible: %v", err)
		return status
	}

	branch, err := runGit(ctx, dir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		status.Error = err.Error()
		return status
	}
	status.Branch = branch

	if _, err := runGit(ctx, dir, "fetch", "--quiet", "--no-write-fetch-head", "origin", branch); err != nil {
		status.Error = err.Error()
		return status
	}

	base := runningCommit(ctx, dir, builtCommit(), "origin/"+branch)
	current, err := runGit(ctx, dir, "rev-parse", "--short", base)
	if err != nil {
		status.Error = err.Error()
		return status
	}
	status.CurrentCommit = current

	remote, err := runGit(ctx, dir, "rev-parse", "--short", "origin/"+branch)
	if err != nil {
		status.Error = err.Error()
		return status
	}
	status.RemoteCommit = remote

	countOut, err := runGit(ctx, dir, "rev-list", "--count", base+"..origin/"+branch)
	if err == nil {
		status.CommitsBehind, _ = strconv.Atoi(countOut)
	}

	if status.CommitsBehind > 0 {
		logOut, err := runGit(ctx, dir, "log", "--oneline", "--max-count=20", base+"..origin/"+branch)
		if err == nil && logOut != "" {
			status.Log = strings.Split(logOut, "\n")
		}
	}

	return status
}

// Apply pulls the latest commit, then hands off the rebuild+restart to a
// detached sibling container so it survives this container being replaced.
// It returns once the pull has succeeded and the rebuild has been handed
// off — not once the rebuild itself finishes, since by then this process
// may no longer exist to report back.
//
// nativeCmd, when non-empty, is a native install's rebuild command; it's
// launched as a transient systemd unit instead of a sibling container,
// for the same reason: it restarts serverdash.service, which would
// otherwise kill it as a child of this process.
//
// socket is where the container runtime's socket is on the host.
func Apply(ctx context.Context, dir, socket string, composeCmd, nativeCmd []string) error {
	if dir == "" {
		return fmt.Errorf("self-update isn't configured (ServerDash doesn't know where its git checkout is)")
	}

	branch, err := runGit(ctx, dir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return fmt.Errorf("determine current branch: %w", err)
	}
	if _, err := runGit(ctx, dir, "pull", "--ff-only", "origin", branch); err != nil {
		return fmt.Errorf("git pull: %w", err)
	}

	if len(nativeCmd) > 0 {
		return launchNative(nativeCmd)
	}

	image, err := ownImage(ctx)
	if err != nil {
		return fmt.Errorf("determine this container's image (needed to run the rebuild): %w", err)
	}

	shellCmd := strings.Join(composeCmd, " ") + " up -d --build"
	runCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(runCtx, "docker", "run", "-d", "--rm",
		// On SELinux-enforcing hosts, container policy blocks a container's
		// own nested `docker` CLI calls against a mounted socket — the same
		// restriction documented for workflows' compose_up block. Scoped to
		// only this one-off, purpose-built helper container (not
		// ServerDash's own long-running one), which exists for seconds and
		// only to run this exact privileged rebuild.
		"--security-opt", "label=disable",
		"-v", socket+":/var/run/docker.sock",
		"-v", dir+":"+dir,
		"-w", dir,
		"--entrypoint", "sh",
		image,
		"-c", shellCmd,
	)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("launch rebuild: %w: %s", err, strings.TrimSpace(out.String()))
	}
	return nil
}

// ownImage identifies the image this container is running from, so the
// detached rebuild container (which needs git + docker + compose, same as
// this one) doesn't need a separate image pulled just for that one-off job.
func ownImage(ctx context.Context) (string, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "docker", "inspect", "--format", "{{.Config.Image}}", hostname).Output()
	if err != nil {
		return "", err
	}
	image := strings.TrimSpace(string(out))
	if image == "" {
		return "", fmt.Errorf("empty image reference")
	}
	return image, nil
}

func launchNative(cmdline []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	args := append([]string{"--unit", "serverdash-update-" + strconv.FormatInt(time.Now().Unix(), 10), "--collect", "--"}, cmdline...)
	cmd := exec.CommandContext(ctx, "systemd-run", args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("launch rebuild: %w: %s", err, strings.TrimSpace(out.String()))
	}
	return nil
}
