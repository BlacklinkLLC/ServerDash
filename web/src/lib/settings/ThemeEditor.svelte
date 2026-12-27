<script>
	import { exportTheme, fillColors, readability, themeColors } from '../themes.js';
	import Icon from '../Icon.svelte';

	let { theme, onchange, onremove, ondone } = $props();

	let filled = $derived(fillColors(theme.colors));
	let problems = $derived(readability(theme.colors));
	let copied = $state(false);
	const set = (key, color) => onchange({ ...theme, colors: { ...theme.colors, [key]: color } });

	function typed(key, e) {
		const hex = e.currentTarget.value.trim().replace(/^#?/, '#').toLowerCase();
		if (/^#[0-9a-f]{6}$/.test(hex)) set(key, hex);
		e.currentTarget.value = theme.colors[key] ?? filled[key];
	}
	function rename(e) {
		const name = e.currentTarget.value.trim() || 'My theme';
		e.currentTarget.value = name;
		onchange({ ...theme, name });
	}
	async function copy() {
		await navigator.clipboard.writeText(exportTheme(theme));
		copied = true;
		setTimeout(() => (copied = false), 2000);
	}
	function download() {
		const a = document.createElement('a');
		a.href = URL.createObjectURL(new Blob([exportTheme(theme)], { type: 'application/json' }));
		a.download = `${theme.name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '') || 'theme'}.serverdash-theme.json`;
		a.click();
		setTimeout(() => URL.revokeObjectURL(a.href), 1000);
	}
</script>

{#snippet fields(list)}
	<div class="colors">
		{#each list as c (c.key)}
			<div class="color">
				<input type="color" aria-label="{c.label} color" value={theme.colors[c.key] ?? filled[c.key]} oninput={(e) => set(c.key, e.currentTarget.value)} />
				<label>
					<span>{c.label}</span>
					<input class="mono" maxlength="7" spellcheck="false" value={theme.colors[c.key] ?? filled[c.key]} onchange={(e) => typed(c.key, e)} />
				</label>
				{#if c.optional && theme.colors[c.key]}<button type="button" class="undo" aria-label="Choose {c.label} automatically" onclick={() => set(c.key, undefined)}>Auto</button>{/if}
			</div>
		{/each}
	</div>
{/snippet}

<div class="editor" role="group" aria-label="Edit {theme.name}">
	<label class="title">Name <input value={theme.name} maxlength="40" onchange={rename} /></label>
	{@render fields(themeColors.filter((c) => !c.optional))}
	<details>
		<summary>More colors</summary>
		<p class="muted">Anything set to auto is worked out from the four colors above.</p>
		{@render fields(themeColors.filter((c) => c.optional))}
	</details>
	{#each problems as p (p)}<p class="warn-text">{p}</p>{/each}
	<div class="buttons">
		<button type="button" class="btn" onclick={ondone}>Done</button>
		{#if navigator.clipboard}<button type="button" class="btn subtle" onclick={copy}><Icon name={copied ? 'Check' : 'Share'} size={13} /> {copied ? 'Copied' : 'Copy to share'}</button>{/if}
		<button type="button" class="btn subtle" onclick={download}><Icon name="Download" size={13} /> Download</button>
		<button type="button" class="btn danger" onclick={onremove}><Icon name="Trash" size={13} /> Delete</button>
	</div>
</div>

<style>
	.editor {
		display: grid;
		gap: 16px;
		padding: 16px;
		border: 1px solid var(--border2);
		border-radius: var(--radius);
		background: var(--sur2);
		font-size: 13px;
	}
	.title {
		display: grid;
		gap: 6px;
		max-width: 300px;
	}
	.colors {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(175px, 1fr));
		gap: 14px;
	}
	.color {
		display: flex;
		align-items: end;
		gap: 8px;
	}
	.color label {
		display: grid;
		gap: 4px;
		color: var(--muted-strong);
		font-size: 12px;
	}
	.color label input {
		width: 86px;
	}
	.color .undo {
		padding-bottom: 9px;
	}
	input[type='color'] {
		flex: none;
		width: 40px;
		height: 36px;
		padding: 3px;
	}
	summary {
		cursor: pointer;
		color: var(--muted-strong);
	}
	details p {
		margin: 10px 0 14px !important;
	}
	.buttons {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.buttons .danger {
		margin-left: auto;
	}
</style>
