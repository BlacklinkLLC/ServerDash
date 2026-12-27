<script>
	import './tools/tools.css';
	import { api } from './api.js';
	import { can } from './access.svelte.js';
	import Icon from './Icon.svelte';
	import TerminalView from './TerminalView.svelte';
	import ProcessesPanel from './tools/ProcessesPanel.svelte';
	import PortsPanel from './tools/PortsPanel.svelte';
	import NetworkPanel from './tools/NetworkPanel.svelte';
	import ServicesPanel from './tools/ServicesPanel.svelte';
	import JournalViewer from './tools/JournalViewer.svelte';
	import FileBrowser from './tools/FileBrowser.svelte';
	import TestRunnerPanel from './tools/TestRunnerPanel.svelte';
	import BrowserPanel from './tools/BrowserPanel.svelte';

	let { snapshot = null, refreshSeconds = 5, host = null } = $props();

	const groups = [
		{
			name: 'System',
			items: [
				{ id: 'processes', label: 'Processes', icon: 'CPU', need: 'server.processes', about: 'What is running, and what it uses.' },
				{ id: 'services', label: 'Services', icon: 'Server', need: 'services.view', about: 'Programs that systemd runs in the background.' },
				{ id: 'logs', label: 'System logs', icon: 'Document', need: 'server.logs', about: 'Messages from the system and its services.' },
			],
		},
		{
			name: 'Network',
			items: [
				{ id: 'ports', label: 'Open ports', icon: 'Connect', need: 'server.processes', about: 'Programs waiting for connections.' },
				{ id: 'network', label: 'Interfaces', icon: 'Ethernet', about: 'Network connections and their traffic.' },
			],
		},
		{
			name: 'Access',
			items: [
				{ id: 'files', label: 'Files', icon: 'Folder', need: 'server.files', about: 'Look through folders, preview and download files.' },
				{ id: 'terminal', label: 'Host shell', icon: 'Terminal', need: 'server.terminal', about: 'A terminal on the server. Leaving this page ends the session.' },
				{ id: 'browser', label: 'Browser', icon: 'Browser', need: 'server.browser', about: 'A web browser that runs on the server, for pages only it can reach.' },
				{ id: 'tests', label: 'Tests', icon: 'Beaker', need: 'automation.scripts', about: 'Run a command or a saved script and see if it passes.' },
			],
		},
	];
	let shown = $derived(groups.map((g) => ({ ...g, items: g.items.filter((t) => !t.need || can(t.need)) })).filter((g) => g.items.length));
	let tools = $derived(shown.flatMap((g) => g.items));
	let chosen = $state(null);
	// Falls back to the first tool when the chosen one isn't allowed.
	let tool = $derived(tools.find((t) => t.id === chosen) ?? tools[0]);
	let tab = $derived(tool.id);

	// On a phone the menu scrolls sideways, so keep the chosen tool in view.
	function choose(e, id) {
		chosen = id;
		e.currentTarget.scrollIntoView({ block: 'nearest', inline: 'center' });
	}
</script>

<section class="tools">
	<nav aria-label="Server tools">
		{#each shown as g (g.name)}
			<div class="group">
				<span class="group-name">{g.name}</span>
				{#each g.items as t (t.id)}
					<button aria-current={tab === t.id ? 'page' : undefined} onclick={(e) => choose(e, t.id)}><Icon name={t.icon} size={16} /> {t.label}</button>
				{/each}
			</div>
		{/each}
	</nav>

	<div class="content">
		<header>
			<h2>{tool.label}</h2>
			<p class="muted">{tool.about}</p>
		</header>

		{#if tab === 'processes'}
			<ProcessesPanel {snapshot} {refreshSeconds} />
		{:else if tab === 'ports'}
			<PortsPanel {refreshSeconds} />
		{:else if tab === 'network'}
			<NetworkPanel {refreshSeconds} />
		{:else if tab === 'files'}
			<FileBrowser />
		{:else if tab === 'terminal'}
			{#if host?.deployment === 'container'}
				<div class="panel note">
					<Icon name="Information" size={18} />
					<div>
						<b>Container install</b>
						<p class="muted">
							The host shell changes root into <code>SERVERDASH_HOST_ROOT</code>. It needs a writable host mount and CAP_SYS_CHROOT; native installs open a shell directly.
						</p>
					</div>
				</div>
			{/if}
			<TerminalView title="Host shell" socketUrl={api.hostTerminalSocketUrl()} inline />
		{:else if tab === 'tests'}
			<TestRunnerPanel />
		{:else if tab === 'browser'}
			<BrowserPanel />
		{:else if host && !host.systemd}
			<div class="panel note">
				<Icon name="Information" size={18} />
				<div>
					<b>Needs a native install</b>
					<p class="muted">
						Managing host services and reading the system journal needs ServerDash running directly on a systemd host. This one is
						running {host.deployment === 'container' ? 'in a container' : 'without systemd'}. Reinstall with
						<code>install.sh --runtime native</code> to turn these on.
					</p>
				</div>
			</div>
		{:else if tab === 'services'}
			<ServicesPanel />
		{:else}
			<JournalViewer />
		{/if}
	</div>
</section>

<style>
	.tools {
		display: grid;
		grid-template-columns: 200px minmax(0, 1fr);
		gap: 32px;
		align-items: start;
	}
	nav {
		position: sticky;
		top: 24px;
		display: grid;
		gap: 20px;
	}
	.group {
		display: grid;
		gap: 2px;
	}
	.group-name {
		padding: 0 12px 6px;
		color: var(--muted);
		font-size: 12px;
	}
	nav button {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 9px 12px;
		border: 0;
		border-radius: 10px;
		background: none;
		color: var(--muted-strong);
		font-size: 13px;
		text-align: left;
		white-space: nowrap;
	}
	nav button:hover {
		background: var(--sur2);
	}
	nav button[aria-current] {
		background: var(--accent-soft);
		color: var(--text);
		font-weight: 500;
	}
	nav button[aria-current] :global(.icon) {
		color: var(--accent);
	}
	.content {
		min-width: 0;
	}
	header {
		margin-bottom: 18px;
	}
	h2 {
		margin: 0;
		font-size: 22px;
	}
	header p {
		margin: 5px 0 0;
		font-size: 13px;
	}
	@media (max-width: 900px) {
		.tools {
			grid-template-columns: minmax(0, 1fr);
			gap: 18px;
		}
		nav {
			position: static;
			display: flex;
			gap: 6px;
			margin: 0 -24px;
			padding: 2px 24px;
			overflow-x: auto;
			scrollbar-width: none;
		}
		.group {
			display: flex;
			gap: 6px;
		}
		.group-name {
			display: none;
		}
		nav button {
			min-height: 40px;
			border: 1px solid var(--border);
			background: var(--surface);
		}
	}
</style>
