<script>
	import Icon from '../Icon.svelte';
	// Stays at the bottom of the window while there is something to save.
	let { dirty, busy = false, error = null, done = false, onsave, ondiscard } = $props();
</script>

{#if dirty || error || done}
	<div class="bar" class:quiet={!dirty && !error}>
		{#if error}
			<span class="problem" role="alert">{error}</span>
		{:else}
			<span role="status">{dirty ? 'You have unsaved changes.' : 'Saved.'}</span>
		{/if}
		{#if dirty}
			<button class="btn subtle" type="button" disabled={busy} onclick={ondiscard}><Icon name="Undo" size={13} /> Discard</button>
			<button class="btn primary" type="button" disabled={busy} onclick={onsave}><Icon name="Save" size={13} /> {busy ? 'Saving…' : 'Save'}</button>
		{/if}
	</div>
{/if}

<style>
	.bar {
		position: sticky;
		bottom: 14px;
		z-index: 10;
		display: flex;
		align-items: center;
		gap: 8px;
		padding: 10px 10px 10px 16px;
		border: 1px solid var(--border2);
		border-radius: var(--radius);
		background: var(--sur2);
		box-shadow: var(--card-shadow);
		font-size: 13px;
	}
	.bar.quiet {
		padding: 10px 16px;
		box-shadow: none;
	}
	span {
		flex: 1;
	}
	.problem {
		color: var(--danger);
	}
</style>
