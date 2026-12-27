<script>
	import { onDestroy } from 'svelte';
	import { api } from '../api.js';
	import Icon from '../Icon.svelte';

	// unit = '' shows the whole system journal.
	let { unit = '' } = $props();

	const priorities = [
		{ v: '', label: 'All levels' },
		{ v: '3', label: 'Errors & worse' },
		{ v: '4', label: 'Warnings & worse' },
		{ v: '6', label: 'Info & worse' },
	];
	const levelName = ['emerg', 'alert', 'crit', 'err', 'warn', 'notice', 'info', 'debug'];

	let entries = $state([]);
	let priority = $state('');
	let grep = $state('');
	let lines = $state(300);
	let follow = $state(true);
	let error = $state(null);
	let loading = $state(false);
	let box = $state(null);

	async function load() {
		loading = true;
		try {
			entries = await api.journal({ unit, priority, grep, lines });
			error = null;
			if (follow && box) requestAnimationFrame(() => (box.scrollTop = box.scrollHeight));
		} catch (e) {
			error = e.message;
		} finally {
			loading = false;
		}
	}

	let timer;
	$effect(() => {
		unit;
		priority;
		lines;
		load();
		clearInterval(timer);
		if (follow) timer = setInterval(load, 5000);
		return () => clearInterval(timer);
	});
	onDestroy(() => clearInterval(timer));

	function onSearch(e) {
		e.preventDefault();
		load();
	}

	function download() {
		const text = entries.map((e) => `${e.time} ${e.unit} [${levelName[e.priority] ?? e.priority}] ${e.message}`).join('\n');
		const a = document.createElement('a');
		a.href = URL.createObjectURL(new Blob([text], { type: 'text/plain' }));
		a.download = `${unit || 'system'}-journal.log`;
		a.click();
		URL.revokeObjectURL(a.href);
	}

	function time(t) {
		return t ? new Date(t).toLocaleString([], { month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit' }) : '';
	}
</script>

<form class="toolbar" onsubmit={onSearch}>
	<label class="search grow"><Icon name="Search" size={14} /><input aria-label="Search messages" placeholder="Search messages, then press Enter" title="Regular expressions work too" bind:value={grep} /></label>
	<select aria-label="Level" bind:value={priority}>
		{#each priorities as p (p.v)}<option value={p.v}>{p.label}</option>{/each}
	</select>
	<select aria-label="How many" bind:value={lines}>
		{#each [100, 300, 1000, 2000] as n (n)}<option value={n}>Last {n}</option>{/each}
	</select>
	<button class="btn subtle" type="button" aria-pressed={follow} onclick={() => (follow = !follow)}><Icon name={follow ? 'Pause' : 'Play'} size={13} /> {follow ? 'Pause' : 'Follow'}</button>
	<button class="btn subtle" type="button" onclick={download} disabled={!entries.length}><Icon name="Download" size={13} /> Save</button>
</form>

{#if error}<p class="error" role="alert">{error}</p>{/if}

<div class="log" class:one={unit} bind:this={box}>
	{#each entries as e, i (i)}
		<div class="line p{e.priority}">
			<span class="t">{time(e.time)}</span>
			{#if !unit}<span class="u" title={e.unit}>{e.unit}</span>{/if}
			<span class="m">{#if e.priority <= 4}<span class="lvl">{levelName[e.priority]}</span>{/if}{e.message}</span>
		</div>
	{:else}
		<div class="empty">{loading ? 'Loading…' : 'No log entries match.'}</div>
	{/each}
</div>

<style>
	.log {
		height: max(360px, calc(100vh - 290px));
		overflow: auto;
		padding: 8px 0;
		border: 1px solid var(--border);
		border-radius: 14px;
		background: var(--surface);
		font-family: var(--font-mono);
		font-size: 12px;
		line-height: 1.6;
	}
	.log.one {
		height: 60vh;
	}
	.line {
		display: grid;
		grid-template-columns: 158px 170px minmax(0, 1fr);
		gap: 14px;
		padding: 2px 14px;
		border-left: 3px solid transparent;
	}
	.one .line {
		grid-template-columns: 158px minmax(0, 1fr);
	}
	.line:hover {
		background: var(--sur2);
	}
	.t {
		color: var(--muted);
		white-space: nowrap;
	}
	.u {
		color: var(--blue);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.m {
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}
	.lvl {
		margin-right: 8px;
		font-weight: 600;
	}
	.p0,
	.p1,
	.p2,
	.p3 {
		border-left-color: var(--danger);
	}
	:is(.p0, .p1, .p2, .p3) .m {
		color: var(--danger);
	}
	.p4 {
		border-left-color: var(--warning);
	}
	.p4 .lvl {
		color: var(--warning);
	}
	.empty {
		padding: 34px;
		text-align: center;
		color: var(--muted);
	}
	@media (max-width: 720px) {
		.line,
		.one .line {
			display: flex;
			flex-wrap: wrap;
			gap: 0 10px;
			padding: 6px 12px;
		}
		.u {
			flex: 1;
		}
		.m {
			flex-basis: 100%;
		}
	}
</style>
