package selfupdate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"os/user"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Progress is what became of the last update started from the dashboard. An
// update that works restarts ServerDash, which forgets this: so nothing here
// after a restart means it worked.
type Progress struct {
	Running bool     `json:"running"`
	Failed  bool     `json:"failed"`
	Log     []string `json:"log,omitempty"` // the end of what it said
}

var ErrRunning = errors.New("an update is already running")

var job struct {
	sync.Mutex
	Progress
}

func CurrentProgress() Progress {
	job.Lock()
	defer job.Unlock()
	return job.Progress
}

// begin claims the one update that may run at a time.
func begin() error {
	job.Lock()
	defer job.Unlock()
	if job.Running {
		return ErrRunning
	}
	job.Progress = Progress{Running: true}
	return nil
}

func finish(failed bool, output string) {
	job.Lock()
	defer job.Unlock()
	job.Progress = Progress{Failed: failed}
	if failed {
		job.Log = lastLines(output)
	}
}

var ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

func lastLines(s string) []string {
	const most = 40
	var out []string
	for line := range strings.Lines(ansi.ReplaceAllString(s, "")) {
		if line = strings.TrimRight(line, " \r\n"); line != "" {
			out = append(out, line)
		}
	}
	return out[max(0, len(out)-most):]
}

// nativeArgs runs the rebuild as its own systemd unit, which --wait follows
// without being part of: when the restart ends this process, it carries on.
//
// A unit starts with almost no environment. Without HOME, Go has nowhere to
// build, and without the setting for this one directory, git won't let root
// use a checkout that belongs to someone else.
func nativeArgs(unit, dir, home string, cmdline []string) []string {
	return append([]string{
		"--unit", unit, "--collect", "--wait", "--quiet",
		"--setenv=HOME=" + home,
		"--setenv=GIT_CONFIG_COUNT=1",
		"--setenv=GIT_CONFIG_KEY_0=safe.directory",
		"--setenv=GIT_CONFIG_VALUE_0=" + dir,
		"--",
	}, cmdline...)
}

func launchNative(dir string, cmdline []string) error {
	home := "/root"
	if u, err := user.Current(); err == nil && u.HomeDir != "" {
		home = u.HomeDir
	}
	started := time.Now()
	unit := "serverdash-update-" + strconv.FormatInt(started.Unix(), 10)
	cmd := exec.Command("systemd-run", nativeArgs(unit, dir, home, cmdline)...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("launch rebuild: %w", err)
	}
	go func() {
		err := cmd.Wait()
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() < 0 {
			return // stopped along with ServerDash, by the restart
		}
		if err != nil {
			finish(true, out.String()+unitLog(unit)+"\n"+err.Error())
			return
		}
		finish(false, "")
	}()
	return nil
}

func unitLog(unit string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "journalctl", "--unit", unit, "--output", "cat", "--no-pager", "--lines", "60").Output()
	if err != nil {
		return "Its log can't be read: " + err.Error()
	}
	return string(out)
}

// followContainer waits for the helper container, which removes itself.
func followContainer(id string) {
	var out bytes.Buffer
	logs := exec.Command("docker", "logs", "--follow", id)
	logs.Stdout, logs.Stderr = &out, &out
	logsErr := logs.Start()
	code, err := exec.Command("docker", "wait", id).Output()
	if logsErr == nil {
		_ = logs.Wait()
	}
	if err != nil {
		// Too quick to follow, or it's gone. The page then goes by the version.
		finish(false, "")
		return
	}
	status := strings.TrimSpace(string(code))
	finish(status != "0", out.String()+"\nexit status "+status)
}
