package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"serverdash/internal/auth"
	"serverdash/internal/store"
)

// auditRule says how requests to one route appear in the audit log.
type auditRule struct {
	action string
	// target names what the request acts on. It runs before the handler,
	// so something being deleted can still be looked up.
	target func(s *Server, r *http.Request) string
	// body lists top-level JSON fields that are safe to record. Only fields
	// named here are ever read, so a new secret field can't slip in. If
	// there's no target, the first one becomes the target.
	body []string
	// session marks WebSockets that give control of something: opening and
	// closing are recorded separately.
	session bool
}

func pathTarget(names ...string) func(*Server, *http.Request) string {
	return func(_ *Server, r *http.Request) string {
		var v []string
		for _, n := range names {
			v = append(v, r.PathValue(n))
		}
		return strings.Join(v, "/")
	}
}

func named(name string) func(*Server, *http.Request) string {
	return func(*Server, *http.Request) string { return name }
}

// auditRules covers every route that changes something or opens a shell.
// TestEveryChangeIsAudited fails when a new one is missing.
var auditRules = map[string]auditRule{
	"POST /api/setup":                   {action: "user.setup", body: []string{"username"}},
	"POST /api/auth/login":              {action: "auth.login"},
	"GET /api/auth/oidc/callback":       {action: "auth.login"},
	"POST /api/auth/two-step":           {action: "auth.login"},
	"DELETE /api/profile/sessions":      {action: "auth.sign-out-other-devices"},
	"DELETE /api/profile/sessions/{id}": {action: "auth.sign-out-device"},

	"POST /api/profile/two-step/app/confirm":     {action: "auth.two-step-add", target: named("authenticator app")},
	"POST /api/profile/two-step/passkey/confirm": {action: "auth.two-step-add", target: named("passkey")},
	"POST /api/profile/two-step/recovery":        {action: "auth.two-step-recovery-codes"},
	"POST /api/profile/two-step/remove":          {action: "auth.two-step-remove"},
	"DELETE /api/users/{id}/sessions":            {action: "user.sign-out", target: userTarget},
	"DELETE /api/users/{id}/two-step":            {action: "user.two-step-remove", target: userTarget},
	"POST /api/auth/logout":                      {action: "auth.logout"},
	"POST /api/users":                            {action: "user.create", body: []string{"username", "role"}},
	"PUT /api/users/{id}/role":                   {action: "user.role", target: userTarget, body: []string{"role"}},
	"PUT /api/users/{id}/password":               {action: "user.password", target: userTarget},
	"DELETE /api/users/{id}":                     {action: "user.delete", target: userTarget},
	"DELETE /api/users/{id}/avatar":              {action: "user.picture-remove", target: userTarget},
	"POST /api/roles":                            {action: "user.role-create", body: []string{"name"}},
	"PUT /api/roles/{id}":                        {action: "user.role-update", target: roleTarget},
	"DELETE /api/roles/{id}":                     {action: "user.role-delete", target: roleTarget},
	"POST /api/identities/{id}/approve":          {action: "user.sso-approve", target: identityTarget, body: []string{"role", "userId"}},
	"DELETE /api/identities/{id}":                {action: "user.sso-remove", target: identityTarget},

	"GET /api/host/terminal":            {action: "shell.host", session: true},
	"GET /api/containers/{id}/terminal": {action: "shell.container", target: containerTarget, session: true},
	"/api/browser/chromium":             {action: "shell.browser", session: true},

	"POST /api/services/{name}/{action}":         {action: "service.control", target: pathTarget("name", "action")},
	"POST /api/system/processes/{pid}/signal":    {action: "process.signal", target: pathTarget("pid"), body: []string{"signal"}},
	"POST /api/containers/create":                {action: "container.create", body: []string{"name", "image"}},
	"DELETE /api/containers/{id}":                {action: "container.delete", target: containerTarget},
	"POST /api/containers/{id}/start":            {action: "container.start", target: containerTarget},
	"POST /api/containers/{id}/stop":             {action: "container.stop", target: containerTarget},
	"POST /api/containers/{id}/restart":          {action: "container.restart", target: containerTarget},
	"PUT /api/containers/{id}/nickname":          {action: "container.nickname", target: containerTarget, body: []string{"nickname"}},
	"DELETE /api/containers/{id}/nickname":       {action: "container.nickname", target: containerTarget},
	"POST /api/managed-containers":               {action: "container.create", body: []string{"name", "image"}},
	"POST /api/managed-containers/adopt":         {action: "container.adopt", body: []string{"id"}},
	"PUT /api/managed-containers/{id}":           {action: "container.update", target: managedTarget, body: []string{"image"}},
	"DELETE /api/managed-containers/{id}":        {action: "container.delete", target: managedTarget},
	"POST /api/managed-containers/{id}/deploy":   {action: "container.deploy", target: managedTarget},
	"POST /api/managed-containers/{id}/rollback": {action: "container.rollback", target: managedTarget},
	"POST /api/managed-containers/{id}/{action}": {action: "container.control", target: func(s *Server, r *http.Request) string {
		return managedTarget(s, r) + "/" + r.PathValue("action")
	}},
	"POST /api/images/pull":   {action: "image.pull", body: []string{"image"}},
	"DELETE /api/images/{id}": {action: "image.delete", target: pathTarget("id")},

	"DELETE /api/k8s/pods/{namespace}/{name}":              {action: "kubernetes.delete-pod", target: pathTarget("namespace", "name")},
	"POST /api/k8s/pods/{namespace}/{name}/restart":        {action: "kubernetes.restart-pod", target: pathTarget("namespace", "name")},
	"POST /api/k8s/deployments/{namespace}/{name}/scale":   {action: "kubernetes.scale", target: pathTarget("namespace", "name"), body: []string{"replicas"}},
	"POST /api/k8s/deployments/{namespace}/{name}/restart": {action: "kubernetes.restart", target: pathTarget("namespace", "name")},
	"PUT /api/k8s/pods/{namespace}/{name}/nickname":        {action: "kubernetes.nickname", target: pathTarget("namespace", "name")},
	"DELETE /api/k8s/pods/{namespace}/{name}/nickname":     {action: "kubernetes.nickname", target: pathTarget("namespace", "name")},

	"PUT /api/automation/rules/{id}": {action: "automation.update", target: pathTarget("id"), body: []string{"enabled", "schedule"}},
	"POST /api/automation/prune":     {action: "automation.prune"},
	"POST /api/scripts":              {action: "script.create", body: []string{"name", "schedule"}},
	"PUT /api/scripts/{id}":          {action: "script.update", target: scriptTarget, body: []string{"name", "schedule", "enabled"}},
	"DELETE /api/scripts/{id}":       {action: "script.delete", target: scriptTarget},
	"POST /api/scripts/{id}/run":     {action: "script.run", target: scriptTarget},
	"POST /api/tests/run":            {action: "script.test"},
	"POST /api/workflows":            {action: "workflow.create", body: []string{"name", "enabled"}},
	"PUT /api/workflows/{id}":        {action: "workflow.update", target: workflowTarget, body: []string{"name", "enabled"}},
	"DELETE /api/workflows/{id}":     {action: "workflow.delete", target: workflowTarget},
	"POST /api/workflows/{id}/run":   {action: "workflow.run", target: workflowTarget},
	// The token in this path is a secret; the handler names the workflow.
	"POST /api/hooks/{token}": {action: "workflow.webhook"},

	"POST /api/plugins/reload":                {action: "plugin.reload"},
	"PUT /api/plugins/{id}":                   {action: "plugin.update", target: pathTarget("id"), body: []string{"enabled"}},
	"POST /api/plugins/{id}/actions/{action}": {action: "plugin.action", target: pathTarget("id", "action")},

	"PUT /api/cluster/mode":          {action: "cluster.mode", body: []string{"mode"}},
	"POST /api/cluster/tokens":       {action: "cluster.token", body: []string{"role"}},
	"POST /api/cluster/register":     {action: "cluster.register", body: []string{"name"}},
	"PUT /api/cluster/nodes/{id}":    {action: "cluster.update-node", target: nodeTarget, body: []string{"name", "role"}},
	"DELETE /api/cluster/nodes/{id}": {action: "cluster.remove-node", target: nodeTarget},
	"POST /api/cluster/join":         {action: "cluster.join", body: []string{"name"}},
	"POST /api/cluster/leave":        {action: "cluster.leave"},
	"PUT /api/cluster/self":          {action: "cluster.update-self", body: []string{"name"}},

	"PUT /api/settings":                  {action: "settings.appearance"},
	"POST /api/settings/logo":            {action: "settings.logo"},
	"DELETE /api/settings/logo":          {action: "settings.logo", target: named("removed")},
	"POST /api/settings/logo-light":      {action: "settings.logo", target: named("for light themes")},
	"DELETE /api/settings/logo-light":    {action: "settings.logo", target: named("for light themes, removed")},
	"POST /api/settings/favicon":         {action: "settings.tab-icon"},
	"DELETE /api/settings/favicon":       {action: "settings.tab-icon", target: named("removed")},
	"POST /api/settings/sign-in-image":   {action: "settings.sign-in-picture"},
	"DELETE /api/settings/sign-in-image": {action: "settings.sign-in-picture", target: named("removed")},
	"PUT /api/alerts":                    {action: "settings.alerts", body: []string{"enabled", "provider"}},
	"PUT /api/sso/oidc":                  {action: "settings.sso", target: named("OpenID Connect"), body: []string{"enabled", "issuer", "clientId", "redirectUrl"}},
	"PUT /api/sso/access":                {action: "settings.sso", target: named("Cloudflare Access"), body: []string{"enabled", "teamDomain", "audience"}},
	"POST /api/alerts/test":              {action: "settings.test-email"},
	"POST /api/updates/apply":            {action: "settings.update-serverdash"},
	"GET /api/audit/export":              {action: "audit.export"},
}

