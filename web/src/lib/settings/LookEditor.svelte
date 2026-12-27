<script>
	import Choices from './Choices.svelte';
	import LookPreview from './LookPreview.svelte';
	import { accents, densities, fonts, patterns, radii, themes } from './options.js';

	// defaults: the server's settings, when value holds only one person's own
	// choices. Each choice then gets a way back to the default.
	let { value = $bindable(), defaults = null } = $props();

	let shown = $derived({ ...defaults, ...value });
	const set = (key, v) => (value = { ...value, [key]: v });
	const reset = (key) => (value = { ...value, [key]: undefined });
	const own = (key) => defaults && value[key] !== undefined;

	const rows = [
		{ key: 'fontFamily', label: 'Font', options: fonts },
		{ key: 'density', label: 'Spacing', options: densities, hint: 'Compact fits more on the screen.' },
		{ key: 'borderRadius', label: 'Corners', options: radii },
		{ key: 'backgroundPattern', label: 'Background', options: patterns },
	];

	function typed(e) {
		const hex = e.currentTarget.value.trim().replace(/^#?/, '#').toLowerCase();
		if (/^#[0-9a-f]{6}$/.test(hex)) set('accentColor', hex);
		e.currentTarget.value = shown.accentColor;
	}
</script>

{#snippet undo(key)}
	{#if own(key)}<button type="button" class="undo" onclick={() => reset(key)}>Use server default</button>{/if}
{/snippet}

<div class="set-card">
	<header class="head"><h3>Theme</h3>{@render undo('theme')}</header>
	<div class="pad themes">
		{#each themes as t (t.id)}
			<button type="button" class="theme" aria-pressed={shown.theme === t.id} onclick={() => set('theme', t.id)}>
				<span class="picture" class:split={t.id === 'auto'}>
					{#if t.id === 'auto'}
						<LookPreview settings={shown} theme="light" />
						<span class="half"><LookPreview settings={shown} theme="dark" /></span>
					{:else}
						<LookPreview settings={shown} theme={t.id} />
					{/if}
				</span>
				<span class="name">{t.label}{#if defaults?.theme === t.id}<small>default</small>{/if}</span>
			</button>
		{/each}
	</div>
</div>

<div class="set-card">
	<div class="set-row">
		<div class="what">Accent color <small>Used for buttons, charts and whatever is selected.</small></div>
		<div class="control">
			{@render undo('accentColor')}
			{#each accents as c (c)}
				<button type="button" class="dot" aria-pressed={shown.accentColor.toLowerCase() === c} style="background: {c}" aria-label="Use {c}" onclick={() => set('accentColor', c)}></button>
			{/each}
			<input type="color" aria-label="Pick any color" value={shown.accentColor} oninput={(e) => set('accentColor', e.currentTarget.value)} />
			<input class="hex mono" aria-label="Color code" maxlength="7" value={shown.accentColor} onchange={typed} />
		</div>
	</div>
	{#each rows as r (r.key)}
		<div class="set-row">
			<div class="what">{r.label}{#if r.hint}<small>{r.hint}</small>{/if}</div>
			<div class="control">
				{@render undo(r.key)}
				<Choices label={r.label} options={r.options} value={shown[r.key]} onpick={(v) => set(r.key, v)} />
			</div>
		</div>
	{/each}
</div>

<style>
	.head {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}
	.themes {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(135px, 1fr));
		gap: 12px;
	}
	.theme {
		display: grid;
		gap: 8px;
		padding: 0;
		border: 0;
		background: none;
		color: var(--text);
		font-size: 12px;
		text-align: left;
	}
	.picture {
		position: relative;
		display: block;
		height: 74px;
		border: 1px solid var(--border2);
		border-radius: 10px;
		overflow: hidden;
	}
	.theme:hover .picture {
		border-color: var(--muted);
	}
	.theme[aria-pressed='true'] .picture {
		border-color: var(--accent);
		box-shadow: 0 0 0 2px var(--accent);
	}
	.theme[aria-pressed='true'] .name {
		font-weight: 600;
	}
	.half {
		position: absolute;
		inset: 0;
		clip-path: polygon(62% 0, 100% 0, 100% 100%, 38% 100%);
	}
	.name {
		display: flex;
		justify-content: space-between;
		padding: 0 2px;
	}
	.name small {
		color: var(--muted);
		font-weight: 400;
	}
	.dot {
		width: 24px;
		height: 24px;
		padding: 0;
		border: 3px solid var(--surface);
		border-radius: 50%;
		box-shadow: 0 0 0 1px var(--border2);
	}
	.dot[aria-pressed='true'] {
		box-shadow: 0 0 0 2px var(--text);
	}
	input[type='color'] {
		width: 40px;
		height: 34px;
		padding: 3px;
	}
	.hex {
		width: 88px;
	}
</style>
