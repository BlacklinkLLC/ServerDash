<script>
	import { can } from '../access.svelte.js';
	import { ago, describe, results } from '../audit.js';
	import { findTheme } from '../themes.js';
	import Icon from '../Icon.svelte';
	import { attention } from './overview.js';

	let { data, settings, onopen } = $props();

	let items = $derived(attention({ ...data, settings: can('settings.manage') ? settings : null }));
	const icons = { critical: 'AlertOctagon', warning: 'Warning', info: 'Information' };

	// undefined: still loading. null: couldn't be read.
	const show = (part, text) => (part === undefined ? '…' : part === null ? "Couldn't check" : text(part));
	let ways = $derived([data.sso?.oidc?.active && 'OpenID Connect', data.sso?.access?.active && 'Cloudflare Access'].filter(Boolean));
	let cards = $derived(
		[
			{ tab: 'users', icon: 'Users', label: 'Users', need: 'users.manage', value: show(data.users, (u) => `${u.length}`), note: show(data.users, (u) => `${u.filter((x) => x.role === 'admin').length} with the Admin role`) },
			{ tab: 'sso', icon: 'Passkey', label: 'Single sign-on', need: 'sso.manage', value: show(data.sso, () => (ways.length ? 'On' : 'Off')), note: ways.join(' and ') || 'Only passwords are used' },
			{ tab: 'alerts', icon: 'Bell', label: 'Email alerts', need: 'alerts.manage', value: show(data.alerts, (a) => (a.enabled ? 'On' : 'Off')), note: show(data.alerts, (a) => (a.active.length ? `${a.active.length} problem${a.active.length === 1 ? '' : 's'} now` : a.enabled ? 'No problems now' : 'Nobody gets an email')) },
			{ tab: 'updates', icon: 'Download', label: 'Version', need: 'updates.manage', value: show(data.updates, (u) => (!u.enabled || u.error ? 'Unknown' : u.commitsBehind > 0 ? 'Update ready' : 'Up to date')), note: show(data.updates, (u) => (u.enabled ? u.currentCommit || "Couldn't check" : 'Self-update is not set up')) },
			{ tab: 'look', icon: 'Palette', label: 'Default look', need: 'settings.manage', value: findTheme(settings.theme, settings)?.label ?? 'Dark', note: 'People can pick their own' },
			{ tab: 'dashboard', icon: 'Refresh', label: 'Refresh', need: 'settings.manage', value: `${settings.refreshSeconds} s`, note: 'Between updates of open pages' },
		].filter((c) => can(c.need)),
	);
</script>

<div class="stack wide">
	{#if items.length}
		<div class="set-card">
			{#each items as item (item.title)}
				<div class="set-row">
					<span class="tone {item.tone}"><Icon name={icons[item.tone]} size={18} /></span>
					<div class="what">{item.title} <small>{item.text}</small></div>
					<button class="btn subtle" onclick={() => onopen(item.tab)}>{item.action}</button>
				</div>
			{/each}
		</div>
	{/if}

	<div class="cards">
		{#each cards as c (c.tab)}
			<button class="set-card" onclick={() => onopen(c.tab)}>
				<span class="label"><Icon name={c.icon} size={15} /> {c.label}</span>
				<b>{c.value}</b>
				<small>{c.note}</small>
			</button>
		{/each}
	</div>

	{#if can('audit.view')}
		<div class="set-card">
			<header class="head">
				<h3><Icon name="Activity" size={17} /> Recent activity</h3>
				<button class="undo" onclick={() => onopen('audit')}>See all</button>
			</header>
			<ul>
				{#each (data.audit?.entries ?? []).slice(0, 8) as e (e.id)}
					<li>
						<i class="status-dot {{ success: 'good', denied: 'warning', failed: 'critical' }[e.result]}" title={results[e.result]}></i>
						<span class="did"><b>{e.user || 'Someone'}</b> {describe(e.action)}{e.target ? ` (${e.target})` : ''}</span>
						<time class="muted" title={new Date(e.at).toLocaleString()}>{ago(e.at)}</time>
					</li>
				{:else}
					<li class="muted">{show(data.audit, () => 'Nothing yet.')}</li>
				{/each}
			</ul>
		</div>
	{/if}
</div>

<style>
	.tone {
		display: grid;
		color: var(--blue);
	}
	.tone.warning {
		color: var(--warning);
	}
	.tone.critical {
		color: var(--danger);
	}
	.cards {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(max(200px, 30%), 1fr));
		gap: 12px;
	}
	.cards button {
		display: grid;
		gap: 4px;
		padding: 16px;
		color: var(--text);
		text-align: left;
	}
	.cards button:hover {
		border-color: var(--border2);
		background: var(--sur2);
	}
	.label {
		display: flex;
		align-items: center;
		gap: 8px;
		color: var(--muted);
		font-size: 12px;
	}
	.cards b {
		margin-top: 6px;
		font-size: 20px;
		font-weight: 600;
	}
	.cards small {
		color: var(--muted);
		font-size: 12px;
	}
	.head {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}
	ul {
		margin: 0;
		padding: 8px 18px 12px;
		list-style: none;
		font-size: 13px;
	}
	li {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 8px 0;
	}
	li .status-dot {
		flex: none;
	}
	.did {
		flex: 1;
		min-width: 0;
		overflow-wrap: anywhere;
	}
	time {
		font-size: 12px;
		white-space: nowrap;
	}
</style>
