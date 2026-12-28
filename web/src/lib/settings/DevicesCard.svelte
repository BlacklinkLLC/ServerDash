<script>
	import { can } from '../access.svelte.js';
	import { api } from '../api.js';
	import { ago } from '../audit.js';
	import Icon from '../Icon.svelte';
	import { describeDevice, isPhone } from '../twostep.js';

	let sessions = $state(null);
	let access = $state(false);
	let error = $state(null);
	let busy = $state(false);
	let others = $derived((sessions ?? []).filter((s) => !s.current).length);

	async function load() {
		({ sessions, access } = await api.sessions());
	}
	async function run(fn) {
		busy = true;
		error = null;
		try {
			await fn?.();
			await load();
		} catch (e) {
			error = e.message;
		} finally {
			busy = false;
		}
	}
	run();

	const endOthers = () => confirm('Sign out everywhere except in this browser? Terminals that are open there close too.') && run(api.endOtherSessions);
</script>

<div class="set-card">
	<header>
		<h3><Icon name="Laptop" size={17} /> Where you're signed in</h3>
		{#if others > 1}<button class="btn subtle" disabled={busy} onclick={endOthers}><Icon name="Exit" size={13} /> Sign out everywhere else</button>{/if}
	</header>
	{#if error}<p class="set-row error" role="alert">{error}</p>{/if}
	{#each sessions ?? [] as s (s.id)}
		<div class="set-row">
			<Icon name={isPhone(s.agent) ? 'Phone' : 'Desktop'} size={18} />
			<div class="what">
				{describeDevice(s.agent)}
				{#if s.current}<span class="badge-pill success">This one</span>{/if}
				<small>
					{#if s.lastSeen}Last used {ago(s.lastSeen)}{s.ip ? ` from ${s.ip}` : ''}.{/if}
					Signed in {new Date(s.createdAt).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' })}{s.via === 'sso' ? ' with single sign-on' : ''}.
				</small>
			</div>
			{#if !s.current}
				<div class="control"><button class="btn subtle" disabled={busy} aria-label={`Sign out ${describeDevice(s.agent)}`} onclick={() => run(() => api.endSession(s.id))}><Icon name="Exit" size={13} /> Sign out</button></div>
			{/if}
		</div>
	{:else}
		{#if sessions}<p class="set-row muted">No browser is signed in with a password or single sign-on.</p>{/if}
	{/each}
	<p class="set-row muted">
		Don't recognize one? Sign it out, then get a new password: {can('users.manage') ? 'set one under Admin → Users' : 'ask someone who manages users to set one'}.
		{#if access}Cloudflare Access signs you in too. It isn't in this list, and it can sign a device straight back in, so end those sessions in Cloudflare.{/if}
	</p>
</div>

<style>
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
	}
	.error {
		color: var(--danger);
	}
	.badge-pill {
		margin-left: 6px;
	}
</style>
