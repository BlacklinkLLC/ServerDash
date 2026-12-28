package twostep

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"testing"
)

// key acts like a browser with a passkey, and can be told to misbehave.
type key struct {
	signer    crypto.Signer
	id        []byte
	origin    string
	host      string // what the key itself signs for
	flags     byte
	count     uint32
	kind      string
	challenge []byte
	cross     bool
}

func (k key) clientData() []byte {
	return fmt.Appendf(nil, `{"type":%q,"challenge":%q,"origin":%q,"crossOrigin":%v}`, k.kind, base64.RawURLEncoding.EncodeToString(k.challenge), k.origin, k.cross)
}

func (k key) authData() []byte {
	h := sha256.Sum256([]byte(k.host))
	return binary.BigEndian.AppendUint32(append(h[:], k.flags), k.count)
}

func (k key) create() NewPasskey {
	pub, _ := x509.MarshalPKIXPublicKey(k.signer.Public())
	k.kind, k.flags = "webauthn.create", k.flags|flagAttested
	auth := append(k.authData(), make([]byte, 16)...)
	auth = append(binary.BigEndian.AppendUint16(auth, uint16(len(k.id))), k.id...)
	return NewPasskey{ID: k.id, ClientData: k.clientData(), AuthData: append(auth, 0xa0), PublicKey: pub}
}

func (k key) use(t *testing.T) Assertion {
	t.Helper()
	client := sha256.Sum256(k.clientData())
	sum := sha256.Sum256(append(k.authData(), client[:]...))
	sig, err := k.signer.Sign(rand.Reader, sum[:], crypto.SHA256)
	if err != nil {
		t.Fatal(err)
	}
	return Assertion{ID: k.id, ClientData: k.clientData(), AuthData: k.authData(), Signature: sig}
}

func newKey(t *testing.T, signer crypto.Signer) key {
	t.Helper()
	return key{signer: signer, id: []byte("an id"), origin: "https://dash.example.com:8443", host: "dash.example.com", flags: flagPresent, kind: "webauthn.get", challenge: NewChallenge()}
}

func ec(t *testing.T, c elliptic.Curve) crypto.Signer {
	t.Helper()
	k, err := ecdsa.GenerateKey(c, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestPasskeys(t *testing.T) {
	r, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	for name, signer := range map[string]crypto.Signer{"ES256": ec(t, elliptic.P256()), "RS256": r} {
		k := newKey(t, signer)
		p, err := Register(k.challenge, k.create())
		if err != nil || p.Host != "dash.example.com" || p.ID != "YW4gaWQ" {
			t.Fatalf("%s: %+v, %v", name, p, err)
		}
		if n, err := p.Verify(k.challenge, k.use(t)); err != nil || n != 0 {
			t.Errorf("%s: %v", name, err)
		}

		for what, change := range map[string]func(*key){
			"another website":            func(k *key) { k.origin, k.host = "https://evil.example", "evil.example" },
			"another website's address":  func(k *key) { k.origin = "https://evil.example" },
			"a subdomain":                func(k *key) { k.origin = "https://x.dash.example.com" },
			"signed for another website": func(k *key) { k.host = "evil.example" },
			"no encryption":              func(k *key) { k.origin = "http://dash.example.com" },
			"an old challenge":           func(k *key) { k.challenge = NewChallenge() },
			"nobody there":               func(k *key) { k.flags = 0 },
			"an answer to creating one":  func(k *key) { k.kind = "webauthn.create" },
			"inside another site's page": func(k *key) { k.cross = true },
			"another key":                func(k *key) { k.signer = ec(t, elliptic.P256()) },
			"another ID":                 func(k *key) { k.id = []byte("other") },
		} {
			bad := k
			change(&bad)
			if _, err := p.Verify(k.challenge, bad.use(t)); err == nil {
				t.Errorf("%s: accepted %s", name, what)
			}
		}
		a := k.use(t)
		a.AuthData = bytes.Clone(a.AuthData)
		a.AuthData[36]++
		if _, err := p.Verify(k.challenge, a); err == nil {
			t.Errorf("%s: accepted changed data", name)
		}
		if _, err := p.Verify(nil, k.use(t)); err == nil {
			t.Errorf("%s: accepted without a challenge", name)
		}
	}
}

func TestPasskeyCounts(t *testing.T) {
	k := newKey(t, ec(t, elliptic.P256()))
	k.count = 5
	p, err := Register(k.challenge, k.create())
	if err != nil {
		t.Fatal(err)
	}
	for count, want := range map[uint32]bool{0: false, 4: false, 5: false, 6: true, 90: true} {
		k.count = count
		if _, err := p.Verify(k.challenge, k.use(t)); (err == nil) != want {
			t.Errorf("count %d after 5: %v", count, err)
		}
	}
}

func TestBadNewPasskeys(t *testing.T) {
	good := newKey(t, ec(t, elliptic.P256()))
	for what, change := range map[string]func(*NewPasskey){
		"nothing":            func(n *NewPasskey) { *n = NewPasskey{} },
		"a short answer":     func(n *NewPasskey) { n.AuthData = n.AuthData[:40] },
		"a wrong length":     func(n *NewPasskey) { n.AuthData = bytes.Clone(n.AuthData); n.AuthData[53] = 0xff },
		"a different ID":     func(n *NewPasskey) { n.ID = []byte("no id") },
		"no key":             func(n *NewPasskey) { n.PublicKey = nil },
		"another kind":       func(n *NewPasskey) { n.PublicKey, _ = x509.MarshalPKIXPublicKey(ec(t, elliptic.P384()).Public()) },
		"unreadable details": func(n *NewPasskey) { n.ClientData = []byte("{") },
	} {
		n := good.create()
		change(&n)
		if _, err := Register(good.challenge, n); err == nil {
			t.Errorf("accepted %s", what)
		}
	}
}
