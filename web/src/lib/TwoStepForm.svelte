<script>
	import { api } from './api.js';
	import Icon from './Icon.svelte';
	import { passkeyProblem, usePasskey } from './twostep.js';

	// need: what the server asks for after the password.
	let { need, onready, onback } = $props();

	let code = $state('');
	let error = $state(null);
	let busy = $state(false);
	let recovery = $state(false);
	let here = $derived(need.passkeys.filter((k) => k.host === window.location.hostname).map((k) => k.id));
	let passkey = $derived(here.length > 0 && !passkeyProblem());
	// Nothing else works at this address.
	let onlyRecovery = $derived(!need.app && !passkey);
	let asksRecovery = $derived(recovery || onlyRecovery);

	async function run(answer) {
		busy = true;
		error = null;
		try {
			onready?.(await api.secondStep(await answer()));
		} catch (e) {
			// Too late: only the password gets any further.
			if (e.status === 410) return onback(e.message);
			error = e.message;
			code = '';
		} finally {
			busy = false;
		}
	}
	function submit(e) {
		e.preventDefault();
		run(() => ({ code }));
	}
</script>

<form class="step" onsubmit={submit}>
	<p class="subtitle">
		{#if onlyRecovery}
			Your passkey only works at {need.passkeys.map((k) => k.host).filter((h, i, all) => all.indexOf(h) === i).join(' or ')}. Open that address, or use a recovery code here.
		{:else if asksRecovery}
			Enter one of the recovery codes you saved. Each works once.
		{:else if need.app}
			Enter the code from your authenticator app{passkey ? ', or use your passkey' : ''}.
		{:else}
			Use your passkey to finish signing in.
		{/if}
	</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}

	{#if passkey && !asksRecovery}
		<button class="btn" class:primary={!need.app} type="button" disabled={busy} onclick={() => run(async () => ({ passkey: await usePasskey(need.challenge, here) }))}>
			<Icon name="Passkey" size={13} /> Use my passkey
		</button>
	{/if}
	{#if need.app || asksRecovery}
		{#key asksRecovery}
			<label>
				{asksRecovery ? 'Recovery code' : 'Code'}
				<!-- svelte-ignore a11y_autofocus -->
				<input class="code" bind:value={code} autocomplete="one-time-code" inputmode={asksRecovery ? 'text' : 'numeric'} spellcheck="false" autocapitalize="off" maxlength="20" required autofocus />
			</label>
		{/key}
		<button class="btn primary" type="submit" disabled={busy}><Icon name="Unlock" size={13} /> {busy ? 'Checking…' : 'Sign in'}</button>
	{/if}
	<div class="links">
		{#if !onlyRecovery}
			<button class="link" type="button" onclick={() => ((recovery = !recovery), (code = ''), (error = null))}>{recovery ? 'Use the usual way' : 'Use a recovery code'}</button>
		{/if}
		<button class="link" type="button" onclick={() => onback()}>Start over</button>
	</div>
</form>

<style>
	.step {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	.subtitle {
		margin: -8px 0 0;
		color: var(--muted-strong);
		font-size: 13px;
		line-height: 1.5;
	}
	label {
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 11px;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.code {
		font-family: var(--font-mono);
		font-size: 18px;
		letter-spacing: 0.12em;
	}
	.links {
		display: flex;
		justify-content: space-between;
		gap: 12px;
	}
	.link {
		padding: 0;
		border: 0;
		background: none;
		color: var(--muted-strong);
		font: inherit;
		font-size: 12px;
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.error {
		margin: 0;
		color: var(--danger);
		font-size: 13px;
	}
</style>
