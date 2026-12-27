<script>
	import { api } from './api.js';
	import BrandLogo from './BrandLogo.svelte';

	let { branding, onready } = $props();

	let username = $state('');
	let password = $state('');
	let error = $state(null);
	let submitting = $state(false);
	let providers = $state({});

	const ssoMessages = {
		pending: "Your account isn't approved yet. An admin can approve it under Admin → Single sign-on.",
		cancelled: 'Sign-in was cancelled.',
		expired: 'That sign-in expired. Please try again.',
		unavailable: "The sign-in provider can't be reached. Try again, or use your password.",
		failed: 'Sign-in failed. The ServerDash log has the reason.',
	};
	const code = new URLSearchParams(window.location.search).get('sso');
	if (code) {
		error = ssoMessages[code] ?? ssoMessages.failed;
		window.history.replaceState(null, '', window.location.pathname);
	}
	api.authProviders()
		.then((p) => (providers = p))
		.catch(() => {});

	async function submit(e) {
		e.preventDefault();
		submitting = true;
		error = null;
		try {
			const user = await api.login(username, password);
			onready?.(user);
		} catch (e) {
			error = e.message;
		} finally {
			submitting = false;
		}
	}
</script>

<div class="wrap">
	<div class="center">
		<form class="auth-card" onsubmit={submit}>
			<div class="brand">
				<BrandLogo {branding} size={Math.max(28, (branding?.logoHeight ?? 22) * 1.5)} />
				<h1>{branding?.appName ?? 'ServerDash'}</h1>
			</div>
			<p class="subtitle">{branding?.loginMessage || 'Sign in to continue.'}</p>

			{#if providers.accessPending}
				<p class="notice">Cloudflare Access signed you in as <strong>{providers.accessPending}</strong>, but an admin still has to approve you under Admin → Single sign-on.</p>
			{/if}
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

			<button class="btn primary" type="submit" disabled={submitting}>{submitting ? 'Signing in…' : 'Sign in'}</button>
			{#if providers.oidc}
				<a class="btn subtle sso" href="/api/auth/oidc/login">Sign in with {providers.oidc}</a>
			{/if}
		</form>
	</div>
	<footer>{branding?.footerText || `${branding?.appName ?? 'ServerDash'} · ©${new Date().getFullYear()}`}</footer>
</div>

<style>
	.wrap {
		min-height: 100vh;
		display: flex;
		flex-direction: column;
		background: var(--bg);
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
	.notice {
		margin: 0;
		font-size: 13px;
		overflow-wrap: anywhere;
	}
	.error {
		margin: 0;
		color: var(--danger);
		font-size: 13px;
	}
</style>
