package twostep

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

// The SHA-1 examples in RFC 6238, appendix B, cut to six digits.
func TestCodesMatchTheStandard(t *testing.T) {
	secret := b32.EncodeToString([]byte("12345678901234567890"))
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 1111111111: "050471", 1234567890: "005924", 2000000000: "279037", 20000000000: "353130"} {
		if step, ok := CheckCode(secret, want, time.Unix(at, 0)); !ok || step != at/30 {
			t.Errorf("at %d: %d %v", at, step, ok)
		}
		for _, off := range []int64{-60, 60} {
			if _, ok := CheckCode(secret, want, time.Unix(at/30*30+off, 0)); ok {
				t.Errorf("%s still works %ds off", want, off)
			}
		}
	}
	for _, bad := range []string{"", "28708", "2870820", "abcdef"} {
		if _, ok := CheckCode(secret, bad, time.Unix(59, 0)); ok {
			t.Errorf("accepted %q", bad)
		}
	}
	if _, ok := CheckCode("", "000000", time.Now()); ok {
		t.Error("accepted a code without a secret")
	}
}

func TestAppURI(t *testing.T) {
	u, err := url.Parse(AppURI("Rack: One", "ana@x", "ABC"))
	if err != nil || u.Scheme != "otpauth" || u.Host != "totp" || u.Path != "/Rack  One:ana@x" || u.Query().Get("secret") != "ABC" || u.Query().Get("issuer") != "Rack  One" {
		t.Errorf("%v %v", u, err)
	}
	if strings.Contains(u.RawQuery, "+") {
		t.Error("some apps show a + as it is")
	}
}

func TestRecoveryCodes(t *testing.T) {
	codes := NewRecoveryCodes()
	seen := map[string]bool{}
	for _, c := range codes {
		seen[HashRecoveryCode(c)] = true
		if len(c) != 11 || HashRecoveryCode(" "+strings.ToUpper(strings.ReplaceAll(c, "-", " "))) != HashRecoveryCode(c) {
			t.Errorf("%q", c)
		}
	}
	if len(seen) != recoveryCodes {
		t.Errorf("%d different codes", len(seen))
	}
}
