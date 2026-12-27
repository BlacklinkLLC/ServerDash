<script>
	import Choices from './Choices.svelte';
	import Icon from '../Icon.svelte';
	import { editableWidgets } from '../preferences.js';
	import { refreshRates, widths } from './options.js';

	// See LookEditor: with defaults, value holds only one person's own choices.
	let { value = $bindable(), defaults = null, catalog = [] } = $props();

	let shown = $derived({ ...defaults, ...value });
	let widgets = $derived(editableWidgets({ widgetCatalog: catalog, widgetLayout: shown.widgetLayout }));
	let labels = $derived(Object.fromEntries(catalog.map((c) => [c.id, c.label])));

	const set = (changes) => (value = { ...value, ...changes });
	const reset = (...keys) => set(Object.fromEntries(keys.map((k) => [k, undefined])));
	const own = (...keys) => defaults && keys.some((k) => value[k] !== undefined);

	const change = (i, changes) => set({ widgetLayout: widgets.map((w, j) => (i === j ? { ...w, ...changes } : w)) });
	function move(from, to) {
		if (to < 0 || to >= widgets.length || from === to) return;
		const next = [...widgets];
		next.splice(to, 0, ...next.splice(from, 1));
		set({ widgetLayout: next });
	}

	let dragging = $state(null);
	function dragOver(e, i) {
		if (dragging === null) return;
		e.preventDefault();
		move(dragging, i);
		dragging = i;
	}
</script>

{#snippet undo(keys)}
	{#if own(...keys)}<button type="button" class="undo" onclick={() => reset(...keys)}>Use server default</button>{/if}
{/snippet}

<div class="set-card">
	<div class="set-row">
		<div class="what">
			Refresh
			{#if shown.refreshSeconds < 2}
				<small class="warn-text">This fast, every open dashboard keeps the server's CPU busy. 5 seconds is enough for most.</small>
			{:else}
				<small>How often open pages ask the server for new numbers.</small>
			{/if}
		</div>
		<div class="control">
			{@render undo(['refreshSeconds'])}
			<Choices label="Refresh" options={refreshRates} value={shown.refreshSeconds} onpick={(refreshSeconds) => set({ refreshSeconds })} />
			<label class="unit"><input type="number" aria-label="Refresh every, in seconds" min="0.1" max="300" step="any" value={shown.refreshSeconds} onchange={(e) => set({ refreshSeconds: Number(e.currentTarget.value) })} /> seconds</label>
		</div>
	</div>
	<div class="set-row">
		<div class="what">Warning colors <small>Gauges and bars turn yellow, then red, at these levels.</small></div>
		<div class="control">
			{@render undo(['warnThreshold', 'critThreshold'])}
			<!-- Always saved together, since one has to stay below the other. -->
			<label class="unit"><i class="status-dot warning"></i><input type="number" aria-label="Yellow at, in percent" min="1" max="99" value={shown.warnThreshold} onchange={(e) => set({ warnThreshold: Number(e.currentTarget.value), critThreshold: shown.critThreshold })} /> %</label>
			<label class="unit"><i class="status-dot critical"></i><input type="number" aria-label="Red at, in percent" min="2" max="100" value={shown.critThreshold} onchange={(e) => set({ critThreshold: Number(e.currentTarget.value), warnThreshold: shown.warnThreshold })} /> %</label>
		</div>
	</div>
	<label class="set-row">
		<span class="what">Server overview <small>The widgets below: CPU, memory, disks and so on.</small></span>
		<span class="control">{@render undo(['showSystem'])}<input type="checkbox" class="switch" checked={shown.showSystem} onchange={(e) => set({ showSystem: e.currentTarget.checked })} /></span>
	</label>
	<label class="set-row">
		<span class="what">Container list <small>All containers, under the widgets.</small></span>
		<span class="control">{@render undo(['showContainers'])}<input type="checkbox" class="switch" checked={shown.showContainers} onchange={(e) => set({ showContainers: e.currentTarget.checked })} /></span>
	</label>
</div>

<div class="set-card" class:off={!shown.showSystem}>
	<header class="head">
		<div>
			<h3><Icon name="Grid" size={17} /> Widgets</h3>
			<p class="muted">Drag them into order, or use the arrows.</p>
		</div>
		{@render undo(['widgetLayout'])}
	</header>
	<ul class="pad">
		{#each widgets as w, i (w.id)}
			<li
				class:hidden={!w.enabled}
				class:dragging={dragging === i}
				draggable="true"
				ondragstart={(e) => {
					dragging = i;
					e.dataTransfer.effectAllowed = 'move';
				}}
				ondragover={(e) => dragOver(e, i)}
				ondrop={(e) => e.preventDefault()}
				ondragend={() => (dragging = null)}
			>
				<span class="grip"><Icon name="DragHandle" size={14} /></span>
				<label class="name"><input type="checkbox" class="switch" checked={w.enabled} onchange={(e) => change(i, { enabled: e.currentTarget.checked })} /> <span>{labels[w.id] ?? w.id}</span></label>
				<Choices label="Width of {labels[w.id] ?? w.id}" options={widths} value={w.width} onpick={(width) => change(i, { width })} />
				<span class="arrows">
					<button type="button" class="btn subtle small" disabled={i === 0} aria-label="Move {labels[w.id] ?? w.id} up" onclick={() => move(i, i - 1)}>↑</button>
					<button type="button" class="btn subtle small" disabled={i === widgets.length - 1} aria-label="Move {labels[w.id] ?? w.id} down" onclick={() => move(i, i + 1)}>↓</button>
				</span>
			</li>
		{/each}
	</ul>
</div>

<style>
	.head {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 12px;
	}
	.off {
		opacity: 0.55;
	}
	.unit {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		font-size: 12px;
		color: var(--muted);
	}
	ul {
		display: grid;
		gap: 6px;
		margin: 0;
		list-style: none;
	}
	li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px 12px;
		padding: 8px 10px;
		border: 1px solid var(--border);
		border-radius: 10px;
		background: var(--sur2);
		font-size: 13px;
	}
	li.hidden .name span {
		color: var(--muted);
	}
	li.dragging {
		border-color: var(--accent);
	}
	.grip {
		color: var(--muted);
		cursor: grab;
	}
	.name {
		flex: 1 1 200px;
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.arrows {
		display: flex;
		gap: 4px;
	}
</style>
