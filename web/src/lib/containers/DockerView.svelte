<script>
	import { onMount } from 'svelte';
	import { api } from '../api.js';
	import ContainerList from '../ContainerList.svelte';
	import ContainerForm from './ContainerForm.svelte';
	import ImageManager from './ImageManager.svelte';
	import ManagedContainersView from './ManagedContainersView.svelte';
	import { can } from '../access.svelte.js';
	import Icon from '../Icon.svelte';

	let { containers = [], host = null, onaction } = $props();

	let tab = $state('containers');
	let showCreate = $state(false);
	let runtime = $state(null);
	let busy = $state(false);
	let error = $state(null);
	let managedIds = $state(new Set());

	async function loadManagedIds() {
		if (!host?.managedContainers || !can('containers.deploy')) return;
		try {
			const items = await api.managedContainers();
			managedIds = new Set(items.map((item) => item.containerId).filter(Boolean));
		} catch {}
	}

	onMount(() => {
		api.runtime()
			.then((r) => (runtime = r))
			.catch(() => {});
		loadManagedIds();
	});

	async function adopted() {
		await loadManagedIds();
		await onaction?.();
	}

	async function create(spec) {
		busy = true;
		error = null;
		try {
			await api.createContainer(spec);
			showCreate = false;
			await onaction?.();
		} catch (e) {
			error = e.message;
			throw e;
		} finally {
			busy = false;
		}
	}

	const tabs = [
		{ id: 'containers', label: 'Containers', icon: 'Container' },
		{ id: 'images', label: 'Images', icon: 'Stack' },
		{ id: 'managed', label: 'Managed', icon: 'Package' },
	];
</script>

<section>
	<div class="docker-head">
		<div>
			<h2>{runtime?.name ?? 'Docker / Podman'}</h2>
			<p class="muted">{runtime?.version ? `Engine ${runtime.version}` : 'Container runtime'}</p>
		</div>
		{#if can('containers.deploy') && tab === 'containers'}
			<button class="btn primary" onclick={() => (showCreate = !showCreate)}>
				<Icon name={showCreate ? 'Minus' : 'Plus'} size={13} /> {showCreate ? 'Close form' : 'New container'}
			</button>
		{/if}
	</div>

	<div class="tabs" role="tablist" aria-label="Docker views">
		{#each tabs as item (item.id)}
			{#if item.id !== 'managed' || (host?.managedContainers && can('containers.deploy'))}
				<button
					class:active={tab === item.id}
					role="tab"
					aria-selected={tab === item.id}
					onclick={() => (tab = item.id)}
				>
					<Icon name={item.icon} size={14} /> {item.label}
				</button>
			{/if}
		{/each}
	</div>

	{#if error}
		<p class="error">{error}</p>
	{/if}

	{#if tab === 'containers'}
		{#if showCreate && can('containers.deploy')}
			<div class="editor">
				<ContainerForm submitLabel="Create container" {busy} onsubmit={create} oncancel={() => (showCreate = false)} />
			</div>
		{/if}
		<ContainerList
			{containers}
			{managedIds}
			canAdopt={can('containers.deploy') && host?.managedContainers}
			onadopt={adopted}
			{onaction}
		/>
	{:else if tab === 'images'}
		<ImageManager onchange={onaction} />
	{:else if tab === 'managed'}
		<ManagedContainersView onchange={onaction} />
	{/if}
</section>

<style>
	h2 {
		margin: 0 0 4px;
		font-size: 18px;
	}
	.docker-head {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		gap: 16px;
		margin-bottom: 14px;
	}
	.muted {
		margin: 0;
		color: var(--muted);
		font-size: 12px;
	}
	.tabs {
		display: inline-flex;
		gap: 4px;
		padding: 3px;
		margin-bottom: 16px;
		border: 1px solid var(--border);
		border-radius: 10px;
		background: var(--sur2);
	}
	.tabs button {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 7px 14px;
		border: none;
		border-radius: 7px;
		background: none;
		color: var(--muted);
		font-family: var(--font-sans);
		font-size: 12px;
	}
	.tabs button.active {
		background: var(--accent-soft);
		color: var(--accent);
		font-weight: 600;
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
</style>
