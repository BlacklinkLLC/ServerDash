<script>
	import { onMount } from 'svelte';
	import StatusBadge from '../StatusBadge.svelte';
	import { api } from '../api.js';
	import ContainerForm from './ContainerForm.svelte';
	import { can } from '../access.svelte.js';
	import Icon from '../Icon.svelte';

	let { onchange } = $props();

	let items = $state([]);
	let showForm = $state(false);
	let editing = $state(null);
	let busy = $state(null);
	let error = $state(null);

	async function load() {
		try {
			items = await api.managedContainers();
			error = null;
		} catch (e) {
			error = e.message;
		}
	}

	onMount(load);

	async function run(id, fn) {
		busy = id;
		error = null;
		try {
			await fn();
			await load();
			onchange?.();
		} catch (e) {
			error = e.message;
		} finally {
			busy = null;
		}
	}

	function remove(item) {
		const name = item.adopted ? item.name : `sd-${item.name}`;
		if (!confirm(`Delete ${item.name}? This stops and removes the container ${name}, along with its definition and history here. Its image and named volumes stay.`)) return;
		run(item.id, () => api.deleteManagedContainer(item.id));
	}

	async function save(spec) {
		if (editing) await api.updateManagedContainer(editing.id, spec);
		else await api.createManagedContainer(spec);
		showForm = false;
		editing = null;
		await load();
		onchange?.();
	}

	function beginCreate() {
		editing = null;
		showForm = true;
	}

	function beginEdit(item) {
		editing = item;
		showForm = true;
	}
</script>

<section>
	<div class="section-head">
		<div>
			<h2><Icon name="Package" size={20} /> ServerDash Containers</h2>
			<p class="muted">
				Native-only managed containers. ServerDash keeps the definition, image history, and deploy lifecycle, then runs
				the container through Docker or Podman.
			</p>
		</div>
		{#if can('containers.deploy')}
			<button class="btn primary" onclick={beginCreate}><Icon name="Plus" size={13} /> New managed container</button>
		{/if}
	</div>

	{#if error}
		<p class="error">{error}</p>
	{/if}

	{#if showForm && can('containers.deploy')}
		{#key editing?.id ?? 'new'}
			<div class="editor">
				<ContainerForm
					initial={editing}
					managed={true}
					submitLabel={editing ? 'Save definition' : 'Create definition'}
					onsubmit={save}
					oncancel={() => (showForm = false)}
				/>
			</div>
		{/key}
	{/if}

	{#if items.length === 0}
		<p class="muted empty">No managed containers yet.</p>
	{:else}
		<div class="table-scroll">
		<table class="token-table">
			<thead>
				<tr>
					<th>Name</th>
					<th>Image</th>
					<th>Status</th>
					<th>Ports</th>
					<th>Deploys</th>
					<th></th>
				</tr>
			</thead>
			<tbody>
				{#each items as item (item.id)}
					<tr>
						<td><b>{item.name}</b>{#if item.adopted}<span class="tag">Existing</span>{/if}<br /><span class="muted">{item.adopted ? item.name : `sd-${item.name}`}</span></td>
						<td class="muted">{item.image}</td>
						<td><StatusBadge state={item.status || 'unknown'} /></td>
						<td class="muted">
							{item.ports?.map((p) => `${p.hostPort}:${p.containerPort}/${p.protocol || 'tcp'}`).join(', ') || '—'}
						</td>
						<td class="muted">{item.history?.length ?? 0}</td>
						<td>
							<div class="actions">
								{#if can('containers.deploy')}
									<button class="btn subtle" disabled={busy === item.id} onclick={() => run(item.id, () => api.deployManagedContainer(item.id))}><Icon name="Rocket" size={13} /> Deploy</button>
								{/if}
								{#if can('containers.control')}
									{#if item.status === 'running'}
										<button class="btn subtle" disabled={busy === item.id} onclick={() => run(item.id, () => api.managedContainerAction(item.id, 'stop'))}><Icon name="StopCircle" size={13} /> Stop</button>
										<button class="btn subtle" disabled={busy === item.id} onclick={() => run(item.id, () => api.managedContainerAction(item.id, 'restart'))}><Icon name="Refresh" size={13} /> Restart</button>
									{:else}
										<button class="btn subtle" disabled={busy === item.id} onclick={() => run(item.id, () => api.managedContainerAction(item.id, 'start'))}><Icon name="Play" size={13} /> Start</button>
									{/if}
								{/if}
								{#if can('containers.deploy')}
									<button class="btn subtle" disabled={busy === item.id} onclick={() => run(item.id, () => api.rollbackManagedContainer(item.id))}><Icon name="Undo" size={13} /> Rollback</button>
									<button class="btn subtle" onclick={() => beginEdit(item)}><Icon name="Edit" size={13} /> Edit</button>
								{/if}
								{#if can('containers.delete')}
									<button class="btn danger" disabled={busy === item.id} onclick={() => remove(item)}><Icon name="Trash" size={13} /> Delete</button>
								{/if}
							</div>
						</td>
					</tr>
					{#if item.history?.length}
						<tr class="history">
							<td colspan="6">
								<div class="history-list">
									{#each [...item.history].reverse().slice(0, 5) as entry (entry.id)}
										<span class:failed={entry.status === 'error'}>
											{new Date(entry.at).toLocaleString()} · {entry.action} · {entry.image} · {entry.status}
										</span>
									{/each}
								</div>
							</td>
						</tr>
					{/if}
				{/each}
			</tbody>
		</table>
		</div>
	{/if}
</section>

<style>
	.section-head > div {
		flex: 1 1 260px;
	}
	.section-head {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: flex-start;
		gap: 16px;
		margin-bottom: 12px;
	}
	h2 {
		margin: 0 0 4px;
		font-size: 18px;
	}
	.muted {
		margin: 0;
		color: var(--muted);
		font-size: 12px;
	}
	.editor {
		padding: 16px;
		margin-bottom: 18px;
		border: 1px solid var(--border);
		border-radius: 12px;
		background: var(--sur2);
	}
	.error {
		color: var(--danger);
		font-size: 12px;
	}
	.empty {
		padding: 18px;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.tag {
		display: inline-block;
		margin-left: 6px;
		padding: 2px 6px;
		border-radius: 5px;
		background: var(--accent-soft);
		color: var(--accent);
		font-size: 10px;
	}
	.history td {
		background: var(--sur2);
	}
	.history-list {
		display: flex;
		flex-direction: column;
		gap: 3px;
		font-size: 10px;
		color: var(--muted);
	}
	.history-list .failed {
		color: var(--danger);
	}
</style>
