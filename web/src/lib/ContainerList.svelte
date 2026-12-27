<script>
	import StatusBadge from './StatusBadge.svelte';
	import LogViewer from './LogViewer.svelte';
	import TerminalView from './TerminalView.svelte';
	import NicknameLabel from './NicknameLabel.svelte';
	import { api } from './api.js';
	import { can } from './access.svelte.js';
	import Icon from './Icon.svelte';

	let { containers, onaction, canAdopt = false, managedIds = new Set(), onadopt } = $props();

	let logsFor = $state(null);
	let terminalFor = $state(null);
	let pending = $state(new Set());

	async function run(action, id) {
		pending = new Set([...pending, id]);
		try {
			if (action === 'start') await api.startContainer(id);
			if (action === 'stop') await api.stopContainer(id);
			if (action === 'restart') await api.restartContainer(id);
			if (action === 'adopt') await api.adoptManagedContainer(id);
			if (action === 'remove') await api.removeContainer(id, true);
			if (action === 'adopt') await onadopt?.();
			else onaction?.();
		} finally {
			pending = new Set([...pending].filter((p) => p !== id));
		}
	}
</script>

<section>
	<h2><Icon name="Container" size={20} /> Services</h2>
	<div class="table-scroll">
	<table class="token-table">
		<thead>
			<tr>
				<th>Name</th>
				<th>Status</th>
				<th>Image</th>
				<th>Ports</th>
				<th></th>
			</tr>
		</thead>
		<tbody>
			{#each containers as c (c.id)}
				<tr>
					<td>
						<NicknameLabel
							name={c.name}
							nickname={c.nickname}
							editable={can('containers.control')}
							onsave={async (nick) => {
								await api.setContainerNickname(c.id, nick);
								onaction?.();
							}}
							ondelete={async () => {
								await api.deleteContainerNickname(c.id);
								onaction?.();
							}}
						/>
						{#if managedIds.has(c.id)}
							<span class="tag">Managed</span>
						{/if}
					</td>
					<td><StatusBadge state={c.state} /></td>
					<td class="muted image">{c.image}</td>
					<td class="muted">{c.ports.map((p) => `${p.publicPort || ''}${p.publicPort ? ':' : ''}${p.privatePort}`).join(', ') || '—'}</td>
					<td class="actions">
						{#if can('containers.control')}
							<button class="btn subtle" disabled={pending.has(c.id)} onclick={() => run(c.state === 'running' ? 'stop' : 'start', c.id)}>
								<Icon name={c.state === 'running' ? 'StopCircle' : 'Play'} size={13} /> {c.state === 'running' ? 'Stop' : 'Start'}
							</button>
							<button class="btn subtle" disabled={pending.has(c.id)} onclick={() => run('restart', c.id)}><Icon name="Refresh" size={13} /> Restart</button>
						{/if}
						{#if canAdopt && !managedIds.has(c.id)}
							<button class="btn subtle" disabled={pending.has(c.id)} onclick={() => run('adopt', c.id)}><Icon name="Wrench" size={13} /> Manage</button>
						{/if}
						{#if can('containers.logs')}
							<button class="btn subtle" onclick={() => (logsFor = c)}><Icon name="Document" size={13} /> Logs</button>
						{/if}
						{#if can('containers.terminal') && c.state === 'running'}
							<button class="btn subtle" onclick={() => (terminalFor = c)}><Icon name="Terminal" size={13} /> Terminal</button>
						{/if}
						{#if can('containers.delete')}
							<button class="btn danger" disabled={pending.has(c.id)} onclick={() => confirm(`Remove container ${c.name}?`) && run('remove', c.id)}><Icon name="Trash" size={13} /> Remove</button>
						{/if}
					</td>
				</tr>
			{/each}
		</tbody>
	</table>
	</div>
</section>

{#if logsFor}
	<LogViewer title={logsFor.name} socketUrl={api.containerLogsSocketUrl(logsFor.id)} onclose={() => (logsFor = null)} />
{/if}
{#if terminalFor}
	<TerminalView title={terminalFor.name} socketUrl={api.containerTerminalSocketUrl(terminalFor.id)} onclose={() => (terminalFor = null)} />
{/if}

<style>
	h2 {
		margin: 0 0 12px;
		font-size: 18px;
	}
	.muted {
		color: var(--muted-strong);
	}
	.image {
		min-width: 130px;
		overflow-wrap: anywhere;
	}
	.actions {
		display: flex;
		gap: 6px;
	}
	.actions .btn {
		padding: 8px 10px;
		white-space: nowrap;
	}
	.tag {
		display: inline-block;
		margin-top: 4px;
		padding: 2px 6px;
		border-radius: 5px;
		background: var(--accent-soft);
		color: var(--accent);
		font-size: 10px;
	}
</style>
