<script>
	// For someone a sign-in provider vouches for, but no admin has approved.
	// It keeps checking, and lets them in as soon as that happens.
	import { api } from './api.js';
	import BrandLogo from './BrandLogo.svelte';
	import HelpLink from './HelpLink.svelte';
	import Icon from './Icon.svelte';

	// pending is missing if the server doesn't know who's in this browser.
	let { branding, pending, onready, onback } = $props();

	let approved = $state(false);
	let checking = $state(false);
	let note = $state('');
	let copied = $state(false);
	let message = $state(null); // shown to copy by hand when the button can't

	let app = $derived(branding?.appName ?? 'ServerDash');
	let access = $derived(pending?.via === 'access');
	let left = false;

	async function enter() {
		approved = true;
		// Long enough to see the good news.
		await new Promise((r) => setTimeout(r, 1200));
		if (left) return;
		if (!access) return window.location.assign('/api/auth/oidc/login');
		try {
			onready?.(await api.me());
		} catch {
			window.location.reload();
		}
	}

	async function check(asked) {
		if (approved || checking) return;
		if (asked && !pending) return window.location.assign('/api/auth/oidc/login');
		checking = true;
		if (asked) note = '';
		try {
			const [{ pending: now }] = await Promise.all([api.authProviders(), asked && new Promise((r) => setTimeout(r, 400))]);
			if (now?.approved) enter();
			else if (asked) note = now ? 'Not approved yet.' : 'Your sign-in ran out. Go back and sign in again.';
		} catch {
			if (asked) note = `Can't reach ${app} right now.`;
		} finally {
			checking = false;
		}
	}

	$effect(() => {
		if (!pending) return;
		const timer = setInterval(() => !document.hidden && check(false), 5000);
		const back = () => !document.hidden && check(false);
		document.addEventListener('visibilitychange', back);
		return () => {
			left = true;
			clearInterval(timer);
			document.removeEventListener('visibilitychange', back);
		};
	});

	async function copy() {
		const who = pending?.name ? ` I signed in as ${pending.name}.` : '';
		const text = `Hi! Could you approve my access to ${app}?${who} It's under Admin → Single sign-on: ${window.location.origin}`;
		try {
			await navigator.clipboard.writeText(text);
			copied = true;
			setTimeout(() => (copied = false), 2000);
		} catch {
			message = text; // no clipboard over plain HTTP
		}
	}
</script>

<svelte:head><title>{approved ? "You're in" : 'Waiting for approval'} · {app}</title></svelte:head>

