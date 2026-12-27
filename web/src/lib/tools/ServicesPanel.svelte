<script>
	import { api } from '../api.js';
	import Icon from '../Icon.svelte';
	import { serviceState } from './data.js';
	import JournalViewer from './JournalViewer.svelte';
	import { can } from '../access.svelte.js';

	let units = $state([]);
	let loading = $state(true);
	let error = $state(null);
	let flash = $state(null);
	let filter = $state('');
	let show = $state('loaded'); // 'loaded' | 'running' | 'failed' | 'all'
	let pending = $state(new Set());
	let logsFor = $state(null);
	let confirming = $state(null); // { name, action }
	const done = { start: 'Started', stop: 'Stopped', restart: 'Restarted', enable: 'Will now start at boot:', disable: 'Will no longer start at boot:' };

	async function load() {
		try {
			units = await api.services();
			error = null;
		} catch (e) {
			error = e.message;
		} finally {
			loading = false;
		}
	}
	load();

	let counts = $derived({
		running: units.filter((u) => u.sub === 'running').length,
		failed: units.filter((u) => u.active === 'failed').length,
		loaded: units.filter((u) => u.load === 'loaded').length,
	});

	let choices = $derived([
		['loaded', 'Loaded', counts.loaded],
		['running', 'Running', counts.running],
		['failed', 'Failed', counts.failed],
		['all', 'All installed', units.length],
	]);

	let visible = $derived.by(() => {
		const q = filter.trim().toLowerCase();
		const list = units.filter((u) => {
			if (show === 'loaded' && u.load !== 'loaded') return false;
			if (show === 'running' && u.sub !== 'running') return false;
			if (show === 'failed' && u.active !== 'failed') return false;
			return !q || u.name.toLowerCase().includes(q) || u.description.toLowerCase().includes(q);
		});
		// Failed ones first: they're usually why someone is here.
		return list.sort((a, b) => (b.active === 'failed') - (a.active === 'failed'));
	});

	// Stopping/disabling can take a host service offline, so those ask first.
	function request(name, action) {
		if (action === 'stop' || action === 'disable') confirming = { name, action };
		else act(name, action);
	}

	async function act(name, action) {
		confirming = null;
		pending = new Set([...pending, name]);
		try {
			await api.serviceAction(name, action);
			flash = `${done[action]} ${name}`;
			setTimeout(() => (flash = null), 4000);
			await load();
		} catch (e) {
			error = e.message;
		} finally {
			pending = new Set([...pending].filter((p) => p !== name));
		}
	}
	// Hidden columns still count in a colspan, and would add empty ones.
	let width = $state(innerWidth);
	let columns = $derived(width > 720 ? 4 : 2);
</script>

<svelte:window bind:innerWidth={width} />

