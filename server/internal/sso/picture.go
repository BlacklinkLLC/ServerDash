package sso

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"syscall"
	"time"
)

// MaxPicture is the most a profile picture may weigh.
const MaxPicture = 1 << 20

// ImageType returns the content type of a picture that's safe to serve, or
// "" for anything else. SVG is left out because it can hold scripts.
func ImageType(data []byte) string {
	t := http.DetectContentType(data)
	if slices.Contains([]string{"image/png", "image/jpeg", "image/gif", "image/webp"}, t) {
		return t
	}
	return ""
}

var (
	errPictureURL     = errors.New("the picture's address isn't one ServerDash will open")
	errPrivateAddress = errors.New("the picture is on a private network")
	// Not covered by the methods of netip.Addr.
	specialNetworks = []netip.Prefix{
		netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"), netip.MustParsePrefix("192.0.0.0/24"),
		netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("64:ff9b::/96"),
		netip.MustParsePrefix("64:ff9b:1::/48"), netip.MustParsePrefix("2002::/16"),
	}
)

func publicAddress(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !slices.ContainsFunc(specialNetworks, func(p netip.Prefix) bool { return p.Contains(ip) })
}

func hostPort(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
	}
	return net.JoinHostPort(u.Hostname(), port)
}

// FetchPicture downloads someone's profile picture. With many providers
// people can set the address themselves, so it must not become a way to
// reach the server's own network: only the provider itself may be private.
func FetchPicture(ctx context.Context, issuer, picture string) (contentType string, data []byte, err error) {
	home, err := url.Parse(issuer)
	if err != nil {
		return "", nil, err
	}
	allowed := func(u *url.URL) bool {
		return u.User == nil && u.Host != "" && (u.Scheme == "https" || u.Scheme == home.Scheme && u.Host == home.Host)
	}
	u, err := url.Parse(picture)
	if err != nil || !allowed(u) {
		return "", nil, errPictureURL
	}
	open := &net.Dialer{Timeout: 5 * time.Second}
	// Checked on the address actually connected to, after looking it up.
	guarded := &net.Dialer{Timeout: 5 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		if ap, err := netip.ParseAddrPort(address); err != nil || !publicAddress(ap.Addr()) {
			return errPrivateAddress
		}
		return nil
	}}
	transport := &http.Transport{
		DisableKeepAlives:   true,
		TLSHandshakeTimeout: 5 * time.Second,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			if address == hostPort(home) {
				return open.DialContext(ctx, network, address)
			}
			return guarded.DialContext(ctx, network, address)
		},
	}
	client := &http.Client{Timeout: 10 * time.Second, Transport: transport, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 3 || !allowed(r.URL) {
			return errPictureURL
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		// The address can hold a token, so it stays out of the log.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return "", nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", nil, fmt.Errorf("the picture's server answered %d", resp.StatusCode)
	}
	data, err = io.ReadAll(io.LimitReader(resp.Body, MaxPicture+1))
	if err != nil {
		return "", nil, err
	}
	if len(data) > MaxPicture {
		return "", nil, errors.New("the picture is larger than 1 MB")
	}
	if contentType = ImageType(data); contentType == "" {
		return "", nil, errors.New("the picture isn't a PNG, JPEG, GIF or WebP image")
	}
	return contentType, data, nil
}
