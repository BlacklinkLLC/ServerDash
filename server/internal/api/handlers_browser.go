package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"serverdash/internal/auth"
)

const browserMaxBytes = 12 << 20

var (
	browserAttrPattern   = regexp.MustCompile(`(?i)\b(href|src|action|poster|data)\s*=\s*("([^"]*)"|'([^']*)'|([^\s>]+))`)
	browserSrcsetPattern = regexp.MustCompile(`(?i)\bsrcset\s*=\s*("([^"]*)"|'([^']*)'|([^\s>]+))`)
	browserCSSURLPattern = regexp.MustCompile(`(?i)url\(\s*(?:"([^"]+)"|'([^']+)'|([^'")]+))\s*\)`)
	browserImportPattern = regexp.MustCompile(`(?i)@import\s+(?:"([^"]+)"|'([^']+)')`)
	browserHeadPattern   = regexp.MustCompile(`(?i)<head[^>]*>`)
)

var browserHopByHop = map[string]bool{
	"connection": true, "proxy-connection": true, "keep-alive": true,
	"proxy-authenticate": true, "proxy-authorization": true,
	"te": true, "trailer": true, "transfer-encoding": true, "upgrade": true,
}

var browserTransport = &http.Transport{
	Proxy:                 nil,
	DialContext:           browserDialContext,
	TLSHandshakeTimeout:   10 * time.Second,
	ResponseHeaderTimeout: 20 * time.Second,
	ExpectContinueTimeout: time.Second,
	MaxIdleConns:          20,
	IdleConnTimeout:       30 * time.Second,
}

var browserJars = struct {
	sync.Mutex
	jars map[string]http.CookieJar
}{jars: make(map[string]http.CookieJar)}

func browserUserKey(r *http.Request) (string, bool) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok || user.ID == 0 {
		return "", false
	}
	return strconv.FormatInt(user.ID, 10), true
}

func browserJarFor(key string) http.CookieJar {
	browserJars.Lock()
	defer browserJars.Unlock()
	jar, ok := browserJars.jars[key]
	if !ok {
		jar, _ = cookiejar.New(nil)
		browserJars.jars[key] = jar
	}
	return jar
}

func browserBlockedIP(ip net.IP) bool {
	return ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast()
}

func browserDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	if ip := net.ParseIP(host); ip != nil {
		if browserBlockedIP(ip) {
			return nil, fmt.Errorf("address %s is blocked", host)
		}
		return dialer.DialContext(ctx, network, addr)
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	for _, candidate := range ips {
		if browserBlockedIP(candidate.IP) {
			continue
		}
		return dialer.DialContext(ctx, network, net.JoinHostPort(candidate.IP.String(), port))
	}
	return nil, fmt.Errorf("host %q resolves only to blocked addresses", host)
}

func browserParseURL(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("url is required")
	}
	if strings.HasPrefix(raw, "//") {
		raw = "https:" + raw
	} else if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, errors.New("only http and https urls are supported")
	}
	if u.Host == "" {
		return nil, errors.New("url must include a host")
	}
	if u.User != nil {
		return nil, errors.New("urls with embedded credentials are not allowed")
	}
	if port := u.Port(); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return nil, errors.New("url has an invalid port")
		}
	}
	return u, nil
}

func browserProxyURL(u *url.URL) string {
	encoded := base64.RawURLEncoding.EncodeToString([]byte(u.String()))
	return "/api/browser/proxy/" + encoded
}

func browserDirectoryURL(u *url.URL) *url.URL {
	dir := *u
	dir.User = nil
	dir.Path = path.Dir(u.Path)
	if !strings.HasSuffix(dir.Path, "/") {
		dir.Path += "/"
	}
	dir.RawPath = ""
	dir.RawQuery = ""
	dir.Fragment = ""
	return &dir
}

func browserRewriteURLValue(raw string, base *url.URL) string {
	value := strings.TrimSpace(raw)
	if value == "" || strings.HasPrefix(value, "#") || strings.HasPrefix(value, "data:") ||
		strings.HasPrefix(value, "javascript:") || strings.HasPrefix(value, "mailto:") ||
		strings.HasPrefix(value, "tel:") || strings.HasPrefix(value, "/api/browser/proxy/") {
		return raw
	}
	u, err := base.Parse(value)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return raw
	}
	return browserProxyURL(u)
}

