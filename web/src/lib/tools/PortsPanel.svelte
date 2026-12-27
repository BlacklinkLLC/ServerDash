<script>
	import { api } from '../api.js';
	import Icon from '../Icon.svelte';
	import { groupPorts } from './data.js';

	let { refreshSeconds = 5 } = $props();

	let ports = $state([]);
	let loaded = $state(false);
	let error = $state(null);
	let filter = $state('');
	let show = $state('every');

	let rows = $derived(groupPorts(ports));
	let choices = $derived([
		['every', 'All', rows.length],
		['open', 'Open to the network', rows.filter((r) => r.reach !== 'local').length],
		['local', 'This server only', rows.filter((r) => r.reach === 'local').length],
	]);
	let visible = $derived.by(() => {
		const q = filter.trim().toLowerCase();
		return rows.filter(
			(r) =>
				(show === 'every' || (show === 'local') === (r.reach === 'local')) &&
				(!q || String(r.port).includes(q) || (r.process ?? '').toLowerCase().includes(q) || r.addresses.some((a) => a.includes(q))),
		);
	});

	async function load() {
		try {
			ports = await api.ports();
			error = null;
		} catch (e) {
			error = e.message;
		} finally {
			loaded = true;
		}
	}
	$effect(() => {
		load();
		const timer = setInterval(load, refreshSeconds * 1000);
		return () => clearInterval(timer);
	});
	// Hidden columns still count in a colspan, and would add empty ones.
	let width = $state(innerWidth);
	let columns = $derived(width > 720 ? 4 : 3);
</script>

<svelte:window bind:innerWidth={width} />

<div class="toolbar">
	<label class="search grow"><Icon name="Search" size={14} /><input aria-label="Filter ports" placeholder="Port, process or address" bind:value={filter} /></label>
	<div class="choices" role="group" aria-label="Show">
		{#each choices as [id, label, n] (id)}
			<button aria-pressed={show === id} onclick={() => (show = id)}>{label} <b>{n}</b></button>
		{/each}
	</div>
</div>

{#if error}<p class="error" role="alert">{error}</p>{/if}

<div class="sheet">
	<table>
		<thead>
			<tr><th class="port">Port</th><th>Process</th><th>Open to</th><th class="wide-only pid num">PID</th></tr>
		</thead>
		<tbody>
			{#each visible as r (r.key)}
				<tr>
					<td><b class="number">{r.port}</b> <span class="muted">{r.protocol.toUpperCase()}</span></td>
					<td class="cut">{#if r.process}{r.process}{:else}<span class="muted">Unknown</span>{/if}</td>
					<td>
						<span class="state"><Icon name={r.reach === 'local' ? 'Lock' : 'Globe'} size={13} /> {r.reach === 'all' ? 'Every address' : r.reach === 'local' ? 'This server only' : 'Some addresses'}</span>
						{#if r.reach !== 'all'}<span class="sub mono cut" title={r.addresses.join(', ')}>{r.addresses.join(', ')}</span>{/if}
					</td>
					<td class="wide-only num muted">{r.pid || '—'}</td>
				</tr>
			{:else}
				<tr><td colspan={columns} class="none">{loaded ? 'No ports match.' : 'Loading…'}</td></tr>
			{/each}
		</tbody>
	</table>
</div>
<p class="muted foot">A firewall can still block a port that's open here.</p>

<style>
	.port {
		width: 150px;
	}
	.pid {
		width: 110px;
	}
	.number {
		font-size: 15px;
		font-variant-numeric: tabular-nums;
	}
	.foot {
		margin: 10px 2px 0;
		font-size: 12px;
	}
	@media (max-width: 720px) {
		.port {
			width: 104px;
		}
	}
</style>
