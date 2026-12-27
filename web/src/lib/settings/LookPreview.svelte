<script>
	// A small picture of the dashboard, drawn with the real theme colors.
	import { accentVars, styleText } from '../color.js';
	import { findTheme, resolveTheme } from '../themes.js';

	// text: also show words, for the large preview.
	let { settings, theme = settings.theme, text = false } = $props();
	let look = $derived(resolveTheme(theme, settings, theme === 'auto' && matchMedia('(prefers-color-scheme: light)').matches));
	// In a list of themes, each one shows the accent it comes with.
	let accent = $derived((theme !== settings.theme && findTheme(theme, settings)?.accent) || settings.accentColor);
</script>

<div
	class="preview {settings.backgroundPattern}"
	class:text
	class:compact={text && settings.density === 'compact'}
	aria-hidden="true"
	data-theme={look.mode}
	data-font={settings.fontFamily}
	data-radius={settings.borderRadius}
	style={styleText({ ...look.vars, ...accentVars(accent) })}
>
	<div class="top">
		<i class="mark"></i>
		{#if text}<b>{settings.appName}</b>{/if}
		<span class="tab on">{text ? 'Dashboard' : ''}</span>
		<span class="tab">{text ? 'Tools' : ''}</span>
	</div>
	<div class="cards">
		{#each [['CPU', 34], ['Memory', 61], ['Disk', 48]] as [name, value] (name)}
			<div class="card-s">
				{#if text}<small>{name}</small><b>{value}%</b>{/if}
				<div class="meter"><i style="width: {value}%"></i></div>
			</div>
		{/each}
	</div>
	{#if text}
		<div class="card-s line">
			<span class="dot"></span> Everything looks fine
			<span class="button">Open</span>
		</div>
	{/if}
</div>

<style>
	.preview {
		display: grid;
		gap: 5px;
		align-content: start;
		height: 100%;
		padding: 6px;
		overflow: hidden;
		background-color: var(--bg);
		color: var(--text);
		font-family: var(--font-sans);
		font-size: 12px;
		text-align: left;
	}
	.grid {
		background-image: linear-gradient(color-mix(in srgb, var(--text) 5%, transparent) 1px, transparent 1px), linear-gradient(90deg, color-mix(in srgb, var(--text) 5%, transparent) 1px, transparent 1px);
		background-size: 20px 20px;
	}
	.dots {
		background-image: radial-gradient(color-mix(in srgb, var(--text) 12%, transparent) 1px, transparent 1px);
		background-size: 14px 14px;
	}
	.radiant {
		background-image: radial-gradient(70% 60% at 50% 0%, var(--accent-soft), transparent 70%);
	}
	.top {
		display: flex;
		align-items: center;
		gap: 4px;
	}
	.mark {
		width: 8px;
		height: 8px;
		border-radius: 3px;
		background: var(--accent);
	}
	.tab {
		width: 16px;
		height: 5px;
		border-radius: 3px;
		background: var(--border2);
	}
	.tab.on {
		background: var(--accent);
	}
	.cards {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 5px;
	}
	.card-s {
		padding: 9px 5px 5px;
		border: 1px solid var(--border);
		border-radius: min(var(--radius), 5px);
		background: var(--surface);
	}
	.meter {
		height: 3px;
		border-radius: 2px;
		background: var(--sur3);
		overflow: hidden;
	}
	.meter i {
		display: block;
		height: 100%;
		background: var(--accent);
	}

	.text {
		gap: 12px;
		padding: 16px;
	}
	.text.compact {
		gap: 7px;
		padding: 10px;
		font-size: 11px;
	}
	.text .top {
		gap: 8px;
	}
	.text .top b {
		margin-right: auto;
		font-family: var(--font-display);
		font-size: 14px;
	}
	.text .mark {
		width: 18px;
		height: 18px;
		border-radius: 5px;
	}
	.text .tab {
		width: auto;
		height: auto;
		padding: 5px 9px;
		border-radius: min(var(--radius), 9px);
		background: none;
		color: var(--muted-strong);
	}
	.text .tab.on {
		background: var(--accent-soft);
		color: var(--accent-text);
	}
	.text .cards {
		gap: inherit;
	}
	.text .card-s {
		padding: 12px;
		border-radius: var(--radius);
	}
	.text.compact .card-s {
		padding: 7px 9px;
	}
	.text small {
		display: block;
		color: var(--muted-strong);
	}
	.text .card-s b {
		display: block;
		margin: 2px 0 8px;
		font-size: 18px;
	}
	.line {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--success);
	}
	.button {
		margin-left: auto;
		padding: 5px 12px;
		border-radius: min(var(--radius), 12px);
		background: var(--accent);
		color: var(--accent-ink);
		font-weight: 700;
	}
</style>
