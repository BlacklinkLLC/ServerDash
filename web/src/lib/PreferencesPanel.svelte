<script>
	import { untrack } from 'svelte';
	import { api } from './api.js';
	import { applyAppearance, mergeSettings, pick, same } from './preferences.js';
	import DashboardEditor from './settings/DashboardEditor.svelte';
	import LookEditor from './settings/LookEditor.svelte';
	import ProfileEditor from './settings/ProfileEditor.svelte';
	import SecurityEditor from './settings/SecurityEditor.svelte';
	import SaveBar from './settings/SaveBar.svelte';
	import SideMenu from './SideMenu.svelte';

	// settings: the server's defaults. preferences: only what this person chose.
	let { user, settings, preferences, onpreferences, onuser } = $props();

	const groups = [
		{
			name: 'Only for you',
			items: [
				{ id: 'profile', label: 'Profile', icon: 'User', about: 'How you appear on this server.' },
				{ id: 'security', label: 'Security', icon: 'Lock', about: 'How you sign in, and where you are signed in.' },
				{ id: 'look', label: 'Look', icon: 'Palette', about: 'Colors, font and spacing, just for you.' },
				{ id: 'dashboard', label: 'Dashboard', icon: 'Grid', about: 'What your dashboard shows, and how often it refreshes.' },
			],
		},
	];
	let tab = $state('look');
	let draft = $state.raw(untrack(() => ({ ...preferences })));
	let busy = $state(false);
	let error = $state(null);
	let saved = $state(false);
	let dirty = $derived(!same(draft, preferences));

	// Shown on the whole app right away, and undone when leaving without saving.
	$effect(() => {
		applyAppearance(mergeSettings(settings, draft));
	});
	$effect(() => () => applyAppearance(mergeSettings(settings, preferences)));

	async function run(fn) {
		busy = true;
		error = null;
		try {
			const result = (await fn()) ?? {};
			onpreferences(result);
			draft = { ...result };
			saved = true;
		} catch (e) {
			error = e.message;
		} finally {
			busy = false;
		}
	}
	const save = () => run(() => api.updatePreferences(pick(draft)));
	// Themes someone made are theirs, not a setting to go back on.
	let choices = $derived(Object.keys(pick(preferences)).filter((k) => k !== 'myThemes').length);
	const resetAll = () =>
		confirm('Go back to the server defaults for your look and your dashboard?') &&
		run(() => (preferences.myThemes ? api.updatePreferences({ myThemes: preferences.myThemes }) : api.resetPreferences()));

	function edit(value) {
		draft = value;
		saved = false;
	}
</script>

<SideMenu label="Preferences" {groups} current={tab} onchoose={(id) => (tab = id)}>
	<div class="stack">
		{#if tab === 'profile'}<ProfileEditor {user} {onuser} />{:else if tab === 'security'}<SecurityEditor {user} {settings} />{:else}<p class="muted">Saved to <b>{user.username}</b>, so it's the same on every device you sign in on. Nobody else's view changes.</p>{/if}
		{#if tab === 'look'}
			<LookEditor bind:value={() => draft, edit} defaults={settings} />
		{:else if tab === 'dashboard'}
			<DashboardEditor bind:value={() => draft, edit} defaults={settings} catalog={settings.widgetCatalog} />
		{/if}
		{#if choices && !['profile', 'security'].includes(tab)}
			<p class="muted">Whatever you haven't changed follows the server defaults. <button class="undo" disabled={busy} onclick={resetAll}>Use the defaults for everything</button></p>
		{/if}
		<SaveBar {dirty} {busy} {error} done={saved} onsave={save} ondiscard={() => edit({ ...preferences })} />
	</div>
</SideMenu>