// notAudited lists the changing routes left out on purpose.
var notAudited = map[string]string{
	"POST /api/cluster/heartbeat":        "sent by every node every few seconds",
	"PUT /api/preferences":               "someone's own theme and layout",
	"DELETE /api/preferences":            "someone's own theme and layout",
	"PUT /api/profile/avatar":            "someone's own picture",
	"DELETE /api/profile/avatar":         "someone's own picture",
	"POST /api/profile/avatar/sign-in":   "someone's own picture",
	"POST /api/profile/two-step/app":     "changes nothing until it's confirmed",
	"POST /api/profile/two-step/passkey": "changes nothing until it's confirmed",
	// Recorded by auditProxy, which knows what was asked of the node.
	"/api/cluster/nodes/{id}/proxy/{path...}": "handled separately",
}

func byID(r *http.Request, find func(id int64) (string, error)) string {
	if id, err := parseID(r); err == nil {
		if name, err := find(id); err == nil && name != "" {
			return name
		}
	}
	return "#" + r.PathValue("id")
}

func userTarget(s *Server, r *http.Request) string {
	return byID(r, func(id int64) (string, error) {
		users, err := s.store.ListUsers(r.Context())
		for _, u := range users {
			if u.ID == id {
				return u.Username, nil
			}
		}
		return "", err
	})
}

