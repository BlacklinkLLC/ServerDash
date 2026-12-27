<script>
	// Who has signed in through SSO: waiting for approval first, then linked.
	import { api } from '../api.js';
	import Icon from '../Icon.svelte';

	let { onpeople } = $props();

	let users = $state([]);
	let roles = $state([]);
	let identities = $state([]);
	let error = $state(null);
	let choices = $state({}); // identity id -> a role, or "user:<id>"
	let grantable = $derived(roles.filter((r) => r.grantable));

	export async function load() {
		try {
			[users, identities, { roles }] = await Promise.all([api.users(), api.identities(), api.roles()]);
			onpeople?.(identities);
			error = null;
		} catch (e) {
			error = e.message;
		}
	}
	load();

	async function approve(i) {
		const choice = choices[i.id] ?? 'viewer';
		try {
			await api.approveIdentity(i.id, choice.startsWith('user:') ? { userId: Number(choice.slice(5)) } : { role: choice });
			await load();
		} catch (e) {
			error = e.message;
		}
	}

	async function removeIdentity(i) {
		if (i.userId && !confirm(`Unlink ${label(i)} from "${i.username}"? This signs that account out everywhere.`)) return;
		try {
			await api.deleteIdentity(i.id);
			await load();
		} catch (e) {
			error = e.message;
		}
	}

	const label = (i) => i.email || i.name || i.subject;
</script>

<section class:empty={!error && !identities.length}>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if identities.length}
		<h3><Icon name="Users" size={17} /> People</h3>
		<div class="scroll">
			<table class="token-table">
				<thead>
					<tr>
						<th>Person</th>
						<th>Provider</th>
						<th>Account</th>
						<th></th>
					</tr>
				</thead>
				<tbody>
					{#each identities as i (i.id)}
						<tr>
							<td title={`ID at the provider: ${i.subject}`}>
								{label(i)}
								{#if i.email && !i.emailVerified}<span class="muted">(email not verified)</span>{/if}
							</td>
							<td class="muted">{i.issuer.replace('https://', '')}</td>
							{#if i.userId}
								<td>{i.username}</td>
								<td class="actions"><button class="btn subtle" onclick={() => removeIdentity(i)}><Icon name="NoConnection" size={13} /> Unlink</button></td>
							{:else}
								<td>
									<select aria-label={`Access for ${label(i)}`} value={choices[i.id] ?? 'viewer'} onchange={(e) => (choices[i.id] = e.currentTarget.value)}>
										<optgroup label="New account">
											{#each grantable as r (r.id)}<option value={r.id}>{r.name}</option>{/each}
										</optgroup>
										<optgroup label="Link to existing account">
											{#each users.filter((u) => u.manageable) as u (u.id)}<option value={`user:${u.id}`}>{u.username} ({u.roleName})</option>{/each}
										</optgroup>
									</select>
								</td>
								<td class="actions">
									<button class="btn primary" onclick={() => approve(i)}><Icon name="UserCheck" size={13} /> Approve</button>
									<button class="btn subtle" onclick={() => removeIdentity(i)}><Icon name="UserMinus" size={13} /> Dismiss</button>
								</td>
							{/if}
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</section>

<style>
	section {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.empty {
		display: none;
	}
	h3,
	p {
		margin: 0;
	}
	h3 {
		font-size: 14px;
	}
	select {
		width: 170px;
	}
	.scroll {
		overflow-x: auto;
	}
	.muted {
		color: var(--muted-strong);
	}
	.error {
		color: var(--danger);
		font-size: 13px;
	}
	.actions {
		display: flex;
		gap: 6px;
	}
</style>
