package config

import "testing"

func TestGetEnvInt(t *testing.T) {
	for value, want := range map[string]int{"": 7, "14": 14, " 3 ": 3, "0": 7, "-1": 7, "abc": 7, "91": 7} {
		t.Setenv("SERVERDASH_TEST_INT", value)
		if got := getEnvInt("SERVERDASH_TEST_INT", 7, 1, 90); got != want {
			t.Errorf("getEnvInt(%q) = %d, want %d", value, got, want)
		}
	}
}
