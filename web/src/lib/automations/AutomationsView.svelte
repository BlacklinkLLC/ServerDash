<script>
	import Icon from '../Icon.svelte';
	import WorkflowsPanel from './WorkflowsPanel.svelte';
	import ActivityPanel from './ActivityPanel.svelte';
	import ScriptsPanel from './ScriptsPanel.svelte';
	import RulesPanel from './RulesPanel.svelte';
	import { can } from '../access.svelte.js';

	const allTabs = [
		['workflows', 'Workflows', 'Bolt', 'automation.workflows'],
		['activity', 'Activity', 'Clock', 'automation.workflows'],
		['scripts', 'Scripts', 'Script', 'automation.scripts'],
		['rules', 'Built-in rules', 'Settings', 'automation.rules'],
	];
	let tabs = $derived(allTabs.filter((t) => can(t[3])));
	let chosen = $state(null);
	let tab = $derived(tabs.some((t) => t[0] === chosen) ? chosen : tabs[0]?.[0]);
</script>

<section>
	<header>
		<h2><Icon name="Robot" size={20} /> Automations</h2>
		<p class="muted">Workflows run on a schedule, when something happens on the server, or when a webhook is called.</p>
	</header>
	<nav>
		{#each tabs as [key, label, icon] (key)}
			<button class:active={tab === key} onclick={() => (chosen = key)}><Icon name={icon} size={14} /> {label}</button>
		{/each}
	</nav>
	{#if tab === 'workflows'}<WorkflowsPanel />
	{:else if tab === 'activity'}<ActivityPanel />
	{:else if tab === 'scripts'}<ScriptsPanel />
	{:else if tab === 'rules'}<RulesPanel />{/if}
</section>

<style>
	header h2 {
		margin: 0 0 4px;
	}
	.muted {
		color: var(--muted);
		margin: 0 0 14px;
	}
	nav {
		display: flex;
		gap: 4px;
		margin-bottom: 16px;
		overflow-x: auto;
		border-bottom: 1px solid var(--border);
	}
	nav button {
		flex-shrink: 0;
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 8px 14px;
		background: transparent;
		border: 0;
		border-bottom: 2px solid transparent;
		color: var(--muted);
	}
	nav button.active {
		color: var(--text);
		border-bottom-color: var(--accent);
	}
</style>
