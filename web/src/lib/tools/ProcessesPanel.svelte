<script>
	import { api } from '../api.js';
	import { can } from '../access.svelte.js';
	import { formatBytes } from '../format.js';
	import Icon from '../Icon.svelte';

	let { snapshot = null, refreshSeconds = 5 } = $props();

	let processes = $state([]);
	let loaded = $state(false);
	let sortBy = $state('cpu');
	let filter = $state('');
	let paused = $state(false);
	let open = $state(null); // the pid whose details are showing
	let confirming = $state(null); // { pid, name, signal }
	let flash = $state(null);
	let error = $state(null);

	let matching = $derived.by(() => {
		const q = filter.trim().toLowerCase();
		if (!q) return processes;
		return processes.filter((p) => p.name.toLowerCase().includes(q) || p.command.toLowerCase().includes(q) || String(p.pid) === q || p.user.toLowerCase().includes(q));
	});
	let visible = $derived(matching.slice(0, 200));

	async function load() {
		const asked = sortBy;
		try {
			const list = await api.processes(asked);
			if (asked !== sortBy) return;
			processes = list;
			error = null;
		} catch (e) {
			error = e.message;
		} finally {
			loaded = true;
		}
	}

	$effect(() => {
		sortBy;
		if (paused) return;
		load();
		const timer = setInterval(load, refreshSeconds * 1000);
		return () => clearInterval(timer);
	});

	async function sendSignal() {
		const { pid, name, signal } = confirming;
		confirming = null;
		try {
			await api.signalProcess(pid, signal);
			flash = signal === 'KILL' ? `Killed ${name} (${pid})` : `Asked ${name} (${pid}) to stop`;
			setTimeout(() => (flash = null), 4000);
			load();
		} catch (e) {
			error = e.message;
		}
	}

	function since(ms) {
		if (!ms) return '—';
		const s = (Date.now() - ms) / 1000;
		if (s < 60) return `${Math.floor(s)}s`;
		if (s < 3600) return `${Math.floor(s / 60)}m`;
		if (s < 86400) return `${Math.floor(s / 3600)}h`;
		return `${Math.floor(s / 86400)}d`;
	}

	// Some programs put their whole command line in their name.
	const shortName = (p) => p.name.split(/ (?=[-/])/)[0];
	const level = (percent) => (percent >= 90 ? 'critical' : percent >= 50 ? 'warning' : '');
	// Hidden columns still count in a colspan, and would add empty ones.
	let width = $state(innerWidth);
	let columns = $derived(width > 720 ? 5 : 3);
</script>

<svelte:window bind:innerWidth={width} />

