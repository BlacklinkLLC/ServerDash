<script>
	import { ranges } from './timeaxis.js';

	let { value = '1h', onchange } = $props();
</script>

<span class="ranges" role="group" aria-label="Time range for all charts">
	{#each Object.entries(ranges) as [id, r] (id)}
		<button type="button" class:active={value === id} aria-pressed={value === id} onclick={() => onchange?.(id)}>{r.label}</button>
	{/each}
</span>

<style>
	.ranges {
		display: inline-flex;
		flex: none;
		padding: 2px;
		border: 1px solid var(--border);
		border-radius: 8px;
		background: var(--sur2);
	}
	button {
		border: none;
		border-radius: 6px;
		padding: 3px 8px;
		background: none;
		color: var(--muted-strong);
		font-size: 11px;
	}
	button:hover {
		color: var(--text);
	}
	button.active {
		background: var(--sur3);
		color: var(--text);
		font-weight: 500;
	}
</style>
