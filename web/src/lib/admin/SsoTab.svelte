<script>
	import { api } from '../api.js';
	import { can } from '../access.svelte.js';
	import OidcForm from './OidcForm.svelte';
	import AccessForm from './AccessForm.svelte';
	import SsoPeople from './SsoPeople.svelte';
	import Icon from '../Icon.svelte';

	let { currentUserId, onpeople } = $props();

	let data = $state(null);
	let error = $state(null);
	let people = $state(null);

	if (can('sso.manage')) {
		api.sso()
			.then((d) => (data = d))
			.catch((e) => (error = e.message));
	}

	async function linkMe() {
		error = null;
		try {
			await api.approveIdentity(data.you.id, { userId: currentUserId });
			data = await api.sso();
			people?.load();
		} catch (e) {
			error = e.message;
		}
	}

	function saved(d) {
		data = d;
		people?.load();
	}

	let me = $derived(data?.you && (data.you.email || data.you.name || data.you.subject));
</script>

<div class="sso">
	<p class="intro">Nobody new gets in until an admin approves them, and passwords keep working.</p>

	{#if error}<p class="error" role="alert">{error}</p>{/if}

	{#if me && !data.you.userId && can('users.manage')}
		<div class="you">
			<span>Cloudflare Access knows you as <strong>{me}</strong>. Link that to your account to skip the password next time.</span>
			<button class="btn primary" onclick={linkMe}><Icon name="Link" size={13} /> Link to my account</button>
		</div>
	{/if}

	{#if can('users.manage')}
		<SsoPeople bind:this={people} {onpeople} />
	{/if}

	{#if data}
		<AccessForm {data} onsaved={saved} />
		<OidcForm {data} onsaved={saved} />
	{:else if can('sso.manage') && !error}
		<p class="muted">Loading…</p>
	{/if}
</div>

<style>
	.sso {
		display: flex;
		flex-direction: column;
		gap: 16px;
		max-width: 760px;
	}
	p {
		margin: 0;
	}
	.intro,
	.muted {
		color: var(--muted-strong);
	}
	.error {
		color: var(--danger);
		font-size: 13px;
	}
	.you {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		padding: 14px 16px;
		border: 1px solid var(--accent);
		border-radius: 14px;
		background: var(--accent-soft);
		font-size: 13px;
	}
	.you span {
		flex: 1 1 260px;
		overflow-wrap: anywhere;
	}
</style>
