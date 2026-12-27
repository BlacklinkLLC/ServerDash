<script>
	import UsersTab from './UsersTab.svelte';
	import RolesTab from './RolesTab.svelte';
	import SsoTab from './SsoTab.svelte';
	import AppearanceTab from './AppearanceTab.svelte';
	import AlertsTab from './AlertsTab.svelte';
	import AuditTab from './AuditTab.svelte';
	import UpdatesTab from './UpdatesTab.svelte';
	import { can } from '../access.svelte.js';

	let { currentUserId, branding, onbrandingchange } = $props();

	const allTabs = [
		{ id: 'users', label: 'Users', need: 'users.manage' },
		{ id: 'roles', label: 'Roles', need: 'users.manage' },
		// Setting it up and approving people are separate permissions.
		{ id: 'sso', label: 'Single sign-on', need: ['sso.manage', 'users.manage'] },
		{ id: 'appearance', label: 'Appearance', need: 'settings.manage' },
		{ id: 'alerts', label: 'Alerts', need: 'alerts.manage' },
		{ id: 'audit', label: 'Audit log', need: 'audit.view' },
		{ id: 'updates', label: 'Updates', need: 'updates.manage' },
	];
	let tabs = $derived(allTabs.filter((t) => can(...[t.need].flat())));
	let chosen = $state(null);
	let tab = $derived(tabs.some((t) => t.id === chosen) ? chosen : tabs[0]?.id);
</script>

<section>
	<h2>Admin</h2>
	<nav class="tabs">
		{#each tabs as t (t.id)}
			<button class:active={tab === t.id} onclick={() => (chosen = t.id)}>{t.label}</button>
		{/each}
	</nav>

	{#if tab === 'users'}
		<UsersTab {currentUserId} />
	{:else if tab === 'roles'}
		<RolesTab />
	{:else if tab === 'sso'}
		<SsoTab {currentUserId} />
	{:else if tab === 'appearance'}
		<AppearanceTab {branding} {onbrandingchange} />
	{:else if tab === 'alerts'}
		<AlertsTab />
	{:else if tab === 'audit'}
		<AuditTab />
	{:else if tab === 'updates'}
		<UpdatesTab />
	{/if}
</section>

<style>
	h2 {
		margin: 0 0 14px;
		font-size: 22px;
	}
	.tabs {
		display: flex;
		gap: 4px;
		margin-bottom: 18px;
		border-bottom: 1px solid var(--border);
		flex-wrap: wrap;
	}
	.tabs button {
		background: none;
		border: none;
		border-bottom: 2px solid transparent;
		padding: 8px 4px;
		margin-right: 18px;
		font-family: var(--font-sans);
		font-size: 12px;
		color: var(--muted);
	}
	.tabs button.active {
		color: var(--accent);
		border-bottom-color: var(--accent);
		font-weight: 500;
	}
</style>