func identityTarget(s *Server, r *http.Request) string {
	return byID(r, func(id int64) (string, error) {
		list, err := s.store.ListIdentities(r.Context())
		for _, i := range list {
			if i.ID == id {
				return i.Email + " (" + i.Issuer + " " + i.Subject + ")", nil
			}
		}
		return "", err
	})
}

func scriptTarget(s *Server, r *http.Request) string {
	return byID(r, func(id int64) (string, error) { sc, err := s.store.GetScript(r.Context(), id); return sc.Name, err })
}

func workflowTarget(s *Server, r *http.Request) string {
	return byID(r, func(id int64) (string, error) { wf, err := s.store.GetWorkflow(r.Context(), id); return wf.Name, err })
}

func nodeTarget(s *Server, r *http.Request) string {
	if n, err := s.store.ClusterNode(r.Context(), r.PathValue("id")); err == nil {
		return n.Name
	}
	return r.PathValue("id")
}

func roleTarget(s *Server, r *http.Request) string {
	if role, err := s.store.GetRole(r.Context(), store.Role(r.PathValue("id"))); err == nil {
		return role.Name
	}
	return r.PathValue("id")
}

func containerTarget(s *Server, r *http.Request) string {
	id := r.PathValue("id")
	if s.docker != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if name, err := s.docker.Name(ctx, id); err == nil && name != "" {
			return name
		}
	}
	return id
}

func managedTarget(s *Server, r *http.Request) string {
	id := r.PathValue("id")
	raw, ok, err := s.store.GetManagedContainer(r.Context(), id)
	var c struct {
		Name string `json:"name"`
	}
	if err == nil && ok && json.Unmarshal([]byte(raw), &c) == nil && c.Name != "" {
		return c.Name
	}
	return id
}

type auditKey struct{}

// auditOf returns the entry being built for this request, for handlers that
// know more than the route does. Outside an audited route it's a throwaway.
func auditOf(r *http.Request) *store.AuditEntry {
	if e, ok := r.Context().Value(auditKey{}).(*store.AuditEntry); ok {
		return e
	}
	return &store.AuditEntry{}
}

// auditedMux adds the permission check and the audit log to routes as
// they're registered.
type auditedMux struct {
	*http.ServeMux
	s        *Server
	patterns []string
	access   map[string]access
}