<div class="toolbar">
	<label class="search grow"><Icon name="Search" size={14} /><input aria-label="Filter services" placeholder="Name or description" bind:value={filter} /></label>
	<div class="choices" role="group" aria-label="Show">
		{#each choices as [id, label, n] (id)}
			<button aria-pressed={show === id} onclick={() => (show = id)}>
				{#if id === 'failed' && n}<span class="status-dot critical"></span>{/if}{label} {#if !loading}<b>{n}</b>{/if}
			</button>
		{/each}
	</div>
	<button class="btn subtle icon-only" title="Refresh" aria-label="Refresh" onclick={load}><Icon name="Refresh" size={14} /></button>
</div>

{#if error}<p class="error" role="alert">{error}</p>{/if}
{#if flash}<p class="flash" role="status">{flash}</p>{/if}

<div class="sheet">
	<table>
		<thead>
			<tr><th>Service</th><th class="state-col">State</th><th class="wide-only boot">Starts at boot</th><th class="wide-only act"></th></tr>
		</thead>
		<tbody>
			{#each visible as u (u.name)}
				{@const state = serviceState(u)}
				{@const busy = pending.has(u.name)}
				<tr>
					<td>
						<span class="title cut" title={u.name}>{u.name.replace(/\.service$/, '')}</span>
						{#if u.description}<span class="sub cut" title={u.description}>{u.description}</span>{/if}
						<div class="narrow-only">{@render actions(u, busy)}</div>
					</td>
					<td><span class="state" title={`${u.active} (${u.sub})`}><span class="status-dot {state.dot}"></span> {state.label}</span></td>
					<td class="wide-only muted">{@render boot(u, busy)}</td>
					<td class="wide-only">{@render actions(u, busy)}</td>
				</tr>
			{:else}
				<tr><td colspan={columns} class="none">{loading ? 'Loading…' : 'No services match.'}</td></tr>
			{/each}
		</tbody>
	</table>
</div>

{#snippet boot(u, busy)}
	{#if can('services.control') && (u.enabled === 'enabled' || u.enabled === 'disabled')}
		<button
			class="switch"
			role="switch"
			aria-checked={u.enabled === 'enabled'}
			aria-label={`Start ${u.name} at boot`}
			disabled={busy}
			onclick={() => request(u.name, u.enabled === 'enabled' ? 'disable' : 'enable')}
		><span></span></button>
	{:else}
		{{ enabled: 'Yes', disabled: 'No' }[u.enabled] ?? (u.enabled || '—')}
	{/if}
{/snippet}

{#snippet actions(u, busy)}
	<div class="row-actions">
		{#if can('services.control')}
			<span class="narrow-only at-boot muted">At boot {@render boot(u, busy)}</span>
			{#if u.active === 'active'}
				<button class="btn subtle small" disabled={busy} onclick={() => request(u.name, 'restart')}><Icon name="Refresh" size={13} /> Restart</button>
				<button class="btn subtle small" disabled={busy} onclick={() => request(u.name, 'stop')}><Icon name="StopCircle" size={13} /> Stop</button>
			{:else}
				<button class="btn subtle small" disabled={busy} onclick={() => request(u.name, 'start')}><Icon name="Play" size={13} /> Start</button>
			{/if}
		{/if}
		{#if can('server.logs')}
			<button class="btn subtle small" onclick={() => (logsFor = u.name)}><Icon name="Document" size={13} /> Logs</button>
		{/if}
	</div>
{/snippet}

{#if logsFor}
	<div class="modal-backdrop" role="presentation" onclick={() => (logsFor = null)}>
		<div class="modal wide panel" role="dialog" aria-modal="true" aria-label={`Logs for ${logsFor}`} tabindex="-1" onclick={(e) => e.stopPropagation()} onkeydown={(e) => e.key === 'Escape' && (logsFor = null)}>
			<div class="modal-head">
				<h3><Icon name="Document" size={16} /> {logsFor}</h3>
				<button class="btn subtle" onclick={() => (logsFor = null)}>Close</button>
			</div>
			<JournalViewer unit={logsFor} />
		</div>
	</div>
{/if}

{#if confirming}
	<div class="modal-backdrop" role="presentation" onclick={() => (confirming = null)}>
		<div class="modal panel" role="dialog" aria-modal="true" aria-labelledby="service-title" tabindex="-1" onclick={(e) => e.stopPropagation()} onkeydown={(e) => e.key === 'Escape' && (confirming = null)}>
			<h3 id="service-title">{confirming.action === 'stop' ? 'Stop' : 'Disable'} {confirming.name}?</h3>
			<p class="muted">
				{confirming.action === 'stop'
					? 'Anything depending on this service will stop working until it is started again.'
					: 'It will no longer start automatically when the server boots.'}
			</p>
			<div class="modal-actions">
				<button class="btn subtle" onclick={() => (confirming = null)}>Cancel</button>
				<button class="btn danger" onclick={() => act(confirming.name, confirming.action)}>
					{confirming.action === 'stop' ? 'Stop service' : 'Disable service'}
				</button>
			</div>
		</div>
	</div>
{/if}

<style>
	.state-col {
		width: 120px;
	}
	.boot {
		width: 130px;
	}
	.act {
		width: 230px;
	}
	.switch {
		width: 34px;
		height: 20px;
		padding: 2px;
		border: 0;
		border-radius: 10px;
		background: var(--border2);
		vertical-align: middle;
		transition: background 0.15s ease;
	}
	.switch span {
		display: block;
		width: 16px;
		height: 16px;
		border-radius: 50%;
		background: var(--muted-strong);
		transition: translate 0.15s ease;
	}
	.switch[aria-checked='true'] {
		background: var(--success);
	}
	.switch[aria-checked='true'] span {
		translate: 14px 0;
		background: #fff;
	}
	.switch:disabled {
		opacity: 0.5;
	}
	@media (max-width: 720px) {
		.at-boot {
			margin-right: 6px;
			font-size: 12px;
		}
		.state-col {
			width: 100px;
		}
		td .row-actions {
			justify-content: flex-start;
			align-items: center;
			margin-top: 9px;
		}
	}
</style>
