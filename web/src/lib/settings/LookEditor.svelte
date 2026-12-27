<script>
	import Choices from './Choices.svelte';
	import { accents, densities, fonts, patterns, radii } from './options.js';
	import ThemePicker from './ThemePicker.svelte';
	import { mergeSettings } from '../preferences.js';
	import { findTheme } from '../themes.js';

	// defaults: the server's settings, when value holds only one person's own
	// choices. Each choice then gets a way back to the default.
	let { value = $bindable(), defaults = null } = $props();

	let shown = $derived(defaults ? mergeSettings(defaults, value) : value);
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

{#snippet undo(key, label = 'Use server default')}
	{#if own(key)}<button type="button" class="undo" onclick={() => reset(key)}>{label}</button>{/if}
{/snippet}

<ThemePicker bind:value {shown} {defaults}>
	{@render undo('theme')}
</ThemePicker>

<div class="set-card">
	<div class="set-row">
		<div class="what">Accent color <small>Used for buttons, charts and whatever is selected.</small></div>
		<div class="control">
			{@render undo('accentColor', value.theme && findTheme(value.theme, shown)?.accent ? "Use the theme's" : undefined)}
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
