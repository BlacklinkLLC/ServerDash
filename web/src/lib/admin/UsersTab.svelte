<script>
	import { api } from '../api.js';
	import Avatar from '../Avatar.svelte';
	import Icon from '../Icon.svelte';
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
	let adding = $state(false);
	let q = $state('');
	let shown = $derived(users.filter((u) => `${u.username} ${u.roleName}`.toLowerCase().includes(q.trim().toLowerCase())));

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
			adding = false;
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

	async function run(question, fn) {
		if (!confirm(question)) return;
		try {
			await fn();
			await load();
		} catch (e) {
			error = e.message;
		}
	}
	const signOut = (u) => run(`Sign ${u.username} out on every device? They can sign in again with their password.`, () => api.endUserSessions(u.id));
	const removeTwoStep = (u) => run(`Turn off two-step sign-in for ${u.username}? Only do this if you're sure it's them who asked: their password alone will be enough.`, () => api.removeUserTwoStep(u.id));

	async function removePicture(u) {
		if (!confirm(`Remove the picture of ${u.username}?`)) return;
		try {
			await api.removeUserAvatar(u.id);
			await load();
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

<div class="stack">
	{#if error}
		<p class="error">{error}</p>
	{/if}

	<div class="toolbar">
		{#if users.length > 6}
			<div class="search grow"><Icon name="Search" size={15} /><input type="search" placeholder="Find a user" aria-label="Find a user" bind:value={q} /></div>
		{:else}
			<span class="grow muted">{users.length === 1 ? 'Just you so far.' : ''}</span>
		{/if}
		{#if !adding}<button class="btn primary" onclick={() => (adding = true)}><Icon name="UserPlus" size={15} /> Add user</button>{/if}
	</div>

	{#if adding}
		<form class="set-card" onsubmit={createUser}>
			<header><h3><Icon name="UserPlus" size={17} /> Add user</h3></header>
			<div class="pad fields">
				<label>Username <input bind:value={newUsername} minlength="3" autocomplete="off" required /></label>
				<label>Password <input type="password" bind:value={newPassword} minlength="8" autocomplete="new-password" required /></label>
				<label>
					Role
					<select bind:value={newRole}>
						{#each grantable as r (r.id)}<option value={r.id}>{r.name}</option>{/each}
					</select>
				</label>
				{#if newRoleInfo}
					<p class="hint">
						{newRoleInfo.description}
						{#if isPowerful(newRoleInfo, permissions)}<span class="warn">Can lead to control of the server.</span>{/if}
					</p>
				{/if}
				<div class="buttons">
					<button class="btn primary" type="submit"><Icon name="UserPlus" size={13} /> Create</button>
					<button class="btn subtle" type="button" onclick={() => (adding = false)}>Cancel</button>
				</div>
			</div>
		</form>
	{/if}

	<div class="set-card">
		{#each shown as u (u.id)}
			<div class="set-row">
				<Avatar user={u} size={34} />
				<div class="what">{u.username}{#if u.id === currentUserId}&nbsp;<span class="muted">(you)</span>{/if}{#if u.twoStep}<span class="badge-pill success two">Two-step</span>{/if} <small>Added {new Date(u.createdAt).toLocaleDateString()}</small></div>
				<div class="control">
					{#if u.id === currentUserId || !u.manageable}
						<span class="muted" title={u.manageable ? undefined : "This account has permissions you don't have"}>{u.roleName}</span>
					{:else}
						<select aria-label={`Role of ${u.username}`} value={u.role} onchange={(e) => setRole(u, e.currentTarget)}>
							{#each grantable as r (r.id)}<option value={r.id}>{r.name}</option>{/each}
						</select>
					{/if}
					{#if u.manageable}
						<button class="btn subtle" onclick={() => ((resettingFor = u), (resetPassword = ''))}><Icon name="Key" size={13} /> Reset password</button>
					{/if}
					{#if u.manageable && u.id !== currentUserId}
						<button class="btn subtle" onclick={() => signOut(u)}><Icon name="Exit" size={13} /> Sign out</button>
						{#if u.twoStep}<button class="btn subtle" onclick={() => removeTwoStep(u)}><Icon name="TwoFA" size={13} /> Turn off two-step</button>{/if}
					{/if}
					{#if u.manageable && u.avatarUrl && u.id !== currentUserId}
						<button class="btn subtle" onclick={() => removePicture(u)}><Icon name="Picture" size={13} /> Remove picture</button>
					{/if}
					{#if u.manageable && u.id !== currentUserId}
						<button class="btn danger" onclick={() => remove(u)}><Icon name="Trash" size={13} /> Delete</button>
					{/if}
				</div>
			</div>
			{#if resettingFor?.id === u.id}
				<form class="set-row reset" onsubmit={submitReset}>
					<label class="what" for="new-password">New password for {u.username}</label>
					<div class="control">
						<!-- svelte-ignore a11y_autofocus -->
						<input id="new-password" type="password" bind:value={resetPassword} minlength="8" autocomplete="new-password" required autofocus />
						<button class="btn primary" type="submit">Set</button>
						<button class="btn subtle" type="button" onclick={() => (resettingFor = null)}>Cancel</button>
					</div>
				</form>
			{/if}
		{:else}
			{#if users.length}<p class="set-row muted">Nobody matches.</p>{/if}
		{/each}
	</div>
</div>

<style>
	.stack .toolbar {
		margin: 0;
	}
	.two {
		margin-left: 6px;
	}
	.reset {
		background: var(--sur2);
	}
	.fields {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
		gap: 14px;
	}
	.fields label {
		display: grid;
		gap: 6px;
		color: var(--muted-strong);
		font-size: 12px;
	}
	.fields :is(.hint, .buttons) {
		grid-column: 1 / -1;
	}
	.hint {
		color: var(--muted-strong);
		font-size: 13px;
	}
	.warn {
		color: var(--warning);
	}
	.buttons {
		display: flex;
		gap: 8px;
	}
</style>
