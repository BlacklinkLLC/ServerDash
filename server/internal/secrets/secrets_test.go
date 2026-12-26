package secrets

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSealSurvivesReopenAndHidesValue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.key")
	a, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := a.Seal("smtp", "hunter2")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(sealed, "hunter2") {
		t.Fatal("sealed value contains the secret")
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Fatalf("key file mode %v, want 0600", info.Mode().Perm())
	}
	b, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := b.Open("smtp", sealed); err != nil || got != "hunter2" {
		t.Fatalf("Open = %q, %v", got, err)
	}
	if _, err := b.Open("resend", sealed); err == nil {
		t.Fatal("a value sealed for one name opened under another")
	}
	other, _ := Open(filepath.Join(t.TempDir(), "secret.key"))
	if _, err := other.Open("smtp", sealed); err == nil {
		t.Fatal("opened with the wrong key")
	}
}

func TestDamagedKeyIsNotReplaced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.key")
	if err := os.WriteFile(path, []byte("short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil {
		t.Fatal("expected an error")
	}
	if got, _ := os.ReadFile(path); string(got) != "short" {
		t.Fatal("damaged key was overwritten")
	}
}
