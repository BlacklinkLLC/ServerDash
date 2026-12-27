<script>
	import Icon from '../Icon.svelte';
	// The frame both sign-in providers share: name, state, form and Save.
	let { title, about, state: s, dirty, enabled = $bindable(), save, children } = $props();

	let error = $state(null);
	let notice = $state(null);
	let busy = $state(false);

	async function submit(e) {
		e.preventDefault();
		if (s.active && !enabled && !confirm(`Turn off ${title}? People who only sign in this way can't get in again until it's back on.`)) return;
		busy = true;
		error = notice = null;
		try {
			notice = await save();
		} catch (e) {
			error = e.message;
		} finally {
			busy = false;
		}
	}
</script>

<form class="block" onsubmit={submit}>
	<div class="head">
		<h3>{title}</h3>
		<span class="state" class:on={s.active} class:bad={s.error}>{s.active ? 'On' : s.error ? 'Not working' : 'Off'}</span>
	</div>
	<p class="muted">{about}</p>
	{#if s.error}<p class="error">{s.error}</p>{/if}
	{#if s.fromEnv}
		<p class="note">These settings come from <code>.env</code>, so they can't be changed here. To manage them here instead, remove those lines from <code>.env</code> and restart ServerDash.</p>
	{/if}

	<fieldset disabled={s.fromEnv || busy}>
		{@render children()}
		{#if !s.fromEnv}
			<label class="check"><input type="checkbox" bind:checked={enabled} /> Let people sign in this way</label>
		{/if}
	</fieldset>

	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if notice && !dirty}<p class="ok" role="status">{notice}</p>{/if}
	{#if !s.fromEnv}
		<div><button class="btn primary" type="submit" disabled={busy || !dirty}><Icon name="Save" size={13} /> {busy ? 'Checking…' : 'Save'}</button></div>
	{/if}
</form>

<style>
	.block,
	fieldset {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.block {
		padding: 16px;
		border: 1px solid var(--border);
		border-radius: 14px;
		background: var(--surface);
	}
	fieldset {
		min-width: 0;
		margin: 0;
		padding: 0;
		border: 0;
	}
	.head {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	h3,
	p {
		margin: 0;
	}
	h3 {
		font-size: 14px;
	}
	.state {
		padding: 2px 9px;
		border: 1px solid var(--border);
		border-radius: 999px;
		font-size: 12px;
		color: var(--muted-strong);
	}
	.state.on {
		color: var(--success);
		border-color: currentColor;
	}
	.state.bad {
		color: var(--danger);
		border-color: currentColor;
	}
	.block :global(label) {
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 12px;
		color: var(--muted-strong);
	}
	.block .check {
		flex-direction: row;
		align-items: center;
		gap: 8px;
		font-size: 13px;
		color: var(--text);
	}
	.block :global(.muted) {
		margin: 0;
		color: var(--muted-strong);
		font-size: 12px;
	}
	.block :global(.grid) {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(240px, 100%), 1fr));
		gap: 12px;
	}
	.block :global(.line) {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px 12px;
	}
	.block :global(.line input) {
		flex: 1 1 220px;
		min-width: 0;
	}
	.note {
		font-size: 13px;
	}
	.error {
		color: var(--danger);
		font-size: 13px;
		overflow-wrap: anywhere;
	}
	.ok {
		color: var(--success);
		font-size: 13px;
	}
</style>
