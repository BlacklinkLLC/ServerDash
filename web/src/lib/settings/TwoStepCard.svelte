<script>
	import { api } from '../api.js';
	import { ago } from '../audit.js';
	import Icon from '../Icon.svelte';
	import { createPasskey, describeDevice, passkeyProblem } from '../twostep.js';

	let { user, appName } = $props();

	let state = $state(null);
	let on = $derived(state && (state.app || state.passkeys.length > 0));
	let error = $state(null);
	let busy = $state(false);
	// What the password is being asked for: { does, label, run }.
	let asking = $state.raw(null);
	let password = $state('');
	let app = $state(null); // an app being added: { secret, qr }
	let code = $state('');
	let codes = $state(null); // new recovery codes, shown once
	let copied = $state(false);
	const noPasskeys = passkeyProblem();

	const load = async () => (state = await api.twoStep());
	load().catch((e) => (error = e.message));

	async function run(fn) {
		busy = true;
		error = null;
		try {
			await fn();
			return true;
		} catch (e) {
			error = e.message;
			// Whatever was under way is gone.
			if (e.status === 410) app = null;
		} finally {
			busy = false;
		}
	}

	function ask(does, label, then) {
		error = null;
		password = '';
		app = null;
		asking = { does, label, run: then };
	}
	async function answer(e) {
		e.preventDefault();
		const { run: then } = asking;
		const ok = await run(() => then(password));
		password = '';
		if (ok) asking = null;
	}

	function added({ recoveryCodes }) {
		if (recoveryCodes.length) {
			codes = recoveryCodes;
			copied = false;
		}
		return load();
	}

	const addApp = () =>
		ask('To set up an authenticator app, enter your password.', 'Continue', async (password) => {
			const { secret, uri } = await api.startApp(password);
			const { default: qrcode } = await import('qrcode-generator');
			const qr = qrcode(0, 'M');
			qr.addData(uri);
			qr.make();
			code = '';
			const n = qr.getModuleCount();
			let path = '';
			for (let y = 0; y < n; y++) for (let x = 0; x < n; x++) if (qr.isDark(y, x)) path += `M${x} ${y}h1v1h-1z`;
			app = { secret, uri, n, path };
		});
	function confirmApp(e) {
		e.preventDefault();
		run(async () => {
			const result = await api.confirmApp(code);
			app = null;
			await added(result);
		});
	}
	const addPasskey = () =>
		ask('To add a passkey, enter your password. Your browser then asks where to keep it.', 'Continue', async (password) => {
			const options = await api.startPasskey(password);
			await added(await api.confirmPasskey(describeDevice(navigator.userAgent), await createPasskey(options, appName)));
		});
	const newCodes = () => ask('To replace your recovery codes, enter your password. The old ones stop working.', 'Make new codes', async (password) => added(await api.newRecoveryCodes(password)));
	function remove(what, name) {
		const last = (state.app ? 1 : 0) + state.passkeys.length === 1;
		ask(`To remove ${name}, enter your password.${last ? ' It’s your last one, so your password alone will be enough to sign in.' : ''}`, 'Remove', async (password) => {
			await api.removeStep(password, what);
			await load();
		});
	}

	const asText = () => `${appName} recovery codes for ${user.username} (${window.location.host})\nEach works once.\n\n${codes.join('\n')}\n`;
	async function copy() {
		try {
			await navigator.clipboard.writeText(asText());
			copied = true;
		} catch {
			error = "Your browser didn't allow copying. Download them, or write them down.";
		}
	}
	function download() {
		const link = document.createElement('a');
		link.href = URL.createObjectURL(new Blob([asText()], { type: 'text/plain' }));
		link.download = `recovery-codes-${user.username}.txt`;
		link.click();
		URL.revokeObjectURL(link.href);
	}
</script>