func (m *auditedMux) HandleFunc(pattern string, need access, h http.HandlerFunc) {
	m.patterns = append(m.patterns, pattern)
	m.access[pattern] = need
	// Inside the audit wrapper, so that refusals are recorded too.
	h = m.s.require(need, h)
	if rule, ok := auditRules[pattern]; ok {
		h = m.s.audited(rule, h)
	}
	m.ServeMux.HandleFunc(pattern, h)
}

func (s *Server) audited(rule auditRule, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		e := &store.AuditEntry{Action: rule.action, IP: s.clientIP(r)}
		if u, ok := auth.UserFromContext(r.Context()); ok {
			e.User, e.Role = u.Username, string(u.Role)
			// Only look things up for people who are signed in.
			if rule.target != nil {
				e.Target = rule.target(s, r)
			}
		}
		if len(rule.body) > 0 {
			readAuditFields(r, rule, e)
		}
		r = r.WithContext(context.WithValue(r.Context(), auditKey{}, e))
		rec := &auditRecorder{ResponseWriter: w, status: http.StatusOK}
		if rule.session {
			rec.onHijack = func() {
				open := *e
				open.Result, open.Detail = store.AuditSuccess, "opened"
				s.audit(open)
			}
		}
		start := time.Now()
		// Recorded even if the handler panics.
		defer func() {
			if rec.hijacked {
				e.Result, e.Detail = store.AuditSuccess, "closed after "+time.Since(start).Round(time.Second).String()
			}
			if e.Result == "" {
				e.Result = resultOf(rec.status)
			}
			s.audit(*e)
		}()
		next(rec, r)
	}
}

func resultOf(status int) string {
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return store.AuditDenied
	case status >= 400:
		return store.AuditFailed
	}
	return store.AuditSuccess
}

// readAuditFields copies the rule's fields out of a JSON body and puts the
// body back for the handler.
func readAuditFields(r *http.Request, rule auditRule, e *store.AuditEntry) {
	const limit = 1 << 20
	head, err := io.ReadAll(io.LimitReader(r.Body, limit))
	r.Body = struct {
		io.Reader
		io.Closer
	}{io.MultiReader(bytes.NewReader(head), r.Body), r.Body}
	var fields map[string]json.RawMessage
	if err != nil || json.Unmarshal(head, &fields) != nil {
		return
	}
	var detail []string
	for i, name := range rule.body {
		raw, ok := fields[name]
		if !ok {
			continue
		}
		v := strings.Trim(string(raw), `"`)
		var str string
		if json.Unmarshal(raw, &str) == nil {
			v = str
		} else if strings.HasPrefix(v, "{") || strings.HasPrefix(v, "[") {
			continue
		}
		if v == "" || v == "null" {
			continue
		}
		if i == 0 && rule.target == nil && e.Target == "" {
			e.Target = v
		} else {
			detail = append(detail, name+": "+v)
		}
	}
	e.Detail = strings.Join(detail, ", ")
}

// auditRecorder notes the status, and whether a WebSocket took over.
type auditRecorder struct {
	http.ResponseWriter
	status   int
	hijacked bool
	onHijack func()
}

func (a *auditRecorder) WriteHeader(code int) {
	a.status = code
	a.ResponseWriter.WriteHeader(code)
}

func (a *auditRecorder) Unwrap() http.ResponseWriter { return a.ResponseWriter }

func (a *auditRecorder) Flush() { _ = http.NewResponseController(a.ResponseWriter).Flush() }

func (a *auditRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	c, rw, err := http.NewResponseController(a.ResponseWriter).Hijack()
	if err == nil && a.onHijack != nil {
		a.hijacked = true
		a.onHijack()
	}
	return c, rw, err
}

// auditProxy records changes and shells on another server, made through this
// one. The node's own log has the details, under "primary/<user>".
func (s *Server) auditProxy(w http.ResponseWriter, r *http.Request, node, path string) (http.ResponseWriter, func()) {
	shell := strings.HasSuffix(path, "/terminal") && r.Header.Get("Upgrade") != ""
	if (r.Method == http.MethodGet || r.Method == http.MethodHead) && !shell {
		return w, func() {}
	}
	u, _ := auth.UserFromContext(r.Context())
	e := store.AuditEntry{User: u.Username, Role: string(u.Role), IP: s.clientIP(r), Action: "cluster.request", Target: node, Detail: r.Method + " " + path}
	if shell {
		e.Action, e.Detail = "shell.node", path
	}
	rec := &auditRecorder{ResponseWriter: w, status: http.StatusOK}
	return rec, func() {
		e.Result = resultOf(rec.status)
		s.audit(e)
	}
}

// anonLimit caps entries nobody signed in for, so that password guessing
// can't fill the disk or push everything else out of view.
type anonLimit struct {
	mu     sync.Mutex
	minute int64
	n      int
}

