<script>
	import DashboardEditor from '../settings/DashboardEditor.svelte';
	import SaveBar from '../settings/SaveBar.svelte';
	import { dashboardKeys } from '../settings/options.js';
	import { settingsDraft } from './draft.svelte.js';

	let { settings, preferences, onsettings } = $props();
	const draft = settingsDraft(dashboardKeys, () => settings, (s) => onsettings(s));
	let own = $derived(dashboardKeys.some((k) => preferences[k] !== undefined));
</script>

<div class="stack">
	{#if own}
		<p class="muted">You've set up your own dashboard under Preferences. Changes here are for everyone else.</p>
	{/if}
	<DashboardEditor bind:value={draft.value} catalog={settings.widgetCatalog} />
	<SaveBar {...draft.bar} />
</div>