{#snippet askPassword()}
	<form class="set-row fold" onsubmit={answer}>
		<label class="what" for="step-password">{asking.does}</label>
		<div class="control">
			<!-- svelte-ignore a11y_autofocus -->
			<input id="step-password" type="password" bind:value={password} autocomplete="current-password" required autofocus />
			<button class="btn primary" type="submit" disabled={busy}>{busy ? 'One moment…' : asking.label}</button>
			<button class="btn subtle" type="button" onclick={() => ((asking = null), (error = null))}>Cancel</button>
		</div>
	</form>
{/snippet}

<div class="set-card">
	<header>
		<h3><Icon name="TwoFA" size={17} /> Two-step sign-in</h3>
		{#if state}<span class="badge-pill {on ? 'success' : ''}">{on ? 'On' : 'Off'}</span>{/if}
	</header>

	{#if state && !state.hasPassword}
		<p class="set-row muted">You have no password here: you sign in through single sign-on. Turn on a second step with that provider instead.</p>
	{:else if state}
		<p class="set-row muted">With this on, your password alone isn't enough to sign in. It's asked for on each new sign-in{on ? '' : ', and one way is enough, though two are safer'}. Single sign-on has its own.</p>
		{#if error}<p class="set-row error" role="alert">{error}</p>{/if}

		{#if codes}
			<div class="set-row fold codes" role="status">
				<div class="what">
					Save your recovery codes
					<small>If you lose your phone or passkey, one of these lets you in. Each works once. They won't be shown again.</small>
				</div>
				<ul>{#each codes as c (c)}<li>{c}</li>{/each}</ul>
				<div class="control">
					<button class="btn" onclick={download}><Icon name="Download" size={13} /> Download</button>
					<button class="btn" onclick={copy}><Icon name="Copy" size={13} /> {copied ? 'Copied' : 'Copy'}</button>
					<button class="btn primary" onclick={() => (codes = null)}>I saved them</button>
				</div>
			</div>
		{/if}
		{#if asking}{@render askPassword()}{/if}

		{#if app}
			<form class="set-row fold setup" onsubmit={confirmApp}>
				<svg class="qr" viewBox="-3 -3 {app.n + 6} {app.n + 6}" role="img" aria-label="QR code for your authenticator app"><rect x="-3" y="-3" width="100%" height="100%" fill="#fff" /><path d={app.path} fill="#000" shape-rendering="crispEdges" /></svg>
				<div class="how">
					<p>Scan this with your authenticator app, such as Google Authenticator, 1Password or Aegis.</p>
					<p class="muted">On this device? <a href={app.uri}>Open it in your app</a>, or enter this key by hand: <code>{app.secret.match(/.{1,4}/g).join(' ')}</code></p>
					<label>
						The 6-digit code it shows
						<input bind:value={code} inputmode="numeric" autocomplete="one-time-code" maxlength="7" required />
					</label>
					<div class="control">
						<button class="btn primary" type="submit" disabled={busy}>Turn on</button>
						<button class="btn subtle" type="button" onclick={() => ((app = null), (error = null))}>Cancel</button>
					</div>
				</div>
			</form>
		{/if}

		<div class="set-row">
			<Icon name="Phone" size={18} />
			<div class="what">Authenticator app <small>{state.app ? 'Asks for a code from your phone.' : 'An app on your phone shows a new code every 30 seconds.'}</small></div>
			<div class="control">
				{#if state.app}
					<button class="btn subtle" disabled={busy} onclick={addApp}><Icon name="Refresh" size={13} /> Change phone</button>
					<button class="btn danger" disabled={busy} onclick={() => remove('app', 'your authenticator app')}><Icon name="Trash" size={13} /> Remove</button>
				{:else}
					<button class="btn" disabled={busy} onclick={addApp}><Icon name="Plus" size={13} /> Set up</button>
				{/if}
			</div>
		</div>
		{#each state.passkeys as k (k.id)}
			<div class="set-row">
				<Icon name="Passkey" size={18} />
				<div class="what">{k.name} <small>Passkey for {k.host}. Added {new Date(k.createdAt).toLocaleDateString()}{k.lastUsed ? `, last used ${ago(k.lastUsed)}` : ''}.</small></div>
				<div class="control"><button class="btn danger" disabled={busy} aria-label={`Remove the passkey ${k.name}`} onclick={() => remove(k.id, `the passkey ${k.name}`)}><Icon name="Trash" size={13} /> Remove</button></div>
			</div>
		{/each}
		<div class="set-row">
			<Icon name="Fingerprint" size={18} />
			<div class="what">
				{state.passkeys.length ? 'Another passkey' : 'Passkey'}
				<small>{noPasskeys ?? `Your fingerprint, face, screen lock or a security key. It only works at ${window.location.hostname}${state.app ? '' : ', so add an app too if you also use another address'}.`}</small>
			</div>
			<div class="control"><button class="btn" disabled={busy || Boolean(noPasskeys)} onclick={addPasskey}><Icon name="Plus" size={13} /> Add</button></div>
		</div>
		{#if on}
			<div class="set-row">
				<Icon name="Key" size={18} />
				<div class="what">Recovery codes <small class:low={state.recovery < 3}>{state.recovery} left, for when you can't use the ways above.</small></div>
				<div class="control"><button class="btn subtle" disabled={busy} onclick={newCodes}><Icon name="Refresh" size={13} /> Make new ones</button></div>
			</div>
		{/if}
	{:else if error}
		<p class="set-row error" role="alert">{error}</p>
	{/if}
</div>

<style>
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
	}
	.fold {
		background: var(--sur2);
	}
	.error {
		color: var(--danger);
	}
	.low {
		color: var(--warning);
	}
	.setup {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		gap: 20px;
	}
	.qr {
		flex: none;
		width: 190px;
		border-radius: 8px;
	}
	.how {
		flex: 1 1 260px;
		display: grid;
		gap: 12px;
		min-width: 0;
	}
	.how p {
		margin: 0;
	}
	.how code {
		overflow-wrap: anywhere;
	}
	.how label {
		display: grid;
		gap: 6px;
		color: var(--muted-strong);
		font-size: 12px;
	}
	.how input {
		max-width: 160px;
		font-family: var(--font-mono);
		font-size: 16px;
		letter-spacing: 0.1em;
	}
	.codes {
		display: grid;
		gap: 14px;
	}
	ul {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(110px, 140px));
		gap: 8px;
		margin: 0;
		padding: 0;
		list-style: none;
		font-family: var(--font-mono);
		font-size: 14px;
	}
</style>
