<script>
	import Icon from '../Icon.svelte';
	import { copyTheme, customThemes, findTheme, importTheme, isLight, maxThemes, pickTheme, themes } from '../themes.js';
	import LookPreview from './LookPreview.svelte';
	import ThemeEditor from './ThemeEditor.svelte';

	// value: the settings being edited. shown: the same, with the server's
	// defaults filled in. defaults: null when editing those defaults.
	let { value = $bindable(), shown, defaults = null, children } = $props();

	let listKey = $derived(defaults ? 'myThemes' : 'sharedThemes');
	let list = $derived(value[listKey] ?? []);
	const builtIn = themes.filter((t) => t.colors);
	let groups = $derived(
		[
			{ name: 'Dark', items: [themes[0], ...builtIn.filter((t) => !isLight(t.colors))] },
			{ name: 'Light', items: builtIn.filter((t) => isLight(t.colors)) },
			{ name: 'Shared on this server', items: defaults ? customThemes({ sharedThemes: defaults.sharedThemes }) : [] },
			{ name: defaults ? 'Made by you' : 'Made here, for everyone', items: customThemes({ [listKey]: list }), own: true },
		].filter((g) => g.items.length),
	);

	let editing = $state(null); // the id of a theme in list
	let edited = $derived(list.find((t) => t.id === editing));
	let importing = $state(false);
	let pasted = $state('');
	let problem = $state(null);

	const pick = (settings, id) => pickTheme(settings, id, { all: { ...shown, ...settings }, plainAccent: defaults ? undefined : '#ffb020' });
	function choose(id) {
		value = pick(value, id);
		if (id !== editing) editing = null;
	}
	function add(theme) {
		value = pick({ ...value, [listKey]: [...list, theme] }, theme.id);
		editing = theme.id;
		importing = false;
	}
	function create() {
		// "Match device" has no colors of its own.
		const from = findTheme(shown.theme, shown);
		const base = from?.colors ? from : findTheme('dark');
		add(copyTheme(base, `My ${base.label}`.slice(0, 40), shown.accentColor));
	}
	function load(text) {
		problem = null;
		try {
			add(importTheme(text));
			pasted = '';
		} catch (e) {
			problem = e.message;
		}
	}
	function change(theme) {
		const next = { ...value, [listKey]: list.map((t) => (t.id === theme.id ? theme : t)) };
		// The server's accent is a setting of its own, so it moves along.
		if (!defaults && value.theme === theme.id && value.accentColor === edited.colors.accent) next.accentColor = theme.colors.accent;
		value = next;
	}
	function remove() {
		const rest = list.filter((t) => t.id !== editing);
		let next = value;
		if (value.theme === editing) next = defaults ? { ...value, theme: undefined } : pick(value, 'dark');
		value = { ...next, [listKey]: rest.length || !defaults ? rest : undefined };
		editing = null;
	}
</script>

<div class="set-card">
	<header class="head"><h3><Icon name="Palette" size={17} /> Theme</h3>{@render children?.()}</header>
	<div class="pad groups">
		{#each groups as g (g.name)}
			<section aria-label={g.name}>
				<h4>{g.name}</h4>
				<div class="themes">
					{#each g.items as t (t.id)}
						<div class="tile">
							<button type="button" class="theme" aria-pressed={shown.theme === t.id} onclick={() => choose(t.id)}>
								<span class="picture">
									{#if t.id === 'auto'}
										<LookPreview settings={shown} theme="light" />
										<span class="half"><LookPreview settings={shown} theme="dark" /></span>
									{:else}
										<LookPreview settings={shown} theme={t.id} />
									{/if}
								</span>
								<span class="name"><span>{t.label}</span>{#if defaults?.theme === t.id}<small>default</small>{/if}</span>
							</button>
							{#if g.own}
								<button type="button" class="undo edit" aria-label="Edit {t.label}" onclick={() => (choose(t.id), (editing = t.id))}>Edit</button>
							{/if}
						</div>
					{/each}
				</div>
			</section>
		{/each}

		{#if edited}
			<ThemeEditor theme={edited} onchange={change} onremove={remove} ondone={() => (editing = null)} />
		{:else if importing}
			<form class="import" onsubmit={(e) => (e.preventDefault(), load(pasted))}>
				<label for="theme-text">Paste a theme, or choose its file</label>
				<textarea id="theme-text" class="mono" rows="5" bind:value={pasted} placeholder={'{ "name": "Ocean", "colors": { … } }'}></textarea>
				{#if problem}<p class="problem" role="alert">{problem}</p>{/if}
				<div class="buttons">
					<button class="btn primary" type="submit" disabled={!pasted.trim()}><Icon name="Plus" size={13} /> Add theme</button>
					<label class="btn subtle file">
						Choose a file
						<input type="file" accept=".json,application/json" aria-label="Choose a theme file" onchange={async (e) => { const f = e.currentTarget.files?.[0]; e.currentTarget.value = ''; if (f) load(await f.text()); }} />
					</label>
					<button class="btn subtle" type="button" onclick={() => ((importing = false), (problem = null))}>Cancel</button>
				</div>
			</form>
		{:else if list.length < maxThemes}
			<div class="buttons">
				<button class="btn" type="button" onclick={create}><Icon name="Plus" size={14} /> Make your own</button>
				<button class="btn subtle" type="button" onclick={() => (importing = true)}><Icon name="Upload" size={13} /> Import</button>
				<span class="muted">Starts with the colors of the theme that's selected.</span>
			</div>
		{:else}
			<p class="muted">That's {maxThemes} themes, the most there can be. Delete one to make another.</p>
		{/if}
	</div>
</div>

<style>
	.head {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}
	.groups {
		display: grid;
		gap: 20px;
	}
	h4 {
		margin: 0 0 10px;
		color: var(--muted-strong);
		font-family: var(--font-sans);
		font-size: 12px;
		font-weight: 500;
	}
	.themes {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
		gap: 12px;
	}
	.tile {
		position: relative;
		min-width: 0;
	}
	.theme {
		display: grid;
		gap: 8px;
		width: 100%;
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
		gap: 6px;
		padding: 0 2px;
	}
	.name span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.name small {
		color: var(--muted);
		font-weight: 400;
	}
	.tile:has(.edit) .name {
		padding-right: 34px;
	}
	.edit {
		position: absolute;
		right: 2px;
		bottom: 0;
	}
	.buttons {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px;
		font-size: 12px;
	}
	.import {
		display: grid;
		gap: 10px;
		font-size: 13px;
	}
	.import textarea {
		width: 100%;
		resize: vertical;
	}
	.problem {
		color: var(--danger);
	}
	.file {
		position: relative;
		overflow: hidden;
	}
	.file input {
		position: absolute;
		inset: 0;
		opacity: 0;
		cursor: pointer;
	}
</style>