func browserRewriteMatchesWith(input string, re *regexp.Regexp, groups []int, transform func(string, *url.URL) string, base *url.URL) string {
	var out strings.Builder
	last := 0
	for _, loc := range re.FindAllStringSubmatchIndex(input, -1) {
		out.WriteString(input[last:loc[0]])
		match := input[loc[0]:loc[1]]
		start, end := -1, -1
		for _, group := range groups {
			if loc[2*group] >= 0 {
				start, end = loc[2*group], loc[2*group+1]
				break
			}
		}
		if start < 0 {
			out.WriteString(match)
		} else {
			out.WriteString(match[:start-loc[0]])
			out.WriteString(transform(input[start:end], base))
			out.WriteString(match[end-loc[0]:])
		}
		last = loc[1]
	}
	out.WriteString(input[last:])
	return out.String()
}

func browserRewriteMatches(input string, re *regexp.Regexp, groups []int, base *url.URL) string {
	return browserRewriteMatchesWith(input, re, groups, browserRewriteURLValue, base)
}

func browserRewriteSrcset(value string, base *url.URL) string {
	parts := strings.Split(value, ",")
	for i, part := range parts {
		fields := strings.Fields(part)
		if len(fields) == 0 {
			continue
		}
		fields[0] = browserRewriteURLValue(fields[0], base)
		parts[i] = strings.Join(fields, " ")
	}
	return strings.Join(parts, ",")
}

func browserShim(base *url.URL) string {
	return fmt.Sprintf(`<script>(function(){
const base = %s;
function encode(value) {
  const bytes = new TextEncoder().encode(value);
  let binary = '';
  for (const byte of bytes) binary += String.fromCharCode(byte);
  return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}
function toURL(raw) {
  try { return new URL(String(raw), base); } catch (e) { return null; }
}
function proxyURL(raw) {
  const u = toURL(raw);
  if (!u || (u.protocol !== 'http:' && u.protocol !== 'https:')) return raw;
  return '/api/browser/proxy/' + encode(u.href);
}
function wsURL(raw) {
  const u = toURL(raw);
  if (!u) return raw;
  if (u.protocol === 'https:') u.protocol = 'wss:';
  else if (u.protocol === 'http:') u.protocol = 'ws:';
  const scheme = location.protocol === 'https:' ? 'wss:' : 'ws:';
  return scheme + '//' + location.host + '/api/browser/ws/' + encode(u.href);
}
window.__serverdashProxy = { base: base, proxyURL: proxyURL, wsURL: wsURL };
const nativeFetch = window.fetch && window.fetch.bind(window);
if (nativeFetch) {
  window.fetch = function(input, init) {
    if (typeof input === 'string') return nativeFetch(proxyURL(input), init);
    if (input && typeof input.url === 'string') {
      const method = input.method || 'GET';
      const request = new Request(proxyURL(input.url), {
        method: method,
        headers: input.headers,
        body: method === 'GET' || method === 'HEAD' ? undefined : input.body,
        credentials: input.credentials,
        cache: input.cache,
        redirect: input.redirect,
        referrerPolicy: input.referrerPolicy,
        duplex: 'half'
      });
      return nativeFetch(request, init);
    }
    return nativeFetch(input, init);
  };
}
const nativeOpen = XMLHttpRequest.prototype.open;
XMLHttpRequest.prototype.open = function(method, url) {
  arguments[1] = proxyURL(url);
  return nativeOpen.apply(this, arguments);
};
const NativeWebSocket = window.WebSocket;
function ProxyWebSocket(url, protocols) { return new NativeWebSocket(wsURL(url), protocols); }
ProxyWebSocket.prototype = NativeWebSocket.prototype;
Object.assign(ProxyWebSocket, NativeWebSocket);
window.WebSocket = ProxyWebSocket;
const NativeEventSource = window.EventSource;
function ProxyEventSource(url, init) { return new NativeEventSource(proxyURL(url), init); }
ProxyEventSource.prototype = NativeEventSource.prototype;
Object.assign(ProxyEventSource, NativeEventSource);
window.EventSource = ProxyEventSource;
const nativeBeacon = navigator.sendBeacon && navigator.sendBeacon.bind(navigator);
if (nativeBeacon) navigator.sendBeacon = function(url, data) { return nativeBeacon(proxyURL(url), data); };
const nativeWindowOpen = window.open && window.open.bind(window);
if (nativeWindowOpen) window.open = function(url, target, features) {
  return nativeWindowOpen(url ? proxyURL(url) : url, target, features);
};
})();</script>`, strconv.Quote(base.String()))
}