const maxAnonPerMinute = 30

func (l *anonLimit) allow() (ok, last bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now := time.Now().Unix() / 60; now != l.minute {
		l.minute, l.n = now, 0
	}
	l.n++
	return l.n <= maxAnonPerMinute, l.n == maxAnonPerMinute
}

func (s *Server) audit(e store.AuditEntry) {
	if e.User == "" && e.Result != store.AuditSuccess {
		ok, last := s.anon.allow()
		if !ok {
			return
		}
		if last {
			e.Detail = strings.TrimPrefix(e.Detail+"; more in this minute aren't listed", "; ")
		}
	}
	s.store.RecordAudit(e)
}

// PruneAuditLog removes entries older than days, now and then daily.
func (s *Server) PruneAuditLog(days int) {
	for {
		if err := s.store.PruneAudit(context.Background(), time.Now().AddDate(0, 0, -days)); err != nil {
			log.Printf("audit: prune: %v", err)
		}
		time.Sleep(24 * time.Hour)
	}
}

// --- Client IP ---

// ParseTrustedProxies reads a comma-separated list of IPs and CIDR ranges.
func ParseTrustedProxies(list string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, v := range strings.FieldsFunc(list, func(c rune) bool { return c == ',' || c == ' ' }) {
		if p, err := netip.ParsePrefix(v); err == nil {
			out = append(out, p.Masked())
		} else if a, err := netip.ParseAddr(v); err == nil {
			a = a.Unmap()
			out = append(out, netip.PrefixFrom(a, a.BitLen()))
		} else {
			return nil, fmt.Errorf("%q isn't an IP address or range", v)
		}
	}
	return out, nil
}

// clientIP is the address a request came from. X-Forwarded-For is only
// believed as far as trusted proxies wrote it: reading from the right, the
// first address that isn't one of them is the client. Anything further left
// is whatever the client chose to send.
func (s *Server) clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	ip = ip.Unmap().WithZone("")
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(hops) - 1; i >= 0 && s.trusted(ip); i-- {
		next, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
		if err != nil {
			break
		}
		ip = next.Unmap().WithZone("")
	}
	return ip.String()
}

func (s *Server) trusted(ip netip.Addr) bool {
	for _, p := range s.trustedProxies {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// --- API (admin) ---

func auditFilter(r *http.Request) (store.AuditFilter, error) {
	q := r.URL.Query()
	f := store.AuditFilter{User: q.Get("user"), Area: q.Get("area"), Result: q.Get("result"), Search: strings.TrimSpace(q.Get("q")), Limit: 100}
	for name, dst := range map[string]*time.Time{"from": &f.From, "to": &f.To} {
		if v := q.Get(name); v != "" {
			t, err := time.Parse(time.RFC3339, v)
			if err != nil {
				return f, fmt.Errorf("%s must be a time like 2026-01-31T00:00:00Z", name)
			}
			*dst = t
		}
	}
	if v := q.Get("before"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return f, errors.New("before must be an entry ID")
		}
		f.Before = n
	}
	return f, nil
}

func (s *Server) handleListAudit(w http.ResponseWriter, r *http.Request) {
	f, err := auditFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	list, err := s.store.ListAudit(r.Context(), f)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	users, err := s.store.AuditUsers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": list, "users": users, "more": len(list) == f.Limit})
}

func (s *Server) handleExportAudit(w http.ResponseWriter, r *http.Request) {
	f, err := auditFilter(r)
	format := r.URL.Query().Get("format")
	if err == nil && format != "csv" && format != "json" {
		err = errors.New("format must be csv or json")
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	auditOf(r).Detail = format
	f.Before, f.Limit = 0, 1000
	// In pages, because the database has one connection: holding it for a
	// slow download would stall the whole dashboard.
	page, err := s.store.ListAudit(r.Context(), f)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="serverdash-audit-%s.%s"`, time.Now().Format("2006-01-02"), format))
	w.Header().Set("Cache-Control", "no-store")
	out := newAuditWriter(w, format)
	for err == nil {
		for _, e := range page {
			out.add(e)
		}
		if len(page) < f.Limit {
			break
		}
		f.Before = page[len(page)-1].ID
		page, err = s.store.ListAudit(r.Context(), f)
	}
	if err != nil {
		// Too late for an error response. Cutting the connection makes the
		// browser report a failed download instead of keeping half a log.
		log.Printf("audit: export: %v", err)
		auditOf(r).Result = store.AuditFailed
		panic(http.ErrAbortHandler)
	}
	out.finish()
}
