package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetEnvInt(t *testing.T) {
	for value, want := range map[string]int{"": 7, "14": 14, " 3 ": 3, "0": 7, "-1": 7, "abc": 7, "91": 7} {
		t.Setenv("SERVERDASH_TEST_INT", value)
		if got := getEnvInt("SERVERDASH_TEST_INT", 7, 1, 90); got != want {
			t.Errorf("getEnvInt(%q) = %d, want %d", value, got, want)
		}
	}
}

func TestSecretsLeaveTheEnvironment(t *testing.T) {
	t.Setenv("SERVERDASH_SETUP_CODE", " abc ")
	if got := Load().SetupCode; got != "abc" {
		t.Fatalf("setup code = %q", got)
	}
	if v, ok := os.LookupEnv("SERVERDASH_SETUP_CODE"); ok {
		t.Fatalf("child processes would still see %q", v)
	}
}

func TestNativeInstallFindsItsCheckout(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "bin", "serverdash")
	for _, f := range []string{"bin/serverdash", "server/go.mod", "scripts/build-native.sh"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, f)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, f), nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if got := nativeCheckout(exe); got != "" {
		t.Errorf("without .git: %q", got)
	}
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := nativeCheckout(exe); got != dir {
		t.Errorf("got %q, want %q", got, dir)
	}
	link := filepath.Join(t.TempDir(), "serverdash")
	if err := os.Symlink(exe, link); err != nil {
		t.Fatal(err)
	}
	if got := nativeCheckout(link); got != dir {
		t.Errorf("through a link: %q", got)
	}
	if got := nativeCheckout(filepath.Join(dir, "serverdash")); got != "" {
		t.Errorf("not in bin: %q", got)
	}
}

// Like systemd with an old .env, which has the line without a value.
func TestEmptyInstallDirCountsAsUnset(t *testing.T) {
	t.Setenv("SERVERDASH_INSTALL_DIR", "")
	if got := getEnv("SERVERDASH_INSTALL_DIR", "/found"); got != "/found" {
		t.Errorf("got %q", got)
	}
}