{#snippet meter(value, text)}
	<span class="meter"><span class="figure">{text}</span><span class="track" aria-hidden="true"><span class={level(value)} style="width: {Math.min(100, value)}%"></span></span></span>
{/snippet}

{#if snapshot}
	<div class="stats">
		<div><span class="muted">CPU</span><b>{snapshot.cpuPercent.toFixed(0)}%</b><span class="muted">{snapshot.cpuCores} cores</span></div>
		<div><span class="muted">Memory</span><b>{snapshot.memUsedPercent.toFixed(0)}%</b><span class="muted">{formatBytes(snapshot.memUsedBytes)} of {formatBytes(snapshot.memTotalBytes)}</span></div>
		<div><span class="muted">Load</span><b>{snapshot.loadAvg1.toFixed(2)}</b><span class="muted">{snapshot.loadAvg5.toFixed(2)}, {snapshot.loadAvg15.toFixed(2)} over 5 and 15 min</span></div>
		<div><span class="muted">Processes</span><b>{processes.length || snapshot.processCount}</b><span class="muted">{paused ? 'Paused' : 'Updating live'}</span></div>
	</div>
{/if}

<div class="toolbar">
	<label class="search grow"><Icon name="Search" size={14} /><input aria-label="Filter processes" placeholder="Name, command, user or PID" bind:value={filter} /></label>
	<div class="choices" role="group" aria-label="Sort by">
		<button aria-pressed={sortBy === 'cpu'} onclick={() => (sortBy = 'cpu')}>By CPU</button>
		<button aria-pressed={sortBy === 'mem'} onclick={() => (sortBy = 'mem')}>By memory</button>
	</div>
	<button class="btn subtle" onclick={() => (paused = !paused)}><Icon name={paused ? 'Play' : 'Pause'} size={13} /> {paused ? 'Resume' : 'Pause'}</button>
</div>

{#if error}<p class="error" role="alert">{error}</p>{/if}
{#if flash}<p class="flash" role="status">{flash}</p>{/if}

<div class="sheet">
	<table>
		<thead>
			<tr>
				<th>Process</th>
				<th class="wide-only user">User</th>
				<th class="usage">CPU</th>
				<th class="usage">Memory</th>
				<th class="wide-only age num">Running for</th>
			</tr>
		</thead>
		<tbody>
			{#each visible as p (p.pid)}
				<tr class="process" class:open={open === p.pid} onclick={() => (open = open === p.pid ? null : p.pid)}>
					<td>
						<button class="name" aria-expanded={open === p.pid} onclick={(e) => { e.stopPropagation(); open = open === p.pid ? null : p.pid; }}>
							<Icon name={open === p.pid ? 'ChevronDown' : 'ChevronRight'} size={12} />
							<span class="cut">{shortName(p)}</span>
						</button>
						<span class="sub cut mono">{p.command || p.name}</span>
					</td>
					<td class="wide-only muted cut">{p.user || '—'}</td>
					<td>{@render meter(p.cpu, `${p.cpu.toFixed(1)}%`)}</td>
					<td>{@render meter(p.mem, formatBytes(p.rss))}</td>
					<td class="wide-only num muted">{since(p.startedMs)}</td>
				</tr>
				{#if open === p.pid}
					<tr class="details">
						<td colspan={columns}>
							<code>{p.command || p.name}</code>
							<div class="facts">
								<span><span class="muted">PID</span> {p.pid}</span>
								<span><span class="muted">User</span> {p.user || '—'}</span>
								<span><span class="muted">Threads</span> {p.threads}</span>
								<span><span class="muted">Memory</span> {p.mem.toFixed(1)}%</span>
								<span><span class="muted">Started</span> {p.startedMs ? new Date(p.startedMs).toLocaleString() : '—'}</span>
								{#if can('server.signal')}
									<span class="row-actions">
										<button class="btn subtle small" onclick={() => (confirming = { pid: p.pid, name: shortName(p), signal: 'TERM' })}><Icon name="StopCircle" size={13} /> Stop</button>
										<button class="btn danger small" onclick={() => (confirming = { pid: p.pid, name: shortName(p), signal: 'KILL' })}><Icon name="AlertOctagon" size={13} /> Kill</button>
									</span>
								{/if}
							</div>
						</td>
					</tr>
				{/if}
			{:else}
				<tr><td colspan={columns} class="none">{loaded ? 'No process matches.' : 'Loading…'}</td></tr>
			{/each}
		</tbody>
	</table>
</div>
{#if matching.length > visible.length}<p class="muted more">Showing the first {visible.length} of {matching.length}. Filter to find the rest.</p>{/if}

{#if confirming}
	<div class="modal-backdrop" role="presentation" onclick={() => (confirming = null)}>
		<div class="modal panel" role="dialog" aria-modal="true" aria-labelledby="signal-title" tabindex="-1" onclick={(e) => e.stopPropagation()} onkeydown={(e) => e.key === 'Escape' && (confirming = null)}>
			<h3 id="signal-title">{confirming.signal === 'KILL' ? 'Kill' : 'Stop'} {confirming.name}?</h3>
			<p class="muted">
				{confirming.signal === 'KILL'
					? 'It ends at once, without a chance to save its work.'
					: 'It is asked to finish and exit. Some programs take a moment, or ignore it.'}
				PID {confirming.pid}.
			</p>
			<div class="modal-actions">
				<button class="btn subtle" onclick={() => (confirming = null)}>Cancel</button>
				<button class="btn danger" onclick={sendSignal}>{confirming.signal === 'KILL' ? 'Kill process' : 'Stop process'}</button>
			</div>
		</div>
	</div>
{/if}

<style>
	.stats {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		margin-bottom: 16px;
		border: 1px solid var(--border);
		border-radius: 14px;
		background: var(--surface);
	}
	.stats > div {
		display: grid;
		gap: 3px;
		padding: 14px 18px;
		font-size: 12px;
	}
	.stats > div + div {
		border-left: 1px solid var(--border);
	}
	.stats b {
		font-family: var(--font-number);
		font-size: 22px;
		font-variant-numeric: tabular-nums;
	}
	.user {
		width: 14%;
	}
	.usage {
		width: 15%;
	}
	.age {
		width: 110px;
	}
	.process {
		cursor: pointer;
	}
	.name {
		display: flex;
		align-items: center;
		gap: 7px;
		max-width: 100%;
		padding: 0;
		border: 0;
		background: none;
		color: var(--text);
		font-size: 13px;
		font-weight: 500;
	}
	.sub {
		margin-left: 19px;
	}
	.meter {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.figure {
		min-width: 58px;
		font-variant-numeric: tabular-nums;
	}
	.track {
		flex: 1;
		height: 4px;
		border-radius: 2px;
		background: var(--border);
		overflow: hidden;
	}
	.track span {
		display: block;
		height: 100%;
		border-radius: 2px;
		background: var(--blue);
	}
	.track .warning {
		background: var(--warning);
	}
	.track .critical {
		background: var(--danger);
	}
	.open > td,
	.details > td {
		background: var(--sur2);
	}
	.details > td {
		border-top: 0 !important;
		padding: 0 14px 14px 33px !important;
	}
	.details code {
		display: block;
		max-height: 130px;
		overflow: auto;
		padding: 10px 12px;
		border-radius: 8px;
		background: var(--bg);
		font-size: 12px;
		line-height: 1.5;
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}
	.facts {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px 22px;
		margin-top: 12px;
	}
	.facts .row-actions {
		margin-left: auto;
	}
	.more {
		margin: 10px 2px 0;
		font-size: 12px;
	}
	@media (max-width: 720px) {
		.stats {
			grid-template-columns: 1fr 1fr;
		}
		.stats > div:nth-child(3) {
			border-left: 0;
		}
		.stats > div:nth-child(n + 3) {
			border-top: 1px solid var(--border);
		}
		.usage {
			width: 88px;
		}
		.figure {
			white-space: nowrap;
		}
		.track {
			display: none;
		}
		.details > td {
			padding-left: 11px !important;
		}
	}
</style>