{#snippet tick()}
	<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5" /></svg>
{/snippet}

<div class="page" class:approved>
	<header>
		<BrandLogo {branding} size={branding?.logoHeight || 26} />
		<strong>{app}</strong>
	</header>

	<main>
		<div class="badge" aria-hidden="true">
			<span class="ring"></span>
			<span class="ring late"></span>
			<span class="face">
				{#if approved}{@render tick()}{:else}{(pending?.name ?? '?').charAt(0).toUpperCase()}{/if}
			</span>
		</div>

		<div aria-live="polite">
			<h1>{approved ? "You're in" : 'Almost there'}</h1>
			<p class="lead">
				{approved ? `Opening ${app}…` : 'An admin needs to approve you before you can come in.'}
			</p>
		</div>

		{#if pending?.name}
			<p class="who">
				<span>{pending.name}</span>
				{#if access}<small>Cloudflare Access</small>{/if}
			</p>
		{/if}

		<ol>
			<li class="done"><i>{@render tick()}</i><span>Signed in</span></li>
			<li class:done={approved} class:now={!approved}><i>{#if approved}{@render tick()}{/if}</i><span>Admin approves</span></li>
			<li class:now={approved}><i></i><span>You're in</span></li>
		</ol>

		{#if !approved}
			<div class="actions">
				<button class="btn primary" onclick={copy}><Icon name={copied ? 'Check' : 'Message'} size={13} /> {copied ? 'Copied. Now send it.' : 'Copy a message for your admin'}</button>
				<button class="btn subtle" disabled={checking && !pending} onclick={() => check(true)}><Icon name="Refresh" size={13} /> Check again</button>
			</div>
			{#if message}<textarea readonly rows="3" aria-label="Message for your admin" onfocus={(e) => e.currentTarget.select()}>{message}</textarea>{/if}
			<p class="hint" role="status">
				{note || (pending ? "Keep this page open. It lets you in by itself once you're approved." : 'Once an admin has approved you, press Check again.')}
			</p>
		{/if}
	</main>

	<footer>
		{#if !approved}
			<button class="link" onclick={onback}>Sign in with a password</button>
			{#if access}<a class="link" href="/cdn-cgi/access/logout">Not you? Switch account</a>{/if}
		{/if}
		<HelpLink {branding} />
	</footer>
</div>

<style>
	.page {
		--tone: var(--accent);
		min-height: 100vh;
		min-height: 100dvh;
		display: grid;
		grid-template-rows: auto 1fr auto;
		padding: 28px 24px;
		box-sizing: border-box;
		background:
			radial-gradient(620px 420px at 50% 34%, color-mix(in srgb, var(--tone) 13%, transparent), transparent 72%),
			var(--bg);
		text-align: center;
	}
	.approved {
		--tone: var(--success);
	}
	header {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 10px;
		font-family: var(--font-display);
		font-size: 16px;
	}
	main {
		align-self: center;
		justify-self: center;
		display: flex;
		flex-direction: column;
		align-items: center;
		width: min(520px, 100%);
		padding: 36px 0;
	}
	.badge {
		position: relative;
		display: grid;
		place-items: center;
		width: 104px;
		height: 104px;
		margin-bottom: 40px;
	}
	.face,
	.ring {
		grid-area: 1 / 1;
		width: 100%;
		height: 100%;
		box-sizing: border-box;
		border-radius: 50%;
	}
	.face {
		display: grid;
		place-items: center;
		z-index: 1;
		border: 2px solid var(--tone);
		background: color-mix(in srgb, var(--tone) 16%, var(--surface));
		color: var(--text);
		font-family: var(--font-display);
		font-size: 42px;
		font-weight: 700;
		transition: border-color 0.4s, background 0.4s;
	}
	.face svg {
		width: 50px;
		color: var(--tone);
	}
	.ring {
		border: 1.5px solid var(--tone);
		opacity: 0;
		animation: spread 3.6s ease-out infinite;
	}
	.late {
		animation-delay: 1.8s;
	}
	.approved .ring {
		animation: none;
	}
	@keyframes spread {
		0% {
			transform: scale(1);
			opacity: 0.55;
		}
		100% {
			transform: scale(1.75);
			opacity: 0;
		}
	}
	svg {
		fill: none;
		stroke: currentColor;
		stroke-width: 2.5;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	h1 {
		margin: 0;
		font-size: clamp(32px, 8vw, 46px);
		line-height: 1.1;
		letter-spacing: -0.02em;
	}
	.lead {
		margin: 14px 0 0;
		color: var(--muted-strong);
		font-size: 16px;
		line-height: 1.5;
		text-wrap: balance;
	}
	.who {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		align-items: baseline;
		gap: 2px 10px;
		max-width: 100%;
		box-sizing: border-box;
		margin: 24px 0 0;
		padding: 9px 18px;
		border: 1px solid var(--border2);
		border-radius: 20px;
		background: var(--surface);
		font-size: 14px;
		overflow-wrap: anywhere;
	}
	small {
		color: var(--muted-strong);
		font-size: 12px;
	}
	ol {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		width: 100%;
		margin: 40px 0;
		padding: 0;
		list-style: none;
	}
	li {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 10px;
		color: var(--muted-strong);
		font-size: 13px;
	}
	li + li::before {
		content: '';
		position: absolute;
		top: 12px;
		left: calc(-50% + 20px);
		width: calc(100% - 40px);
		height: 2px;
		border-radius: 2px;
		background: var(--border2);
	}
	li.done + li::before {
		background: var(--tone);
	}
	li i {
		display: grid;
		place-items: center;
		width: 26px;
		height: 26px;
		box-sizing: border-box;
		border: 2px solid var(--border2);
		border-radius: 50%;
	}
	li svg {
		width: 15px;
		stroke-width: 3.5;
	}
	li.done i {
		border-color: var(--tone);
		background: var(--tone);
		color: var(--bg);
	}
	li.now {
		color: var(--text);
		font-weight: 600;
	}
	li.now i {
		border-color: var(--tone);
	}
	li.now i::after {
		content: '';
		width: 10px;
		height: 10px;
		border-radius: 50%;
		background: var(--tone);
		animation: breathe 1.8s ease-in-out infinite;
	}
	@keyframes breathe {
		50% {
			opacity: 0.35;
		}
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 10px;
	}
	.actions .btn {
		padding: 12px 20px;
		font-size: 14px;
	}
	.actions .subtle {
		color: var(--text);
	}
	textarea {
		width: 100%;
		box-sizing: border-box;
		margin-top: 14px;
		resize: none;
	}
	.hint {
		margin: 18px 0 0;
		min-height: 20px;
		color: var(--muted-strong);
		font-size: 13px;
	}
	footer {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		align-items: baseline;
		gap: 10px 26px;
		min-height: 20px;
	}
	.link {
		padding: 0;
		border: 0;
		background: none;
		color: var(--muted-strong);
		font: inherit;
		font-size: 13px;
		text-decoration: underline;
		text-decoration-color: var(--border2);
		text-underline-offset: 4px;
	}
	.link:hover {
		color: var(--text);
	}
	@media (max-width: 480px) {
		.actions {
			flex-direction: column;
			width: 100%;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.ring,
		li.now i::after {
			animation: none;
		}
	}
</style>
