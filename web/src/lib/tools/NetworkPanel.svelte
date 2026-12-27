<script>
	import { api } from '../api.js';
	import { formatBytes, formatRate } from '../format.js';
	import Icon from '../Icon.svelte';
	import { isIPv4, isVirtual, trafficRates } from './data.js';

	let { refreshSeconds = 5 } = $props();

	let interfaces = $state([]);
	let rates = $state({});
	let loaded = $state(false);
	let error = $state(null);
	let last = null; // { at, list }

	let main = $derived(interfaces.filter((i) => !isVirtual(i.name)));
	let virtual = $derived(interfaces.filter((i) => isVirtual(i.name)));

	async function load() {
		try {
			const list = await api.interfaces();
			const at = Date.now();
			if (last) rates = trafficRates(last.list, list, (at - last.at) / 1000);
			last = { at, list };
			interfaces = list;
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

	const first = (i) => (i.addresses ?? []).find(isIPv4) ?? i.addresses?.[0];
</script>

{#if error}<p class="error" role="alert">{error}</p>{/if}

<div class="cards">
	{#each main as i (i.name)}
		<article class="panel">
			<header>
				<h4 class="cut" title={i.name}>{i.name}</h4>
				<span class="state"><span class="status-dot {i.up ? 'good' : ''}"></span> {i.up ? 'Up' : 'Down'}</span>
			</header>
			<p class="address" class:mono={first(i)} class:muted={!first(i)}>{first(i) ?? 'No address'}</p>
			<div class="traffic">
				{#each [['ArrowDown', 'Received', i.rxBytes, rates[i.name]?.rx], ['ArrowUp', 'Sent', i.txBytes, rates[i.name]?.tx]] as [icon, label, total, rate] (label)}
					<div>
						<span class="state muted"><Icon name={icon} size={13} /> {label}</span>
						<b>{rate === undefined ? '…' : formatRate(rate)}</b>
						<span class="muted">{formatBytes(total)} in total</span>
					</div>
				{/each}
			</div>
			{#if i.rxErrors || i.txErrors}<p class="errors">{i.rxErrors} errors receiving, {i.txErrors} sending</p>{/if}
			<dl>
				{#each (i.addresses ?? []).filter((a) => a !== first(i)) as a (a)}<dt>Also</dt><dd class="mono">{a}</dd>{/each}
				{#if i.mac}<dt>MAC</dt><dd class="mono">{i.mac}</dd>{/if}
				<dt>MTU</dt><dd class="mono">{i.mtu}</dd>
			</dl>
		</article>
	{:else}
		{#if !virtual.length}<p class="muted">{loaded ? 'No network interfaces found.' : 'Loading…'}</p>{/if}
	{/each}
</div>

{#if virtual.length}
	<h4 class="group">Container and virtual networks <span class="muted">{virtual.length}</span></h4>
	<div class="sheet">
		<table>
			<thead>
				<tr><th>Name</th><th>Address</th><th class="wide-only num">Received</th><th class="wide-only num">Sent</th><th class="up">State</th></tr>
			</thead>
			<tbody>
				{#each virtual as i (i.name)}
					<tr>
						<td class="mono cut" title={i.name}>{i.name}</td>
						<td class="mono cut" title={i.addresses?.join(', ')}>{first(i) ?? '—'}</td>
						<td class="wide-only num">{formatBytes(i.rxBytes)}</td>
						<td class="wide-only num">{formatBytes(i.txBytes)}</td>
						<td><span class="state"><span class="status-dot {i.up ? 'good' : ''}"></span> {i.up ? 'Up' : 'Down'}</span></td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
{/if}

<style>
	.cards {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 320px), 1fr));
		gap: 14px;
	}
	header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 12px;
	}
	h4 {
		margin: 0;
		font-family: var(--font-sans);
		font-size: 14px;
	}
	.address {
		margin: 6px 0 16px;
		font-size: 17px !important;
		overflow-wrap: anywhere;
	}
	.traffic {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 12px;
	}
	.traffic > div {
		display: grid;
		gap: 3px;
		font-size: 12px;
	}
	.traffic b {
		font-size: 16px;
		font-variant-numeric: tabular-nums;
	}
	.errors {
		margin: 12px 0 0;
		color: var(--warning);
		font-size: 12px;
	}
	dl {
		display: grid;
		grid-template-columns: auto 1fr;
		gap: 6px 14px;
		margin: 16px 0 0;
		padding-top: 14px;
		border-top: 1px solid var(--border);
		font-size: 12px;
	}
	dt {
		color: var(--muted);
	}
	dd {
		margin: 0;
		text-align: right;
		overflow-wrap: anywhere;
	}
	.group {
		margin: 26px 0 12px;
	}
	.up {
		width: 90px;
	}
</style>
