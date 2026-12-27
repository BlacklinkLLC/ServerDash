<script>
	import SideMenu from './SideMenu.svelte';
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
				{ id: 'processes', label: 'Processes', icon: 'Activity', need: 'server.processes', about: 'What is running, and what it uses.' },
				{ id: 'services', label: 'Services', icon: 'Blocks', need: 'services.view', about: 'Programs that systemd runs in the background.' },
				{ id: 'logs', label: 'System logs', icon: 'Document', need: 'server.logs', about: 'Messages from the system and its services.' },
			],
		},
		{
			name: 'Network',
			items: [
				{ id: 'ports', label: 'Open ports', icon: 'RadioTower', need: 'server.processes', about: 'Programs waiting for connections.' },
				{ id: 'network', label: 'Interfaces', icon: 'Ethernet', about: 'Network connections and their traffic.' },
			],
		},
		{
			name: 'Access',
			items: [
				{ id: 'files', label: 'Files', icon: 'Folder', need: 'server.files', about: 'Look through folders, preview and download files.' },
				{ id: 'terminal', label: 'Host shell', icon: 'Terminal', need: 'server.terminal', about: 'A terminal on the server. Leaving this page ends the session.' },
				{ id: 'browser', label: 'Browser', icon: 'Globe', need: 'server.browser', about: 'A web browser that runs on the server, for pages only it can reach.' },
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
</script>

<SideMenu label="Server tools" groups={shown} current={tab} onchoose={(id) => (chosen = id)}>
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
</SideMenu>
