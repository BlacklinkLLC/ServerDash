<script>
	import LookEditor from '../settings/LookEditor.svelte';
	import LookPreview from '../settings/LookPreview.svelte';
	import SaveBar from '../settings/SaveBar.svelte';
	import { lookKeys } from '../settings/options.js';
	import { settingsDraft } from './draft.svelte.js';

	let { settings, preferences, onsettings } = $props();
	const draft = settingsDraft([...lookKeys, 'sharedThemes'], () => settings, (s) => onsettings(s));
	let ownLook = $derived(lookKeys.some((k) => preferences[k] !== undefined));
</script>

<div class="stack">
	<div class="set-card frame"><LookPreview settings={{ ...settings, ...draft.value }} text /></div>
	{#if ownLook}
		<p class="muted">You've picked your own look under Preferences, so your own screen may not change. The preview shows what everyone else gets.</p>
	{/if}
	<LookEditor bind:value={draft.value} />
	<SaveBar {...draft.bar} />
</div>

<style>
	.frame {
		overflow: hidden;
	}
</style>