func browserWebSocketURL(u *url.URL) string {
	return "/api/browser/ws/" + base64.RawURLEncoding.EncodeToString([]byte(u.String()))
}

func browserParseWebSocketURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, fmt.Errorf("invalid websocket url: %w", err)
	}
	if u.Scheme != "ws" && u.Scheme != "wss" {
		return nil, errors.New("only ws and wss urls are supported")
	}
	if u.Host == "" || u.User != nil {
		return nil, errors.New("websocket url must include a host and no credentials")
	}
	return u, nil
}

func browserHTTPURL(u *url.URL) *url.URL {
	out := *u
	if out.Scheme == "ws" {
		out.Scheme = "http"
	} else if out.Scheme == "wss" {
		out.Scheme = "https"
	}
	return &out
}

func browserRewriteBody(body []byte, contentType string, target *url.URL) []byte {
	lower := strings.ToLower(contentType)
	if !strings.Contains(lower, "html") && !strings.Contains(lower, "css") && !strings.Contains(lower, "javascript") {
		return body
	}

	text := string(body)
	if strings.Contains(lower, "html") || strings.Contains(lower, "css") {
		text = browserRewriteMatches(text, browserCSSURLPattern, []int{1, 2, 3}, target)
		text = browserRewriteMatches(text, browserImportPattern, []int{1, 2}, target)
	}
	if strings.Contains(lower, "html") {
		text = browserRewriteMatches(text, browserAttrPattern, []int{3, 4, 5}, target)
		text = browserRewriteMatchesWith(text, browserSrcsetPattern, []int{2, 3, 4}, browserRewriteSrcset, target)
		injected := `<base href="` + html.EscapeString(browserProxyURL(browserDirectoryURL(target))+"/") + `">` + browserShim(target)
		if browserHeadPattern.MatchString(text) {
			text = browserHeadPattern.ReplaceAllString(text, "${0}"+injected)
		} else {
			text = injected + text
		}
	}
	return []byte(text)
}

func browserShouldRewrite(contentType string) bool {
	lower := strings.ToLower(contentType)
	return strings.Contains(lower, "html") || strings.Contains(lower, "css") || strings.Contains(lower, "javascript")
}

