// Thin client for ServerDash's Go API. Requests go through the same origin
// the dashboard is served from; the Node server (dev or prod) proxies /api
// through to the Go backend, so no base URL configuration is needed here.

export class ApiError extends Error {
	constructor(status, message) {
		super(message);
		this.status = status;
	}
}

// --- Cluster target ---
// When a cluster node is selected in the server switcher, server-scoped
// calls (metrics, containers, pods, tools) are routed through this
// primary's proxy to that node. Everything else (auth, settings, admin)
// always stays on the server you're signed in to. Mirrors the backend's
// proxyablePrefixes.
const proxyable = ['/api/system', '/api/runtime', '/api/host', '/api/containers', '/api/managed-containers', '/api/images', '/api/k8s', '/api/services', '/api/journal', '/api/files', '/api/tests'];
let targetNode = null;

export function setTargetNode(id) {
	targetNode = id || null;
}

function route(path) {
	if (!targetNode) return path;
	const bare = path.split('?')[0];
	if (!proxyable.some((p) => bare === p || bare.startsWith(p + '/'))) return path;
	return `/api/cluster/nodes/${encodeURIComponent(targetNode)}/proxy${path}`;
}

async function request(path, options = {}) {
	const res = await fetch(route(path), {
		headers: { 'Content-Type': 'application/json' },
		credentials: 'include',
		...options,
	});
	if (!res.ok) {
		const body = await res.json().catch(() => ({}));
		throw new ApiError(res.status, body.error || `${res.status} ${res.statusText}`);
	}
	if (res.status === 204) return null;
	return res.json();
}

const del = (path) => request(path, { method: 'DELETE' });
const post = (path, body) => request(path, { method: 'POST', body: body !== undefined ? JSON.stringify(body) : undefined });
const put = (path, body) => request(path, { method: 'PUT', body: JSON.stringify(body) });

function wsUrl(path) {
	const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
	return `${proto}//${window.location.host}${route(path)}`;
}

