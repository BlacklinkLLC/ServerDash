package twostep

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/url"
)

// Passkeys, as far as a second step needs them (WebAuthn level 2, sections
// 7.1 and 7.2). No attestation: ServerDash doesn't care who made the key.

// Passkey is what's kept about one.
type Passkey struct {
	ID        string // base64url, as the browser gives it
	PublicKey []byte // DER
	// Host is the name in the address bar when it was made. Browsers only
	// offer it there.
	Host  string
	Count uint32 // goes up with each use, for keys that count
}

// Bytes is base64url in JSON, which is what the browser side sends.
type Bytes []byte

func (b *Bytes) UnmarshalJSON(raw []byte) error {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return err
	}
	v, err := base64.RawURLEncoding.DecodeString(s)
	*b = v
	return err
}

func (b Bytes) MarshalJSON() ([]byte, error) {
	return json.Marshal(base64.RawURLEncoding.EncodeToString(b))
}

// NewPasskey is the browser's answer to creating one.
type NewPasskey struct {
	ID         Bytes `json:"id"`
	ClientData Bytes `json:"clientData"`
	AuthData   Bytes `json:"authData"`
	PublicKey  Bytes `json:"publicKey"`
}

// Assertion is the browser's answer to using one.
type Assertion struct {
	ID         Bytes `json:"id"`
	ClientData Bytes `json:"clientData"`
	AuthData   Bytes `json:"authData"`
	Signature  Bytes `json:"signature"`
}

var errPasskey = errors.New("that passkey didn't work")

func NewChallenge() Bytes {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return b
}

const (
	flagPresent  = 1 << 0 // someone touched it
	flagAttested = 1 << 6 // the key's ID is included
	authDataMin  = 37     // host hash, flags, count
)

// checkClient reads what the browser itself vouches for: that this answers
// our challenge, and at which address.
func checkClient(raw, challenge []byte, kind string) (host string, err error) {
	var c struct {
		Type        string `json:"type"`
		Challenge   Bytes  `json:"challenge"`
		Origin      string `json:"origin"`
		CrossOrigin bool   `json:"crossOrigin"`
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return "", errPasskey
	}
	if c.Type != kind || c.CrossOrigin || len(challenge) == 0 || subtle.ConstantTimeCompare(c.Challenge, challenge) != 1 {
		return "", errPasskey
	}
	u, err := url.Parse(c.Origin)
	if err != nil || u.Hostname() == "" || u.Scheme != "https" && (u.Scheme != "http" || u.Hostname() != "localhost") {
		return "", errPasskey
	}
	return u.Hostname(), nil
}

// checkAuth reads what the key itself vouches for.
func checkAuth(data []byte, host string) (flags byte, count uint32, err error) {
	want := sha256.Sum256([]byte(host))
	if len(data) < authDataMin || !bytes.Equal(data[:32], want[:]) || data[32]&flagPresent == 0 {
		return 0, 0, errPasskey
	}
	return data[32], binary.BigEndian.Uint32(data[33:37]), nil
}

// Register checks a new passkey.
func Register(challenge []byte, n NewPasskey) (Passkey, error) {
	host, err := checkClient(n.ClientData, challenge, "webauthn.create")
	if err != nil {
		return Passkey{}, err
	}
	flags, count, err := checkAuth(n.AuthData, host)
	if err != nil {
		return Passkey{}, err
	}
	// After the count: 16 bytes for the model, 2 for the length, the ID.
	rest := n.AuthData[authDataMin:]
	if flags&flagAttested == 0 || len(rest) < 18 || len(n.ID) == 0 || len(n.ID) > 1023 {
		return Passkey{}, errPasskey
	}
	size := int(binary.BigEndian.Uint16(rest[16:18]))
	if len(rest) < 18+size || !bytes.Equal(rest[18:18+size], n.ID) {
		return Passkey{}, errPasskey
	}
	if _, err := publicKey(n.PublicKey); err != nil {
		return Passkey{}, err
	}
	return Passkey{ID: base64.RawURLEncoding.EncodeToString(n.ID), PublicKey: n.PublicKey, Host: host, Count: count}, nil
}

// publicKey accepts the two kinds the page asks for: ES256 and RS256.
func publicKey(der []byte) (crypto.PublicKey, error) {
	k, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, errors.New("this browser or passkey isn't supported")
	}
	switch k := k.(type) {
	case *ecdsa.PublicKey:
		if k.Curve == elliptic.P256() {
			return k, nil
		}
	case *rsa.PublicKey:
		if k.N.BitLen() >= 2048 && k.N.BitLen() <= 4096 {
			return k, nil
		}
	}
	return nil, errors.New("this kind of passkey isn't supported")
}

// Verify checks a passkey being used, and returns its new count.
func (p Passkey) Verify(challenge []byte, a Assertion) (count uint32, err error) {
	host, err := checkClient(a.ClientData, challenge, "webauthn.get")
	if err != nil {
		return 0, err
	}
	// Another website can't use this one: the browser writes the address.
	if host != p.Host || base64.RawURLEncoding.EncodeToString(a.ID) != p.ID {
		return 0, errPasskey
	}
	_, count, err = checkAuth(a.AuthData, host)
	if err != nil {
		return 0, err
	}
	key, err := publicKey(p.PublicKey)
	if err != nil {
		return 0, err
	}
	client := sha256.Sum256(a.ClientData)
	sum := sha256.Sum256(append(bytes.Clone(a.AuthData), client[:]...))
	switch k := key.(type) {
	case *ecdsa.PublicKey:
		if !ecdsa.VerifyASN1(k, sum[:], a.Signature) {
			return 0, errPasskey
		}
	case *rsa.PublicKey:
		if rsa.VerifyPKCS1v15(k, crypto.SHA256, sum[:], a.Signature) != nil {
			return 0, errPasskey
		}
	}
	// A key that counts has to go up; standing still means a copy. Synced
	// passkeys don't count and always say 0.
	if (count != 0 || p.Count != 0) && count <= p.Count {
		return 0, errors.New("that passkey may have been copied, so it was refused; use another way to sign in and replace it")
	}
	return count, nil
}
