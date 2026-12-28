// Package twostep checks the second step of signing in: codes from an
// authenticator app, passkeys, and recovery codes.
package twostep

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
	"time"
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

const period = 30 // seconds a code lasts

// NewSecret makes the key an authenticator app and ServerDash share.
func NewSecret() string {
	b := make([]byte, 20)
	_, _ = rand.Read(b) // never fails; see crypto/rand
	return b32.EncodeToString(b)
}

// AppURI is what the QR code says. issuer and account are what the app shows.
func AppURI(issuer, account, secret string) string {
	// Apps split the label at the colon.
	issuer = strings.ReplaceAll(issuer, ":", " ")
	q := url.Values{"secret": {secret}, "issuer": {issuer}}
	// Some apps show a + instead of a space.
	return "otpauth://totp/" + url.PathEscape(issuer+":"+account) + "?" + strings.ReplaceAll(q.Encode(), "+", "%20")
}

// code is the six digits for one 30-second step (RFC 6238).
func code(key []byte, step int64) string {
	m := hmac.New(sha1.New, key)
	_ = binary.Write(m, binary.BigEndian, step)
	sum := m.Sum(nil)
	at := sum[len(sum)-1] & 15
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(sum[at:])&0x7fffffff)%1_000_000)
}

// CheckCode reports which step a code belongs to. One step early or late is
// fine, for clocks that are a little off. The caller has to refuse a step
// that was used before.
func CheckCode(secret, typed string, now time.Time) (step int64, ok bool) {
	key, err := b32.DecodeString(secret)
	if err != nil || len(key) == 0 {
		return 0, false
	}
	at := now.Unix() / period
	for _, s := range []int64{at, at - 1, at + 1} {
		if subtle.ConstantTimeCompare([]byte(code(key, s)), []byte(typed)) == 1 {
			return s, true
		}
	}
	return 0, false
}

// Tidy removes the spaces and dashes people type or paste along with a code.
func Tidy(typed string) string {
	return strings.ToLower(strings.NewReplacer(" ", "", "-", "", "\u00a0", "").Replace(strings.TrimSpace(typed)))
}

const recoveryCodes = 8

// NewRecoveryCodes makes single-use codes for when everything else is lost.
// Each has 50 random bits, so a fast hash is enough to store them.
func NewRecoveryCodes() []string {
	out := make([]string, recoveryCodes)
	for i := range out {
		b := make([]byte, 7)
		_, _ = rand.Read(b)
		c := strings.ToLower(b32.EncodeToString(b))[:10]
		out[i] = c[:5] + "-" + c[5:]
	}
	return out
}

func HashRecoveryCode(c string) string {
	sum := sha256.Sum256([]byte(Tidy(c)))
	return hex.EncodeToString(sum[:])
}
