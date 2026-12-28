package selfupdate

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// What the rebuild runs has to work with only what nativeArgs passes on. A
// stand-in for systemd-run starts it like systemd does: with nothing else.
func TestRebuildHasWhatItNeeds(t *testing.T) {
	bin, dir := t.TempDir(), t.TempDir()
	fake := `#!/bin/bash
set -- "$@"; vars=()
while [ "$1" != -- ]; do case "$1" in --setenv=*) vars+=("${1#--setenv=}");; esac; shift; done; shift
exec env -i "PATH=$PATH" "${vars[@]}" "$@"
`
	journal := "#!/bin/bash\necho 'the reason'\n"
	for name, script := range map[string]string{"systemd-run": fake, "journalctl": journal} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	git(t, dir, "init", "-q")
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "one")

	run := func(script string) Progress {
		t.Helper()
		if err := begin(); err != nil {
			t.Fatal(err)
		}
		if err := begin(); !errors.Is(err, ErrRunning) {
			t.Errorf("a second update at once: %v", err)
		}
		if err := launchNative(dir, []string{"bash", "-c", script, "-", dir}); err != nil {
			t.Fatal(err)
		}
		for range 500 {
			if p := CurrentProgress(); !p.Running {
				return p
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("still running")
		return Progress{}
	}
	// GIT_TEST_ASSUME_DIFFERENT_OWNER makes git act as if the checkout
	// belongs to someone else. This machine's own settings are left out,
	// because they may trust every directory, as they do on GitHub.
	strict := []string{"GIT_TEST_ASSUME_DIFFERENT_OWNER=1", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
	if out, err := exec.Command("env", append(strict, "git", "-C", dir, "log")...).CombinedOutput(); err == nil || !strings.Contains(string(out), "dubious ownership") {
		t.Fatalf("this wouldn't notice the problem: %v %s", err, out)
	}
	if p := run("export " + strings.Join(strict, " ") + `; git -C "$1" log && go env GOCACHE GOMODCACHE && test -d "$HOME"`); p.Failed {
		t.Errorf("failed: %q", p.Log)
	}
	if p := run("exit 3"); !p.Failed || !slices.Contains(p.Log, "the reason") {
		t.Errorf("a failure isn't reported: %+v", p)
	}
}

func TestLastLines(t *testing.T) {
	got := lastLines("\x1b[31m✖ Fetching\x1b[0m\r\n\n" + strings.Repeat("x\n", 60))
	if len(got) != 40 || got[0] != "x" {
		t.Errorf("%q", got)
	}
	if got := lastLines("\x1b[31m✖ Fetching\x1b[0m\n\n"); !slices.Equal(got, []string{"✖ Fetching"}) {
		t.Errorf("%q", got)
	}
}
