<script>
	import { api } from '../api.js';
	import { isPowerful } from '../roles.js';

	let { currentUserId } = $props();

	let users = $state([]);
	let roles = $state([]);
	let permissions = $state([]);
	let grantable = $derived(roles.filter((r) => r.grantable));
	let newRoleInfo = $derived(roles.find((r) => r.id === newRole));
	let error = $state(null);
	let newUsername = $state('');
	let newPassword = $state('');
	let newRole = $state('viewer');
	let resettingFor = $state(null);
	let resetPassword = $state('');

	let identities = $state([]);
	let choices = $state({}); // identity id -> a role, or "user:<id>"

	async function load() {
		try {
			[users, identities, { roles, permissions }] = await Promise.all([api.users(), api.identities(), api.roles()]);
			error = null;
		} catch (e) {
			error = e.message;
		}
	}
	load();

	async function createUser(e) {
		e.preventDefault();
		try {
			await api.createUser(newUsername, newPassword, newRole);
			newUsername = '';
			newPassword = '';
			newRole = 'viewer';
			await load();
		} catch (e) {
			error = e.message;
		}
	}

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

	async function setRole(u, select) {
		const role = roles.find((r) => r.id === select.value);
		if (isPowerful(role, permissions) && !confirm(`Make ${u.username} ${role.name}? This role can lead to control of the server.`)) {
			select.value = u.role;
			return;
		}
		try {
			await api.setUserRole(u.id, role.id);
			await load();
		} catch (e) {
			select.value = u.role;
			error = e.message;
		}
	}

	async function submitReset(e) {
		e.preventDefault();
		try {
			await api.setUserPassword(resettingFor.id, resetPassword);
			resettingFor = null;
			resetPassword = '';
		} catch (e) {
			error = e.message;
		}
	}

	async function remove(u) {
		if (!confirm(`Delete user "${u.username}"? This can't be undone.`)) return;
		try {
			await api.deleteUser(u.id);
			await load();
		} catch (e) {
			error = e.message;
		}
	}
</script>

<div class="tab">
	{#if error}
		<p class="error">{error}</p>
	{/if}

	<table class="token-table">
		<thead>
			<tr>
				<th>Username</th>
				<th>Role</th>
				<th>Created</th>
				<th></th>
			</tr>
		</thead>
		<tbody>
			{#each users as u (u.id)}
				<tr>
					<td>{u.username}</td>
					<td>
						{#if u.id === currentUserId}
							<span class="muted">{u.roleName} (you)</span>
						{:else if !u.manageable}
							<span class="muted" title="This account has permissions you don't have">{u.roleName}</span>
						{:else}
							<select aria-label={`Role of ${u.username}`} value={u.role} onchange={(e) => setRole(u, e.currentTarget)}>
								{#each grantable as r (r.id)}<option value={r.id}>{r.name}</option>{/each}
							</select>
						{/if}
					</td>
					<td class="muted">{new Date(u.createdAt).toLocaleDateString()}</td>
					<td class="actions">
						{#if u.manageable}
							<button class="btn subtle" onclick={() => (resettingFor = u)}>Reset password</button>
						{/if}
						{#if u.manageable && u.id !== currentUserId}
							<button class="btn danger" onclick={() => remove(u)}>Delete</button>
						{/if}
					</td>
				</tr>
			{/each}
		</tbody>
	</table>

	{#if resettingFor}
		<form class="inline-form" onsubmit={submitReset}>
			<span>New password for <strong>{resettingFor.username}</strong>:</span>
			<input type="password" bind:value={resetPassword} minlength="8" required autofocus />
			<button class="btn primary" type="submit">Set</button>
			<button class="btn subtle" type="button" onclick={() => (resettingFor = null)}>Cancel</button>
		</form>
	{/if}

	{#if identities.length}
		<h3>Single sign-on</h3>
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
							<td class="actions"><button class="btn subtle" onclick={() => removeIdentity(i)}>Unlink</button></td>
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
								<button class="btn primary" onclick={() => approve(i)}>Approve</button>
								<button class="btn subtle" onclick={() => removeIdentity(i)}>Dismiss</button>
							</td>
						{/if}
					</tr>
				{/each}
			</tbody>
		</table>
	{/if}

	<h3>Add user</h3>
	<form class="inline-form" onsubmit={createUser}>
		<input placeholder="Username" bind:value={newUsername} minlength="3" required />
		<input type="password" placeholder="Password" bind:value={newPassword} minlength="8" required />
		<select aria-label="Role" bind:value={newRole}>
			{#each grantable as r (r.id)}<option value={r.id}>{r.name}</option>{/each}
		</select>
		<button class="btn primary" type="submit">Create</button>
	</form>
	{#if newRoleInfo}
		<p class="hint">
			{newRoleInfo.description}
			{#if isPowerful(newRoleInfo, permissions)}<span class="warn">Can lead to control of the server.</span>{/if}
		</p>
	{/if}
</div>

<style>
	.tab {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	h3 {
		margin: 0;
		font-size: 14px;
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
	.hint {
		margin: -8px 0 0;
		color: var(--muted-strong);
		font-size: 13px;
	}
	.warn {
		color: var(--warning);
	}
	.inline-form {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px;
		font-size: 13px;
	}
</style>
