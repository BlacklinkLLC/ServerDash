<script>
	import { api } from './api.js';
	import Announcement from './Announcement.svelte';
	import BrandLogo from './BrandLogo.svelte';
	import HelpLink from './HelpLink.svelte';
	import TwoStepForm from './TwoStepForm.svelte';
	import WaitingPage from './WaitingPage.svelte';
	import Icon from './Icon.svelte';

	let { branding, onready } = $props();

	let username = $state('');
	let password = $state('');
	let error = $state(null);
	let submitting = $state(false);
	let providers = $state({});
	let loaded = $state(false);
	let need = $state.raw(null); // the second step, once the password was right
	let waiting = $state(false); // signed in elsewhere, but not approved here

	const ssoMessages = {
		cancelled: 'Sign-in was cancelled.',
		expired: 'That sign-in expired. Please try again.',
		unavailable: "The sign-in provider can't be reached. Try again, or use your password.",
		failed: 'Sign-in failed. The ServerDash log has the reason.',
	};
	const code = new URLSearchParams(window.location.search).get('sso');
	if (code === 'pending') waiting = true;
	else if (code) error = ssoMessages[code] ?? ssoMessages.failed;
	if (code) window.history.replaceState(null, '', window.location.pathname);
	api.authProviders()
		.then((p) => {
			providers = p;
			// After an error, the form is where the message is.
			if (p.pending && !p.pending.approved && !error) waiting = true;
		})
		.catch(() => {})
		// Until then it isn't clear which page to show.
		.finally(() => (loaded = true));

	async function submit(e) {
		e.preventDefault();
		submitting = true;
		error = null;
		try {
			const answer = await api.login(username, password);
			password = '';
			if (answer.twoStep) need = answer.twoStep;
			else onready?.(answer);
		} catch (e) {
			error = e.message;
		} finally {
			submitting = false;
		}
	}
</script>

{#if !loaded}
	<div class="wrap"></div>
{:else if waiting}
	<WaitingPage {branding} pending={providers.pending} {onready} onback={() => (waiting = false)} />
{:else}
	<div class="wrap" class:picture={branding?.signInImageUrl} style:--picture={branding?.signInImageUrl && `url("${branding.signInImageUrl}")`}>
		<Announcement {branding} />
		<div class="center">
			<div class="auth-card">
				<div class="brand">
					<BrandLogo {branding} size={Math.max(28, (branding?.logoHeight ?? 22) * 1.5)} />
					<h1>{branding?.appName ?? 'ServerDash'}</h1>
				</div>
				{#if need}
					<TwoStepForm {need} {onready} onback={(why) => ((need = null), (error = why ?? null))} />
				{:else}
					<form onsubmit={submit}>
						<p class="subtitle">{branding?.loginMessage || 'Sign in to continue.'}</p>

						{#if error}
							<p class="error">{error}</p>
						{/if}

						<label>
							Username
							<input bind:value={username} autocomplete="username" required autofocus />
						</label>
						<label>
							Password
							<input type="password" bind:value={password} autocomplete="current-password" required />
						</label>

						<button class="btn primary" type="submit" disabled={submitting}><Icon name="Unlock" size={13} /> {submitting ? 'Signing in…' : 'Sign in'}</button>
						{#if providers.oidc}
							<a class="btn subtle sso" href="/api/auth/oidc/login"><Icon name="Passkey" size={13} /> Sign in with {providers.oidc}</a>
						{/if}
						{#if providers.pending && !providers.pending.approved}
							<button class="link" type="button" onclick={() => (waiting = true)}>Back to waiting for approval</button>
						{/if}
					</form>
				{/if}
				<HelpLink {branding} />
			</div>
		</div>
		<footer>{branding?.footerText || `${branding?.appName ?? 'ServerDash'} · ©${new Date().getFullYear()}`}</footer>
	</div>
{/if}

<style>
	.wrap {
		min-height: 100vh;
		display: flex;
		flex-direction: column;
		background: var(--bg);
	}
	/* Darkened or lightened a little, so the footer stays readable. */
	.picture {
		background:
			linear-gradient(color-mix(in srgb, var(--bg) 25%, transparent), color-mix(in srgb, var(--bg) 85%, transparent)),
			var(--picture) center / cover;
	}
	.picture footer {
		color: var(--text);
	}
	.center {
		flex: 1;
		display: flex;
		align-items: center;
		justify-content: center;
		padding: 16px;
	}
	footer {
		text-align: center;
		padding: 0 16px 20px;
		color: var(--muted);
		font-size: 11px;
	}
	form {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	.auth-card {
		width: min(340px, 100%);
		background: var(--surface);
		border: 1px solid var(--border2);
		border-radius: 18px;
		padding: 32px 30px 28px;
		display: flex;
		flex-direction: column;
		gap: 16px;
		box-shadow: var(--card-shadow);
	}
	.brand {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	h1 {
		margin: 0;
		font-size: 19px;
	}
	.subtitle {
		margin: -8px 0 0;
		color: var(--muted);
		font-size: 12px;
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
	button.primary {
		margin-top: 6px;
	}
	.sso {
		text-align: center;
		text-decoration: none;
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
