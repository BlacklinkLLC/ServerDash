<script>
	import { untrack } from 'svelte';
	import { api } from '../api.js';
	import ProviderCard from './ProviderCard.svelte';
	import Icon from '../Icon.svelte';

	let { data, onsaved } = $props();

	const callback = '/api/auth/oidc/callback';
	// The server knows its address only if a public host is set. Otherwise
	// the one in the address bar is the best guess.
	const usual = (d) => d.defaultRedirectUrl || window.location.origin + callback;
	const pick = (d) => ({
		enabled: d.oidc.enabled,
		issuer: d.oidc.issuer,
		clientId: d.oidc.clientId,
		redirectUrl: d.oidc.redirectUrl || usual(d),
		name: d.oidc.name,
	});
	let form = $state(untrack(() => pick(data)));
	let secret = $state('');
	let removeSecret = $state(false);
	let copied = $state(false);
	let dirty = $derived(Boolean(secret) || removeSecret || JSON.stringify(form) !== JSON.stringify(pick(data)));

	async function save() {
		const body = { ...form };
		// Left blank, a saved secret stays as it is.
		if (secret) body.clientSecret = secret;
		else if (removeSecret) body.clientSecret = '';
		const next = await api.updateSsoOidc(body);
		form = pick(next);
		secret = '';
		removeSecret = false;
		onsaved(next);
		return form.enabled
			? 'Saved. The provider answered, and the sign-in page now has its button. Try it in a private window.'
			: 'Saved. This sign-in is off.';
	}

	async function copy() {
		// Not available over plain HTTP; the field can still be selected.
		await navigator.clipboard?.writeText(form.redirectUrl);
		copied = Boolean(navigator.clipboard);
		setTimeout(() => (copied = false), 1500);
	}
</script>

<ProviderCard
	title="OpenID Connect"
	about="Adds a button to the sign-in page for Google, Microsoft Entra ID, Authentik, Keycloak and others."
	state={data.oidc}
	{dirty}
	{save}
	bind:enabled={form.enabled}
>
	<label>
		Redirect URL
		<span class="line">
			<input bind:value={form.redirectUrl} autocomplete="off" spellcheck="false" />
			<button class="btn subtle" type="button" onclick={copy}><Icon name={copied ? 'Check' : 'Copy'} size={13} /> {copied ? 'Copied' : 'Copy'}</button>
		</span>
	</label>
	<p class="muted">Create a web application with your provider and give it this redirect URL. It answers with the details below.</p>
	<div class="grid">
		<label>Issuer URL <input bind:value={form.issuer} placeholder="https://accounts.google.com" autocomplete="off" spellcheck="false" /></label>
		<label>Button label <input bind:value={form.name} maxlength="60" placeholder="SSO" autocomplete="off" /></label>
		<label>Client ID <input bind:value={form.clientId} autocomplete="off" spellcheck="false" /></label>
		<label>
			Client secret
			<input
				type="password"
				bind:value={secret}
				disabled={removeSecret}
				autocomplete="new-password"
				placeholder={data.oidc.hasSecret ? 'Saved. Enter a new one to replace it.' : 'Leave empty if there is none'}
			/>
		</label>
	</div>
	{#if data.oidc.hasSecret && !data.oidc.fromEnv}
		<label class="line remove"><input type="checkbox" bind:checked={removeSecret} /> Remove the saved client secret</label>
	{/if}
</ProviderCard>

<style>
	.remove {
		flex-direction: row !important;
	}
	.remove input {
		flex: none !important;
	}
</style>