func (s *Server) handleBrowserProxy(w http.ResponseWriter, r *http.Request) {
	key, ok := browserUserKey(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, errors.New("authentication required"))
		return
	}

	rawTarget := r.PathValue("target")
	parts := strings.SplitN(rawTarget, "/", 2)
	decoded, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid browser url"))
		return
	}
	target, err := browserParseURL(string(decoded))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if len(parts) == 2 && parts[1] != "" {
		target.Path = strings.TrimSuffix(target.Path, "/") + "/" + parts[1]
		target.RawPath = ""
	}
	for queryKey, values := range r.URL.Query() {
		if _, exists := target.Query()[queryKey]; exists {
			continue
		}
		for _, value := range values {
			q := target.Query()
			q.Add(queryKey, value)
			target.RawQuery = q.Encode()
		}
	}

	var requestBody []byte
	if r.Body != nil {
		requestBody, err = io.ReadAll(io.LimitReader(r.Body, browserMaxBytes+1))
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if len(requestBody) > browserMaxBytes {
			writeError(w, http.StatusRequestEntityTooLarge, errors.New("request body is too large"))
			return
		}
	}

	req, err := http.NewRequestWithContext(r.Context(), r.Method, target.String(), bytes.NewReader(requestBody))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if contentType := r.Header.Get("Content-Type"); contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for _, name := range []string{"Range", "If-Range", "If-None-Match", "If-Modified-Since"} {
		if value := r.Header.Get(name); value != "" {
			req.Header.Set(name, value)
		}
	}
	userAgent := r.Header.Get("User-Agent")
	if userAgent == "" {
		userAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36 ServerDash/1.0"
	}
	req.Header.Set("User-Agent", userAgent)
	if accept := r.Header.Get("Accept"); accept != "" {
		req.Header.Set("Accept", accept)
	}
	if language := r.Header.Get("Accept-Language"); language != "" {
		req.Header.Set("Accept-Language", language)
	}
	req.Header.Set("Referer", target.String())
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		req.Header.Set("Origin", target.Scheme+"://"+target.Host)
	}

	client := &http.Client{
		Transport: browserTransport,
		Jar:       browserJarFor(key),
		CheckRedirect: func(next *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("too many redirects")
			}
			_, err := browserParseURL(next.URL.String())
			return err
		},
	}

	resp, err := client.Do(req)
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	defer resp.Body.Close()

	contentType := resp.Header.Get("Content-Type")
	rewrite := browserShouldRewrite(contentType) && r.Header.Get("Range") == "" && resp.StatusCode != http.StatusPartialContent
	for name, values := range resp.Header {
		lower := strings.ToLower(name)
		if browserHopByHop[lower] || lower == "set-cookie" || lower == "content-encoding" ||
			lower == "content-security-policy" || lower == "x-frame-options" || rewrite && lower == "content-length" {
			continue
		}
		for _, value := range values {
			w.Header().Add(name, value)
		}
	}
	if rewrite {
		body, err := io.ReadAll(io.LimitReader(resp.Body, browserMaxBytes+1))
		if err != nil {
			writeError(w, http.StatusBadGateway, err)
			return
		}
		if len(body) > browserMaxBytes {
			writeError(w, http.StatusRequestEntityTooLarge, errors.New("upstream response is too large"))
			return
		}
		body = browserRewriteBody(body, contentType, resp.Request.URL)
		if contentType == "" {
			contentType = http.DetectContentType(body)
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(body)
		return
	}

	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(resp.StatusCode)
	if r.Method != http.MethodHead {
		_, _ = io.Copy(w, resp.Body)
	}
}

func (s *Server) handleBrowserWebSocket(w http.ResponseWriter, r *http.Request) {
	key, ok := browserUserKey(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, errors.New("authentication required"))
		return
	}

	decoded, err := base64.RawURLEncoding.DecodeString(r.PathValue("target"))
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid browser websocket url"))
		return
	}
	target, err := browserParseWebSocketURL(string(decoded))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	httpURL := browserHTTPURL(target)
	headers := http.Header{}
	headers.Set("Origin", httpURL.Scheme+"://"+httpURL.Host)
	var cookies []string
	for _, cookie := range browserJarFor(key).Cookies(httpURL) {
		cookies = append(cookies, cookie.Name+"="+cookie.Value)
	}
	if len(cookies) > 0 {
		headers.Set("Cookie", strings.Join(cookies, "; "))
	}

	dialer := websocket.Dialer{
		Proxy:            nil,
		NetDialContext:   browserDialContext,
		HandshakeTimeout: 10 * time.Second,
	}
	upstream, _, err := dialer.DialContext(r.Context(), target.String(), headers)
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	defer upstream.Close()

	client, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer client.Close()

	done := make(chan struct{}, 2)
	go func() {
		for {
			messageType, message, err := client.ReadMessage()
			if err != nil {
				break
			}
			if err := upstream.WriteMessage(messageType, message); err != nil {
				break
			}
		}
		done <- struct{}{}
	}()
	go func() {
		for {
			messageType, message, err := upstream.ReadMessage()
			if err != nil {
				break
			}
			if err := client.WriteMessage(messageType, message); err != nil {
				break
			}
		}
		done <- struct{}{}
	}()
	<-done
	_ = client.Close()
	_ = upstream.Close()
}

func (s *Server) handleClearBrowserCookies(w http.ResponseWriter, r *http.Request) {
	key, ok := browserUserKey(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, errors.New("authentication required"))
		return
	}
	browserJars.Lock()
	delete(browserJars.jars, key)
	browserJars.Unlock()
	w.WriteHeader(http.StatusNoContent)
}
