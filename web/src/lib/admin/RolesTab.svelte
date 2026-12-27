<script>
	import { api } from '../api.js';
	import { can } from '../access.svelte.js';
	import { byArea, isPowerful, togglePermission } from '../roles.js';
	import Icon from '../Icon.svelte';

	let roles = $state([]);
	let permissions = $state([]);
	let editing = $state(null); // { id?, name, description, permissions, readonly }
	let busy = $state(false);
	let error = $state(null);
	let areas = $derived(byArea(permissions));

	async function load() {
		try {
			({ roles, permissions } = await api.roles());
			error = null;
		} catch (e) {
			error = e.message;
		}
	}
	load();

	function open(role, changes = {}) {
		error = null;
		editing = { id: role.id, name: role.name, description: role.description, permissions: [...role.permissions], readonly: !role.editable, ...changes };
	}

	const create = () => open({ name: '', description: '', permissions: [], editable: true });

	// A copy can only include what you have yourself.
	const copy = (role) => open(role, { id: undefined, name: `${role.name} copy`, permissions: role.permissions.filter((p) => can(p)), readonly: false });

	async function save(e) {
		e.preventDefault();
		busy = true;
		const { id, name, description, permissions } = editing;
		try {
			await (id ? api.updateRole(id, { name, description, permissions }) : api.createRole({ name, description, permissions }));
			editing = null;
			await load();
		} catch (e) {
			error = e.message;
		} finally {
			busy = false;
		}
	}

	async function remove(role) {
		if (!confirm(`Delete the role "${role.name}"?`)) return;
		try {
			await api.deleteRole(role.id);
			await load();
		} catch (e) {
			error = e.message;
		}
	}
</script>

<div class="tab">
	{#if error}<p class="error" role="alert">{error}</p>{/if}

	{#if editing}
		<form onsubmit={save}>
			<h3>{editing.readonly ? editing.name : editing.id ? 'Edit role' : 'New role'}</h3>
			{#if editing.readonly}
				<p class="muted">{editing.description}</p>
			{:else}
				<label>Name <input bind:value={editing.name} maxlength="40" required /></label>
				<label>Description <input bind:value={editing.description} maxlength="200" placeholder="Optional" /></label>
			{/if}
			<p class="muted">Everyone who can sign in sees the dashboard's system metrics and plugin widgets.</p>
			<div class="areas">
				{#each areas as area (area.name)}
					<fieldset class="panel">
						<legend>{area.name}</legend>
						{#each area.items as p (p.id)}
							{@const on = editing.permissions.includes(p.id)}
							<label class="permission" title={can(p.id) ? undefined : "You don't have this permission, so you can't give it to others"}>
								<input
									type="checkbox"
									checked={on}
									disabled={editing.readonly || !can(p.id)}
									onchange={(e) => (editing.permissions = togglePermission(editing.permissions, p.id, e.currentTarget.checked))}
								/>
								<span>
									{p.label}
									{#if p.risk}<small class:warn={on}>{p.risk}</small>{/if}
								</span>
							</label>
						{/each}
					</fieldset>
				{/each}
			</div>
			<div class="actions">
				{#if editing.readonly}
					<button class="btn subtle" type="button" onclick={() => (editing = null)}>Back</button>
				{:else}
					<button class="btn primary" type="submit" disabled={busy}><Icon name="Save" size={13} /> Save role</button>
					<button class="btn subtle" type="button" onclick={() => (editing = null)}>Cancel</button>
				{/if}
			</div>
		</form>
	{:else}
		<div class="head">
			<p class="muted">A role is a set of permissions. Changes apply right away to everyone who has it.</p>
			<button class="btn primary" onclick={create}><Icon name="Plus" size={13} /> New role</button>
		</div>
		<div class="sheet scroll">
			<table>
				<thead>
					<tr><th class="role">Role</th><th>What it's for</th><th class="people num">People</th><th class="does"></th></tr>
				</thead>
				<tbody>
					{#each roles as role (role.id)}
						<tr>
							<td class="name">{role.name}{#if !role.builtIn}<span class="badge-pill accent">custom</span>{/if}</td>
							<td class="muted">
								{role.description}
								{#if isPowerful(role, permissions)}<small class="warn">Can lead to control of the server.</small>{/if}
							</td>
							<td class="num">{role.users}</td>
							<td>
								<div class="row-actions">
									<button class="btn subtle" onclick={() => open(role)}><Icon name={role.editable ? 'Edit' : 'Eye'} size={13} /> {role.editable ? 'Edit' : 'View'}</button>
									<button class="btn subtle" onclick={() => copy(role)}><Icon name="Copy" size={13} /> Copy</button>
									{#if role.editable}
										<button class="btn danger" disabled={role.users > 0} title={role.users ? 'Give these people another role first' : undefined} onclick={() => remove(role)}><Icon name="Trash" size={13} /> Delete</button>
									{/if}
								</div>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</div>

<style>
	.tab,
	form {
		display: flex;
		flex-direction: column;
		gap: 14px;
	}
	h3,
	p {
		margin: 0;
	}
	h3 {
		font-size: 16px;
	}
	.head {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 12px;
	}
	.scroll {
		overflow-x: auto;
	}
	.scroll table {
		min-width: 640px;
	}
	.role {
		width: 170px;
	}
	.people {
		width: 80px;
	}
	.does {
		width: 220px;
	}
	.muted {
		color: var(--muted-strong);
		font-size: 13px;
	}
	.error {
		color: var(--danger);
		font-size: 13px;
	}
	.name {
		white-space: nowrap;
	}
	.badge-pill {
		margin-left: 8px;
	}
	form > label {
		display: grid;
		gap: 5px;
		max-width: 480px;
		font-size: 13px;
	}
	.areas {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(290px, 1fr));
		gap: 12px;
	}
	fieldset {
		margin: 0;
		min-width: 0;
	}
	legend {
		padding: 0 6px;
		font-size: 13px;
		font-weight: 600;
	}
	.permission {
		display: flex;
		align-items: flex-start;
		gap: 9px;
		padding: 5px 0;
		font-size: 13px;
	}
	.permission input {
		margin-top: 2px;
		flex: none;
	}
	small {
		display: block;
		margin-top: 2px;
		color: var(--muted-strong);
	}
	small.warn {
		color: var(--warning);
	}
	.actions {
		display: flex;
		gap: 6px;
	}
</style>
