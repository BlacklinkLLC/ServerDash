package selfupdate

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestStatusComparesWhatIsRunning(t *testing.T) {
	ctx := context.Background()
	origin, dir := t.TempDir(), filepath.Join(t.TempDir(), "checkout")
	git(t, origin, "init", "-q", "-b", "main")
	git(t, origin, "commit", "-q", "--allow-empty", "-m", "one")
	first := git(t, origin, "rev-parse", "HEAD")
	git(t, origin, "clone", "-q", origin, dir)

	if s := CheckStatus(ctx, dir); s.Error != "" || s.CommitsBehind != 0 {
		t.Errorf("fresh clone: %+v", s)
	}
	git(t, origin, "commit", "-q", "--allow-empty", "-m", "two")
	s := CheckStatus(ctx, dir)
	if s.Error != "" || s.CommitsBehind != 1 || len(s.Log) != 1 || !strings.HasSuffix(s.Log[0], "two") {
		t.Errorf("one behind: %+v", s)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git", "FETCH_HEAD")); err == nil {
		t.Error("checking left a FETCH_HEAD behind")
	}

	// Pulled, but not rebuilt: the running program is still the old one.
	git(t, dir, "merge", "-q", "--ff-only", "origin/main")
	if got := runningCommit(ctx, dir, first, "origin/main"); got != first {
		t.Errorf("running %q, want %q", got, first)
	}
	for _, unknown := range []string{"", "0123456789012345678901234567890123456789"} {
		if got := runningCommit(ctx, dir, unknown, "origin/main"); got != "HEAD" {
			t.Errorf("built from %q: %q", unknown, got)
		}
	}
	if s := CheckStatus(ctx, ""); s.Enabled {
		t.Errorf("no checkout: %+v", s)
	}
}
