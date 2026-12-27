<script>
	import { onDestroy, onMount } from 'svelte';
	import { api, setTargetNode } from './lib/api.js';
	import { ranges } from './lib/charts/timeaxis.js';
	import Announcement from './lib/Announcement.svelte';
	import Avatar from './lib/Avatar.svelte';
	import { applyAppearance, mergeSettings, resolveWidgetLayout } from './lib/preferences.js';
	import SystemOverview from './lib/SystemOverview.svelte';
	import ContainerList from './lib/ContainerList.svelte';
	import ContainersView from './lib/containers/ContainersView.svelte';
	import ToolsView from './lib/ToolsView.svelte';
	import ClusterView from './lib/ClusterView.svelte';
	import PluginsView from './lib/plugins/PluginsView.svelte';
	import PreferencesPanel from './lib/PreferencesPanel.svelte';
	import AutomationsView from './lib/automations/AutomationsView.svelte';
	import AdminPanel from './lib/admin/AdminPanel.svelte';
	import SetupPage from './lib/SetupPage.svelte';
	import LoginPage from './lib/LoginPage.svelte';
	import BrandLogo from './lib/BrandLogo.svelte';
	import Icon from './lib/Icon.svelte';
	import Footer from './lib/Footer.svelte';
	import { can, setPermissions } from './lib/access.svelte.js';

	// 'loading' | 'setup' | 'login' | 'ready'
	let authState = $state('loading');
	let user = $state(null);
	let globalSettings = $state({ appName: 'ServerDash', logoUrl: null, accentColor: '#ffb020', showSystem: true, showContainers: true, refreshSeconds: 5, widgets: [] });
	let preferences = $state({});
	let branding = $derived(mergeSettings(globalSettings, preferences));
	let pluginWidgets = $state([]);
	let runtime = $state(null);

	const pages = ['dashboard', 'tools', 'containers', 'cluster', 'plugins', 'automations', 'admin', 'preferences'];
	// The page lives in the URL hash so a refresh or shared link lands on it.
	// Admin pages add their own name, as in #admin/users.
	const [initialHash, initialSection] = location.hash.slice(1).replace('kubernetes', 'containers').split('/');
	let page = $state(pages.includes(initialHash) ? initialHash : 'dashboard');
	let adminSection = $state((initialHash === 'admin' && initialSection) || 'overview');
	$effect(() => {
		history.replaceState(null, '', `#${page}${page === 'admin' && adminSection !== 'overview' ? `/${adminSection}` : ''}`);
	});

	let snapshot = $state(null);
	let containers = $state([]);
	let metricsHistory = $state([]);
	// Chart period, remembered per browser. Longer ranges are averages over
	// minutes, so they're only refetched once a minute.
	const savedRange = localStorage.getItem('serverdash-chart-range');
	let chartRange = $state(ranges[savedRange] ? savedRange : '1h');
	let historyAt = 0;

	function loadHistory(force = false) {
		if (!force && chartRange !== '1h' && Date.now() - historyAt < 60_000) return;
		historyAt = Date.now();
		const asked = chartRange;
		const server = target;
		api.systemHistory(asked)
			.then((h) => {
				// Ignore an answer for a range or server no longer on screen.
				if (asked === chartRange && server === target) metricsHistory = h;
			})
			.catch(() => {});
	}

	function setChartRange(id) {
		chartRange = id;
		localStorage.setItem('serverdash-chart-range', id);
		loadHistory(true);
	}
	let topProcesses = $state(null);
	let host = $state(null);
	let cluster = $state(null);
	// The cluster node whose dashboard is being viewed (null = this server).
	let target = $state(null);
	let targetNode = $derived(cluster?.nodes?.find((n) => n.id === target) ?? null);

	function loadCluster() {
		api.cluster()
			.then((c) => (cluster = c))
			.catch(() => {});
	}

	function openServer(id) {
		target = id;
		setTargetNode(id);
		snapshot = null;
		containers = [];
		metricsHistory = [];
		historyAt = 0;
		topProcesses = null;
		runtime = null;
		host = null;
		if (page === 'cluster' || page === 'admin' || page === 'automations' || page === 'plugins') page = 'dashboard';
		refresh();
	}
	let error = $state(null);
	let pluginsVersion = $state(0);

	async function loadBranding() {
		try {
			globalSettings = await api.settings();
		} catch {
		}
	}

	async function loadPreferences() {
		try {
			preferences = await api.preferences();
		} catch {
			preferences = {};
		}
	}

	async function loadPluginWidgets() {
		try {
			const result = await api.plugins();
			pluginWidgets = result.plugins
				.filter((p) => p.enabled && p.dashboard)
				.flatMap((p) => (p.widgets ?? []).map((widget) => ({ id: `plugin:${p.id}:${widget.id}`, plugin: p, widget })));
		} catch {
			pluginWidgets = [];
		}
	}

	// Permissions first, so that no page is drawn without them.
	function setUser(u) {
		// Unchanged is the usual answer to a recheck, and shouldn't redraw.
		if (JSON.stringify(u) === JSON.stringify(user)) return;
		setPermissions(u.permissions);
		user = u;
	}

	// Someone's role can change while they're signed in.
	let checkedAt = Date.now();
	function recheckUser(now = false) {
		if (!now && Date.now() - checkedAt < 60_000) return;
		checkedAt = Date.now();
		api.me().then(setUser).catch(() => {});
	}

	async function resolveAuth() {
		try {
			await onAuthed(await api.me());
			return;
		} catch (e) {
			if (e.status !== 401) {
				error = e.message;
			}
		}
		try {
			const { needsSetup } = await api.setupStatus();
			authState = needsSetup ? 'setup' : 'login';
		} catch (e) {
			error = e.message;
		}
	}

	async function onAuthed(u) {
		setUser(u);
		// First, so that the page doesn't open in the server's colors and then
		// switch to this person's.
		// The settings too: the admin pages start from them, and would offer to
		// save blanks.
		await Promise.all([loadPreferences(), brandingLoaded]);
		authState = 'ready';
	}

	async function logout() {
		const { redirect } = await api.logout();
		if (redirect) {
			// Signed in by Cloudflare Access, which has its own sign-out page.
			window.location.assign(redirect);
			return;
		}
		user = null;
		preferences = {};
		pluginWidgets = [];
		page = 'dashboard';
		authState = 'login';
	}

	async function refresh() {
		recheckUser();
		try {
			const [sys, list] = await Promise.all([api.system(), can('containers.view') ? api.containers() : []]);
			snapshot = sys;
			containers = list;
			error = null;
		} catch (e) {
			if (e.status === 401) {
				authState = 'login';
				preferences = {};
				return;
			}
			if (e.status === 403) recheckUser(true);
			error = e.message;
		}
		if (page === 'cluster' || !cluster) loadCluster();
		if (page === 'dashboard') {
			loadHistory();
			if (can('server.processes')) {
				api.processes('cpu', 6)
					.then((p) => (topProcesses = p))
					.catch(() => {});
			}
		}
		api.runtime()
			.then((r) => (runtime = r))
			.catch(() => {});
	}

	let timer;
	let brandingLoaded;
	onMount(async () => {
		brandingLoaded = loadBranding();
		await Promise.all([brandingLoaded, resolveAuth()]);
	});
	$effect(() => {
		branding;
		applyAppearance(branding);
	});
	$effect(() => {
		if (authState === 'ready') {
			loadPluginWidgets();
		}
	});
	$effect(() => {
		if (authState === 'ready') {
			page;
			target;
			if (!host) {
				api.host()
					.then((h) => (host = h))
					.catch(() => {});
			}
			refresh();
			timer = setInterval(refresh, (branding.refreshSeconds || 5) * 1000);
			return () => clearInterval(timer);
		}
	});
	onDestroy(() => clearInterval(timer));

	// Pages that need a permission; the others are for everyone.
	let allowed = $derived({
		containers: can('containers.view', 'kubernetes.view'),
		automations: can('automation.workflows', 'automation.scripts', 'automation.rules'),
		admin: can('users.manage', 'sso.manage', 'settings.manage', 'alerts.manage', 'audit.view', 'updates.manage'),
	});
	$effect(() => {
		if (user && allowed[page] === false) page = 'dashboard';
	});
	let dashboardLayout = $derived(resolveWidgetLayout(branding, pluginWidgets));

	function onBrandingChange(updated) {
		globalSettings = updated;
	}

	function onPreferencesChange(updated) {
		preferences = updated ?? {};
	}
