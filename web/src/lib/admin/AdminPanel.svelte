<script module>
	import { api } from '../api.js';
	// Asks the git remote, so once per page load is enough.
	let updateCheck;
	const checkUpdates = () => (updateCheck ??= api.updateStatus().catch(() => ((updateCheck = undefined), null)));
</script>

<script>
	import SideMenu from '../SideMenu.svelte';
	import OverviewTab from './OverviewTab.svelte';
	import UsersTab from './UsersTab.svelte';
	import RolesTab from './RolesTab.svelte';
	import SsoTab from './SsoTab.svelte';
	import BrandingTab from './BrandingTab.svelte';
	import LookTab from './LookTab.svelte';
	import DashboardTab from './DashboardTab.svelte';
	import AlertsTab from './AlertsTab.svelte';
	import AuditTab from './AuditTab.svelte';
	import UpdatesTab from './UpdatesTab.svelte';
	import { can } from '../access.svelte.js';

	// settings: the server's own, without anyone's personal choices in them.
	let { user, settings, preferences, section, onsection, onsettings } = $props();

	const groups = [
		{ name: 'Admin', items: [{ id: 'overview', label: 'Overview', icon: 'Home', about: 'What needs you, and how this server is set up.' }] },
		{
			name: 'People',
			items: [
				{ id: 'users', label: 'Users', icon: 'Users', need: ['users.manage'], about: 'Who can sign in, and what role they have.' },
				{ id: 'roles', label: 'Roles', icon: 'UsersConfigure', need: ['users.manage'], about: 'What each role lets people do.' },
				// Setting it up and approving people are separate permissions.
				{ id: 'sso', label: 'Single sign-on', icon: 'Passkey', need: ['sso.manage', 'users.manage'], about: 'Let people sign in with an account they already have.' },
			],
		},
		{
			name: 'Look',
			items: [
				{ id: 'branding', label: 'Branding', icon: 'Flag', need: ['settings.manage'], about: 'The name, logo and sign-in page everyone sees.' },
				{ id: 'look', label: 'Default look', icon: 'Palette', need: ['settings.manage'], about: 'How the app looks for everyone who has not picked their own.' },
				{ id: 'dashboard', label: 'Dashboard', icon: 'Grid', need: ['settings.manage'], about: 'What the dashboard shows, unless someone has arranged their own.' },
			],
		},
		{
			name: 'System',
			items: [
				{ id: 'alerts', label: 'Alerts', icon: 'Bell', need: ['alerts.manage'], about: "Get an email when something goes wrong, and another when it's fixed." },
				{ id: 'audit', label: 'Audit log', icon: 'Fingerprint', need: ['audit.view'], about: 'Who did what, and when.' },
				{ id: 'updates', label: 'Updates', icon: 'Download', need: ['updates.manage'], about: 'Get the latest version of ServerDash.' },
			],
		},
	];

	let data = $state({});
	function load() {
		const parts = {
			users: ['users.manage', api.users],
			identities: ['users.manage', api.identities],
			sso: ['sso.manage', api.sso],
			alerts: ['alerts.manage', api.alerts],
			audit: ['audit.view', () => api.audit({})],
			updates: ['updates.manage', checkUpdates],
		};
		// Each one shows up when it's ready; a slow or failed one holds up nothing.
		for (const [name, [need, get]] of Object.entries(parts)) {
			if (can(need)) {
				get()
					.then((d) => (data[name] = d))
					.catch(() => (data[name] = null));
			}
		}
	}

	let waiting = $derived((data.identities ?? []).filter((i) => !i.userId).length);
	let shown = $derived(
		groups
			.map((g) => ({ ...g, items: g.items.filter((t) => !t.need || can(...t.need)).map((t) => (t.id === 'sso' && waiting ? { ...t, badge: waiting } : t)) }))
			.filter((g) => g.items.length),
	);
	let tab = $derived(shown.some((g) => g.items.some((t) => t.id === section)) ? section : 'overview');
	// Back on the overview, show what has changed in the meantime.
	$effect(() => {
		if (tab === 'overview') load();
	});
	if (can('users.manage')) {
		api.identities()
			.then((d) => (data.identities = d))
			.catch(() => {});
	}
</script>

<SideMenu label="Admin settings" groups={shown} current={tab} onchoose={onsection}>
	{#if tab === 'overview'}
		<OverviewTab {data} {settings} onopen={onsection} />
	{:else if tab === 'users'}
		<UsersTab currentUserId={user.id} />
	{:else if tab === 'roles'}
		<RolesTab />
	{:else if tab === 'sso'}
		<SsoTab currentUserId={user.id} onpeople={(list) => (data.identities = list)} />
	{:else if tab === 'branding'}
		<BrandingTab {settings} {onsettings} />
	{:else if tab === 'look'}
		<LookTab {settings} {preferences} {onsettings} />
	{:else if tab === 'dashboard'}
		<DashboardTab {settings} {preferences} {onsettings} />
	{:else if tab === 'alerts'}
		<AlertsTab />
	{:else if tab === 'audit'}
		<AuditTab />
	{:else if tab === 'updates'}
		<UpdatesTab />
	{/if}
</SideMenu>