function encodeBrowserTarget(url) {
	const bytes = new TextEncoder().encode(url);
	let binary = '';
	for (const byte of bytes) binary += String.fromCharCode(byte);
	return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

export const api = {
	// --- Auth / setup ---
	setupStatus: () => request('/api/setup/status'),
	setup: (username, password, setupCode) => post('/api/setup', { username, password, setupCode }),
	login: (username, password) => post('/api/auth/login', { username, password }),
	secondStep: (answer) => post('/api/auth/two-step', answer),
	logout: () => post('/api/auth/logout'),
	me: () => request('/api/auth/me'),
	authProviders: () => request('/api/auth/providers'),

	// --- Your own sign-in ---
	sessions: () => request('/api/profile/sessions'),
	endSession: (id) => del(`/api/profile/sessions/${id}`),
	endOtherSessions: () => del('/api/profile/sessions'),
	twoStep: () => request('/api/profile/two-step'),
	startApp: (password) => post('/api/profile/two-step/app', { password }),
	confirmApp: (code) => post('/api/profile/two-step/app/confirm', { code }),
	startPasskey: (password) => post('/api/profile/two-step/passkey', { password }),
	confirmPasskey: (name, passkey) => post('/api/profile/two-step/passkey/confirm', { name, passkey }),
	newRecoveryCodes: (password) => post('/api/profile/two-step/recovery', { password }),
	removeStep: (password, remove) => post('/api/profile/two-step/remove', { password, remove }),

	// --- Single sign-on (admin) ---
	sso: () => request('/api/sso'),
	updateSsoOidc: (settings) => put('/api/sso/oidc', settings),
	updateSsoAccess: (settings) => put('/api/sso/access', settings),
	identities: () => request('/api/identities'),
	approveIdentity: (id, choice) => post(`/api/identities/${id}/approve`, choice),
	deleteIdentity: (id) => del(`/api/identities/${id}`),

	// --- Audit log (admin) ---
	audit: (filters) => request(`/api/audit?${new URLSearchParams(filters)}`),
	auditExportUrl: (filters, format) => `/api/audit/export?${new URLSearchParams({ ...filters, format })}`,

	// --- Email alerts (admin) ---
	alerts: () => request('/api/alerts'),
	updateAlerts: (settings) => put('/api/alerts', settings),
	testAlert: () => post('/api/alerts/test'),

	// --- Users and roles ---
	users: () => request('/api/users'),
	roles: () => request('/api/roles'),
	createRole: (role) => post('/api/roles', role),
	updateRole: (id, role) => put(`/api/roles/${id}`, role),
	deleteRole: (id) => del(`/api/roles/${id}`),
	createUser: (username, password, role) => post('/api/users', { username, password, role }),
	setUserRole: (id, role) => put(`/api/users/${id}/role`, { role }),
	setUserPassword: (id, password) => put(`/api/users/${id}/password`, { password }),
	endUserSessions: (id) => del(`/api/users/${id}/sessions`),
	removeUserTwoStep: (id) => del(`/api/users/${id}/two-step`),
	deleteUser: (id) => del(`/api/users/${id}`),

	// --- System / runtime ---
	system: () => request('/api/system'),
	runtime: () => request('/api/runtime'),
	systemHistory: (range = '1h') => request(`/api/system/history?range=${range}`),
	processes: (sort = 'cpu', limit = 0) => request(`/api/system/processes?sort=${sort}&limit=${limit}`),
	signalProcess: (pid, signal) => post(`/api/system/processes/${pid}/signal`, { signal }),
	ports: () => request('/api/system/ports'),
	interfaces: () => request('/api/system/interfaces'),
	host: () => request('/api/host'),
	files: (filePath) => request(`/api/files?path=${encodeURIComponent(filePath)}`),
	fileContentUrl: (filePath, download = false) =>
		route(`/api/files/content?path=${encodeURIComponent(filePath)}${download ? '&download=1' : ''}`),
	hostTerminalSocketUrl: () => wsUrl('/api/host/terminal'),
	browserProxyUrl: (url) => route(`/api/browser/proxy/${encodeBrowserTarget(url)}`),
	browserWebSocketUrl: (url) => wsUrl(`/api/browser/ws/${encodeBrowserTarget(url)}`),
	chromiumSocketUrl: () => wsUrl('/api/browser/chromium'),
	clearBrowserCookies: () => del('/api/browser/cookies'),
	services: () => request('/api/services'),
	serviceAction: (name, action) => post(`/api/services/${encodeURIComponent(name)}/${action}`),
	journal: (opts = {}) => {
		const params = new URLSearchParams();
		for (const [k, v] of Object.entries(opts)) if (v !== undefined && v !== '' && v !== null) params.set(k, v);
		return request(`/api/journal?${params}`);
	},

	// --- Containers (Docker/Podman) ---
	containers: () => request('/api/containers'),
	startContainer: (id) => post(`/api/containers/${id}/start`),
	stopContainer: (id) => post(`/api/containers/${id}/stop`),
	restartContainer: (id) => post(`/api/containers/${id}/restart`),
	setContainerNickname: (id, nickname) => put(`/api/containers/${id}/nickname`, { nickname }),
	deleteContainerNickname: (id) => del(`/api/containers/${id}/nickname`),
	containerLogsSocketUrl: (id) => wsUrl(`/api/containers/${id}/logs`),
	containerTerminalSocketUrl: (id) => wsUrl(`/api/containers/${id}/terminal`),
	createContainer: (spec) => post('/api/containers/create', spec),
	removeContainer: (id, force = true) => del(`/api/containers/${id}?force=${force}`),

	// --- Docker/Podman images ---
	images: () => request('/api/images'),
	pullImage: (image) => post('/api/images/pull', { image }),
	removeImage: (id, force = true) => del(`/api/images/${encodeURIComponent(id)}?force=${force}`),

	// --- ServerDash Containers (native installs only) ---
	managedContainers: () => request('/api/managed-containers'),
	createManagedContainer: (spec) => post('/api/managed-containers', spec),
	adoptManagedContainer: (id) => post('/api/managed-containers/adopt', { id }),
	updateManagedContainer: (id, spec) => put(`/api/managed-containers/${encodeURIComponent(id)}`, spec),
	deleteManagedContainer: (id, removeContainer = true) =>
		del(`/api/managed-containers/${encodeURIComponent(id)}?removeContainer=${removeContainer}`),
	deployManagedContainer: (id) => post(`/api/managed-containers/${encodeURIComponent(id)}/deploy`),
	rollbackManagedContainer: (id) => post(`/api/managed-containers/${encodeURIComponent(id)}/rollback`),
	managedContainerAction: (id, action) => post(`/api/managed-containers/${encodeURIComponent(id)}/${action}`),

	// --- Kubernetes ---
	k8sStatus: () => request('/api/k8s/status'),
	k8sPods: (opts = {}) => {
		const params = new URLSearchParams();
		if (opts.context) params.set('context', opts.context);
		if (opts.namespace) params.set('namespace', opts.namespace);
		const qs = params.toString();
		return request(`/api/k8s/pods${qs ? `?${qs}` : ''}`);
	},
	restartPod: (namespace, name, context) =>
		post(`/api/k8s/pods/${namespace}/${name}/restart${context ? `?context=${context}` : ''}`),
	setPodNickname: (namespace, name, nickname, context) =>
		put(`/api/k8s/pods/${namespace}/${name}/nickname${context ? `?context=${context}` : ''}`, { nickname }),
	deletePodNickname: (namespace, name, context) =>
		del(`/api/k8s/pods/${namespace}/${name}/nickname${context ? `?context=${context}` : ''}`),
	podLogsSocketUrl: (namespace, name, context) =>
		wsUrl(`/api/k8s/pods/${namespace}/${name}/logs${context ? `?context=${context}` : ''}`),
	k8sDeployments: (opts = {}) => {
		const params = new URLSearchParams();
		if (opts.context) params.set('context', opts.context);
		if (opts.namespace) params.set('namespace', opts.namespace);
		const qs = params.toString();
		return request(`/api/k8s/deployments${qs ? `?${qs}` : ''}`);
	},
	k8sServices: (opts = {}) => {
		const params = new URLSearchParams();
		if (opts.context) params.set('context', opts.context);
		if (opts.namespace) params.set('namespace', opts.namespace);
		const qs = params.toString();
		return request(`/api/k8s/services${qs ? `?${qs}` : ''}`);
	},
	scaleDeployment: (namespace, name, replicas, context) =>
		post(`/api/k8s/deployments/${namespace}/${name}/scale?replicas=${replicas}${context ? `&context=${context}` : ''}`),
	restartDeployment: (namespace, name, context) =>
		post(`/api/k8s/deployments/${namespace}/${name}/restart${context ? `?context=${context}` : ''}`),
	deletePod: (namespace, name, context) =>
		del(`/api/k8s/pods/${namespace}/${name}${context ? `?context=${context}` : ''}`),

	// --- Automation (admin) ---
	automationRules: () => request('/api/automation/rules'),
	updateAutomationRule: (id, rule) => put(`/api/automation/rules/${id}`, rule),
	pruneNow: () => post('/api/automation/prune'),

	// --- Scripts (admin) ---
	scripts: () => request('/api/scripts'),
	createScript: (script) => post('/api/scripts', script),
	updateScript: (id, script) => put(`/api/scripts/${id}`, script),
	deleteScript: (id) => del(`/api/scripts/${id}`),
	runScript: (id) => post(`/api/scripts/${id}/run`),
	scriptRuns: (id) => request(`/api/scripts/${id}/runs`),
	runTest: (test) => post('/api/tests/run', test),

	// --- Workflows: block-based deployment automations (admin) ---
	workflows: () => request('/api/workflows'),
	createWorkflow: (workflow) => post('/api/workflows', workflow),
	updateWorkflow: (id, workflow) => put(`/api/workflows/${id}`, workflow),
	deleteWorkflow: (id) => del(`/api/workflows/${id}`),
	runWorkflow: (id) => post(`/api/workflows/${id}/run`),
	workflowRuns: (id) => request(`/api/workflows/${id}/runs`),
	plugins: () => request('/api/plugins'),
	reloadPlugins: () => request('/api/plugins/reload', { method: 'POST' }),
	updatePlugin: (id, state) => request(`/api/plugins/${encodeURIComponent(id)}`, { method: 'PUT', body: JSON.stringify(state) }),
	pluginWidget: (id, widget, refresh = false) =>
		request(`/api/plugins/${encodeURIComponent(id)}/widgets/${encodeURIComponent(widget)}${refresh ? '?refresh=1' : ''}`),
	// Resolves with {ok, output, error} even when the command fails, so its output can be shown.
	runPluginAction: async (id, action) => {
		const res = await fetch(`/api/plugins/${encodeURIComponent(id)}/actions/${encodeURIComponent(action)}`, { method: 'POST', credentials: 'include' });
		const body = await res.json().catch(() => ({}));
		return { ok: res.ok && body.ok !== false, output: body.output ?? '', error: body.error ?? (res.ok ? '' : `${res.status} ${res.statusText}`) };
	},
	recentWorkflowRuns: (limit = 50) => request(`/api/workflow-runs?limit=${limit}`),
	workflowHookUrl: (token) => `${window.location.origin}/api/hooks/${token}`,

	// --- Cluster ---
	cluster: () => request('/api/cluster'),
	setClusterMode: (mode) => put('/api/cluster/mode', { mode }),
	createJoinToken: (role, primaryUrl, ttlHours) => post('/api/cluster/tokens', { role, primaryUrl, ttlHours }),
	updateClusterNode: (id, node) => put(`/api/cluster/nodes/${id}`, node),
	deleteClusterNode: (id) => del(`/api/cluster/nodes/${id}`),
	joinCluster: (token, name, selfUrl) => post('/api/cluster/join', { token, name, selfUrl }),
	leaveCluster: () => post('/api/cluster/leave'),
	updateClusterSelf: (name, selfUrl) => put('/api/cluster/self', { name, selfUrl }),

	// --- Personal preferences ---
	preferences: () => request('/api/preferences'),
	updatePreferences: (patch) => put('/api/preferences', patch),
	resetPreferences: () => del('/api/preferences'),
	profileAvatar: () => request('/api/profile/avatar'),
	uploadAvatar: (blob) => request('/api/profile/avatar', { method: 'PUT', body: blob, headers: { 'Content-Type': blob.type } }),
	removeAvatar: () => del('/api/profile/avatar'),
	useSignInAvatar: () => post('/api/profile/avatar/sign-in'),
	removeUserAvatar: (id) => del(`/api/users/${id}/avatar`),

	// --- Settings / branding / appearance ---
	settings: () => request('/api/settings'),
	updateSettings: (patch) => put('/api/settings', patch),
	// name: logo, logo-light, favicon or sign-in-image
	uploadBrandImage: async (name, file) => {
		const form = new FormData();
		form.append(name, file);
		const res = await fetch(`/api/settings/${name}`, { method: 'POST', credentials: 'include', body: form });
		if (!res.ok) {
			const body = await res.json().catch(() => ({}));
			throw new ApiError(res.status, body.error || `${res.status} ${res.statusText}`);
		}
		return res.json();
	},
	deleteBrandImage: (name) => del(`/api/settings/${name}`),

	// --- Self-update (admin) ---
	updateStatus: () => request('/api/updates/status'),
	updateProgress: () => request('/api/updates/progress'),
	applyUpdate: () => post('/api/updates/apply'),
};