</script>

{#if authState === 'loading'}
	<div class="center"><p class="muted">Loading…</p></div>
{:else if authState === 'setup'}
	<SetupPage {branding} onready={onAuthed} onbrandingchange={onBrandingChange} />
{:else if authState === 'login'}
	<LoginPage {branding} onready={onAuthed} />
{:else}
	<header class="topbar">
		<div class="brand">
			<BrandLogo {branding} size={branding.logoHeight || 22} />
			<div class="brand-copy">
				{#if branding.headerText}<span class="eyebrow">{branding.headerText}</span>{/if}
				<h1>{branding.appName}</h1>
			</div>
		</div>
		<nav class="primary-nav" aria-label="Primary">
			<button class:active={page === 'dashboard'} title="Dashboard" onclick={() => (page = 'dashboard')}><Icon name="Home" size={14} /> <span>Dashboard</span></button>
			<button class:active={page === 'tools'} title="Tools" onclick={() => (page = 'tools')}><Icon name="Wrench" size={14} /> <span>Tools</span></button>
			{#if allowed.containers}
				<button class:active={page === 'containers'} title="Containers" onclick={() => (page = 'containers')}><Icon name="Container" size={14} /> <span>Containers</span></button>
			{/if}
			<button class:active={page === 'cluster'} title="Cluster" onclick={() => (page = 'cluster')}><Icon name="Organization" size={14} /> <span>Cluster</span></button>
			{#if !target}
				<button class:active={page === 'plugins'} title="Plugins" onclick={() => (page = 'plugins')}><Icon name="Puzzle" size={14} /> <span>Plugins</span></button>
			{/if}
			<button class:active={page === 'preferences'} title="Preferences" onclick={() => (page = 'preferences')}><Icon name="Preferences" size={14} /> <span>Preferences</span></button>
			{#if (allowed.automations || allowed.admin) && !target}
				<span class="nav-divider" aria-hidden="true"></span>
				{#if allowed.automations}<button class:active={page === 'automations'} title="Automations" onclick={() => (page = 'automations')}><Icon name="Robot" size={14} /> <span>Automations</span></button>{/if}
				{#if allowed.admin}<button class:active={page === 'admin'} title="Admin" onclick={() => (page = 'admin')}><Icon name="Shield" size={14} /> <span>Admin</span></button>{/if}
			{/if}
		</nav>
		<div class="topbar-actions">
			{#if cluster?.nodes?.length}
				<label class="switcher" title="Choose which server to manage">
					<Icon name="Server" size={14} />
					<select value={target ?? ''} onchange={(e) => openServer(e.currentTarget.value || null)}>
						<option value="">{cluster.self?.hostname ?? 'This server'} (this server)</option>
						{#each cluster.nodes as n (n.id)}
							<option value={n.id} disabled={!n.online || !n.url}>{n.name}{n.online ? '' : ' (offline)'}{n.url ? '' : ' (no address)'}</option>
						{/each}
					</select>
				</label>
			{/if}
			<div class="user">
				<button class="me" title="Your preferences" onclick={() => (page = 'preferences')}>
					<Avatar {user} />
					<span class="who"><b>{user.username}</b><small>{user.roleName}</small></span>
				</button>
				<button class="btn subtle signout" title="Sign out" onclick={logout}><Icon name="Exit" size={13} /> <span>Sign out</span></button>
			</div>
		</div>
	</header>

	<Announcement {branding} />
	<main class:wide={['dashboard', 'tools', 'admin'].includes(page)}>
		{#if targetNode}
			<div class="remote-banner">
				<Icon name="Connect" size={15} />
				<span>Managing <b>{targetNode.name}</b> through this server{targetNode.role === 'replica' ? ' · replica' : ''}</span>
				<button class="btn subtle" onclick={() => openServer(null)}><Icon name="Home" size={13} /> Back to this server</button>
			</div>
		{/if}
		{#if error}
			<p class="error">Couldn't reach {branding.appName}'s API: {error}</p>
		{/if}

		{#if page === 'dashboard'}
			{#if branding.showSystem}
				<SystemOverview
					{snapshot}
					{runtime}
					history={metricsHistory}
					range={chartRange}
					onrange={setChartRange}
					{containers}
					processes={topProcesses}
					settings={branding}
					widgetLayout={host?.containersRuntime === false || !can('containers.view') ? dashboardLayout.filter((item) => item.id !== 'containers') : dashboardLayout}
					{pluginWidgets}
					onnavigate={(p) => (page = p)}
				/>
			{/if}
			{#if branding.showContainers && can('containers.view') && host?.containersRuntime !== false}
				<ContainerList {containers} onaction={refresh} />
			{/if}
		{:else if page === 'tools'}
			<ToolsView {host} {snapshot} refreshSeconds={branding.refreshSeconds || 5} />
		{:else if page === 'cluster'}
			<ClusterView
				{cluster}
				settings={branding}
				onopen={(id) => {
					openServer(id);
					page = 'dashboard';
				}}
				onchange={loadCluster}
			/>
		{:else if page === 'containers'}
			<ContainersView {containers} {host} onaction={refresh} />
		{:else if page === 'plugins'}
			<PluginsView onchange={() => { pluginsVersion++; loadPluginWidgets(); }} />
		{:else if page === 'automations'}
			<AutomationsView />
		{:else if page === 'preferences'}
			<PreferencesPanel {user} onuser={setUser} settings={globalSettings} {preferences} onpreferences={onPreferencesChange} />
		{:else if page === 'admin'}
			<AdminPanel {user} settings={globalSettings} {preferences} section={adminSection} onsection={(id) => (adminSection = id)} onsettings={onBrandingChange} />
		{/if}
	</main>

	<Footer {branding} />
{/if}

<style>
	.center {
		min-height: 100vh;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.muted {
		color: var(--muted);
	}
	.topbar {
		position: sticky;
		top: 0;
		z-index: 20;
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 18px;
		padding: 11px 24px;
		border-bottom: 1px solid var(--border);
		background: var(--surface);
	}
	.brand {
		display: flex;
		align-items: center;
		gap: 11px;
		min-width: 0;
	}
	.brand-copy {
		display: flex;
		flex-direction: column;
		gap: 1px;
		min-width: 0;
	}
	.eyebrow {
		font-size: 9px;
		font-weight: 600;
		letter-spacing: 0.14em;
		text-transform: uppercase;
		color: var(--muted);
	}
	h1 {
		max-width: 220px;
		margin: 0;
		font-size: 16px;
		letter-spacing: -0.01em;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.primary-nav {
		display: flex;
		align-items: center;
		gap: 3px;
		min-width: 0;
		padding: 3px;
		border: 1px solid var(--border);
		border-radius: 12px;
		background: var(--sur2);
		overflow-x: auto;
		scrollbar-width: none;
	}
	.primary-nav::-webkit-scrollbar {
		display: none;
	}
	.primary-nav button {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		flex: 0 0 auto;
		white-space: nowrap;
		background: none;
		border: none;
		border-radius: 9px;
		padding: 8px 12px;
		font-family: var(--font-sans);
		font-size: 12px;
		color: var(--muted);
		transition:
			background 0.15s ease,
			color 0.15s ease;
	}
	.primary-nav button:hover {
		background: color-mix(in srgb, var(--text) 5%, transparent);
		color: var(--text);
	}
	.primary-nav button.active {
		background: var(--accent-soft);
		color: var(--accent-text);
		font-weight: 500;
		box-shadow: inset 0 0 0 1px var(--border-strong);
	}
	.nav-divider {
		width: 1px;
		height: 20px;
		margin: 0 4px;
		background: var(--border2);
	}
	.topbar-actions {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.switcher {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		color: var(--muted);
	}
	.switcher select {
		max-width: 190px;
		padding: 7px 10px;
		font-size: 12px;
		border-radius: 10px;
	}
	.user {
		display: flex;
		align-items: center;
		gap: 9px;
		font-size: 12px;
	}
	.me {
		display: flex;
		align-items: center;
		gap: 9px;
		padding: 0;
		border: 0;
		background: none;
		color: var(--text);
		text-align: left;
	}
	.who {
		display: flex;
		flex-direction: column;
		line-height: 1.15;
	}
	.who b {
		font-size: 12px;
		font-weight: 600;
	}
	.who small {
		font-size: 9px;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.signout {
		white-space: nowrap;
	}
	@media (max-width: 1120px) {
		.topbar {
			grid-template-columns: auto minmax(0, 1fr);
			row-gap: 10px;
		}
		.topbar-actions {
			grid-column: 2;
			justify-content: flex-end;
		}
		.primary-nav {
			grid-column: 1 / -1;
			grid-row: 2;
		}
	}
	@media (max-width: 640px) {
		.topbar {
			padding: 10px 14px;
		}
		.topbar-actions {
			grid-column: 2;
		}
		.who small,
		.signout span,
		.primary-nav button span {
			display: none;
		}
		.primary-nav button {
			padding: 8px 10px;
		}
	}
	.remote-banner {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 10px 14px;
		border-radius: 12px;
		border: 1px solid var(--border-strong);
		background: var(--accent-soft);
		font-size: 12px;
	}
	.remote-banner .btn {
		margin-left: auto;
		padding: 6px 12px;
	}
	.user {
		display: flex;
		align-items: center;
		gap: 10px;
		font-size: 12px;
	}
	main {
		max-width: 1180px;
		margin: 0 auto;
		padding: 28px 24px;
		display: flex;
		flex-direction: column;
		gap: 24px;
	}
	@media (min-width: 1600px) {
		main.wide {
			max-width: 1760px;
		}
	}
	.error {
		color: var(--danger);
		font-size: 13px;
	}
</style>
