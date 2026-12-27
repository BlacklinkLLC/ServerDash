<script>
	import { untrack } from 'svelte';
	import { api } from '../api.js';
	import ProviderCard from './ProviderCard.svelte';
	import Icon from '../Icon.svelte';

	let { data, onsaved } = $props();

	const pick = (a) => ({ enabled: a.enabled, teamDomain: a.teamDomain, audience: a.audience });
	let form = $state(untrack(() => pick(data.access)));
	let dirty = $derived(JSON.stringify(form) !== JSON.stringify(pick(data.access)));
	let found = $derived(data.detected);
	let suggest = $derived(found && !data.access.fromEnv && (form.teamDomain !== found.teamDomain || form.audience !== found.audience));

	async function save() {
		const next = await api.updateSsoAccess(form);
		form = pick(next.access);
		onsaved(next);
		if (!form.enabled) return 'Saved. Cloudflare Access sign-in is off.';
		return next.you
			? 'Saved. Cloudflare Access sign-in is on, and it recognizes you.'
			: 'Saved. Cloudflare Access sign-in is on. Open the dashboard at its Cloudflare address to try it.';
	}
</script>

<ProviderCard
	title="Cloudflare Access"
	about="If Cloudflare Access already protects this dashboard, use its sign-in instead of asking again."
	state={data.access}
	{dirty}
	{save}
	bind:enabled={form.enabled}
>
	{#if suggest}
		<div class="line">
			<button class="btn subtle" type="button" onclick={() => (form = { ...found, enabled: true })}><Icon name="Magic" size={13} /> Fill in from my connection</button>
			<span class="muted">You're connected through {found.teamDomain} right now.</span>
		</div>
	{/if}
	<div class="grid">
		<label>Team domain <input bind:value={form.teamDomain} placeholder="your-team.cloudflareaccess.com" autocomplete="off" spellcheck="false" /></label>
		<label>Audience (AUD) tag <input bind:value={form.audience} autocomplete="off" spellcheck="false" /></label>
	</div>
	<p class="muted">The tag is in Cloudflare Zero Trust, on the Access application for this dashboard.</p>
</ProviderCard>
