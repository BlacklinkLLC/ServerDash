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

	async function load() {
		try {
			[users, { roles, permissions }] = await Promise.all([api.users(), api.roles()]);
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
