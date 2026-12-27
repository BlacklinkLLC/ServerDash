<script>
	import Gauge from './charts/Gauge.svelte';
	import Icon from './Icon.svelte';
	import AreaChart from './charts/AreaChart.svelte';
	import RangeSwitch from './charts/RangeSwitch.svelte';
	import PluginWidget from './plugins/PluginWidget.svelte';
	import LogViewer from './LogViewer.svelte';
	import { api } from './api.js';
	import { overallHealth, unhealthyContainers } from './health.js';
	import { formatBytes, formatUptime, formatPercent, formatRate, statusFor, statusLabel } from './format.js';
	import { can } from './access.svelte.js';

	let { snapshot, runtime, history = [], containers = [], processes = null, settings, widgetLayout = [], pluginWidgets = [], range = '1h', onrange, onnavigate } = $props();

	let warn = $derived(settings?.warnThreshold ?? 75);
	let crit = $derived(settings?.critThreshold ?? 90);
	let items = $derived(widgetLayout.filter((item) => item.enabled));

	const widthClass = (width) => (width === 'full' ? 'span-full' : width === 'third' ? 'span-third' : 'span-half');
	const pluginFor = (id) => pluginWidgets.find((item) => item.id === id);

	let hottestDisk = $derived(
		snapshot?.disks?.length ? snapshot.disks.reduce((a, b) => (b.usedPercent > a.usedPercent ? b : a)) : null,
	);
	let latest = $derived(history.at(-1));

	let health = $derived(overallHealth(snapshot, containers, warn, crit));
	let unhealthy = $derived(unhealthyContainers(containers));
	let running = $derived(containers.filter((c) => c.state === 'running').length);
	let stopped = $derived(containers.length - running);
	let logsFor = $state(null);

	// One line per volume, for the four fullest.
	const volumeColors = ['var(--accent)', 'var(--blue)', 'var(--success)', 'var(--muted-strong)'];
	let volumeSeries = $derived(
		[...(snapshot?.disks ?? [])]
			.sort((a, b) => b.usedPercent - a.usedPercent)
			.slice(0, volumeColors.length)
			.map((d, i) => ({ key: d.path, label: d.path, color: volumeColors[i] })),
	);
	let volumePoints = $derived(history.filter((p) => p.disks).map((p) => ({ at: p.at, ...p.disks })));

	const pctFmt = (v) => `${v.toFixed(1)}%`;
</script>

<section class="overview">
	<div class="widget-grid">
		{#each items as item (item.id)}
			{#if item.id === 'health'}
				<div class={widthClass(item.width)}>
					<div class="hero">
						<div class="identity">
							<div class="eyebrow">
								<span class="status-dot {health.level}"></span>
								{statusLabel[health.level]}
								{#if health.reasons.length}<span class="reasons">· {health.reasons.join(' · ')}</span>{/if}
								{#if health.unhealthy.length === 1}
									<span class="reasons">· <button class="sick" disabled={!can('containers.logs')} title="Show logs for {health.unhealthy[0].name}" onclick={() => (logsFor = health.unhealthy[0])}>1 unhealthy container</button></span>
								{:else if health.unhealthy.length}
									<span class="reasons">
										· {health.unhealthy.length} unhealthy containers:
										{#each health.unhealthy as c, i (c.id)}{i ? ', ' : ''}<button class="sick" disabled={!can('containers.logs')} title="Show logs for {c.name}" onclick={() => (logsFor = c)}>{c.nickname || c.name}</button>{/each}
									</span>
								{/if}
							</div>
							<h2>{snapshot?.hostname ?? 'Server'}</h2>
							<div class="facts">
								{#if snapshot?.platform}<span>{snapshot.platform}</span>{/if}
								{#if snapshot?.kernelVersion}<span>Kernel {snapshot.kernelVersion}</span>{/if}
								{#if snapshot?.arch}<span>{snapshot.arch}</span>{/if}
								{#if runtime}<span>{runtime.name} {runtime.version}</span>{/if}
							</div>
						</div>
						<div class="hero-stats">
							<div><span class="k"><Icon name="Clock" size={12} /> Uptime</span><span class="v">{formatUptime(snapshot?.uptimeSeconds)}</span></div>
							<div>
								<span class="k"><Icon name="Speedometer" size={12} /> Load</span>
								<span class="v">{snapshot ? snapshot.loadAvg1.toFixed(2) : '—'}</span>
								<span class="sub">{snapshot ? `${snapshot.loadAvg5.toFixed(2)} · ${snapshot.loadAvg15.toFixed(2)}` : ''}</span>
							</div>
							<div><span class="k"><Icon name="List" size={12} /> Processes</span><span class="v">{snapshot?.processCount ?? '—'}</span></div>
							<div>
								<span class="k"><Icon name="Globe" size={12} /> Network</span>
								<span class="v small">↓ {formatRate(latest?.rx ?? 0)}</span>
								<span class="sub">↑ {formatRate(latest?.tx ?? 0)}</span>
							</div>
						</div>
					</div>
				</div>
			{:else if item.id === 'gauges'}
				<div class="panel {widthClass(item.width)}">
					<div class="gauges">
						<Gauge label="CPU" percent={snapshot?.cpuPercent} detail={snapshot ? `${snapshot.cpuCores} cores` : ''} {warn} {crit} />
						<Gauge
							label="Memory"
							percent={snapshot?.memUsedPercent}
							detail={snapshot ? `${formatBytes(snapshot.memUsedBytes)} / ${formatBytes(snapshot.memTotalBytes)}` : ''}
							{warn}
							{crit}
						/>
						<Gauge
							label="Swap"
							percent={snapshot?.swapTotalBytes ? snapshot.swapPercent : null}
							detail={snapshot?.swapTotalBytes ? `${formatBytes(snapshot.swapUsedBytes)} / ${formatBytes(snapshot.swapTotalBytes)}` : 'No swap'}
							{warn}
							{crit}
						/>
						<Gauge
							label="Fullest disk"
							percent={hottestDisk?.usedPercent}
							detail={hottestDisk ? `${hottestDisk.path} · ${formatBytes(hottestDisk.totalBytes - hottestDisk.usedBytes)} free` : ''}
							{warn}
							{crit}
						/>
					</div>
				</div>
			{:else if item.id === 'cpuChart'}
				<div class="panel {widthClass(item.width)}">
					<div class="panel-title"><span class="pt"><Icon name="CPU" size={14} /> CPU usage</span> <span class="now">{formatPercent(snapshot?.cpuPercent)}</span> <RangeSwitch value={range} onchange={onrange} /></div>
					<AreaChart {range} points={history} series={[{ key: 'cpu', label: 'CPU', color: 'var(--accent)' }]} max={100} format={pctFmt} />
				</div>
			{:else if item.id === 'memChart'}
				<div class="panel {widthClass(item.width)}">
					<div class="panel-title"><span class="pt"><Icon name="RAM" size={14} /> Memory usage</span> <span class="now">{formatPercent(snapshot?.memUsedPercent)}</span> <RangeSwitch value={range} onchange={onrange} /></div>
					<AreaChart {range} points={history} series={[{ key: 'mem', label: 'Memory', color: 'var(--accent)' }]} max={100} format={pctFmt} />
				</div>
			{:else if item.id === 'netChart'}
				<div class="panel {widthClass(item.width)}">
					<div class="panel-title">
						<span class="pt"><Icon name="Ethernet" size={14} /> Network throughput</span>
						<span class="legend">
							<span><i style="background: var(--accent)"></i>Download {formatRate(latest?.rx ?? 0)}</span>
							<span><i style="background: var(--blue)"></i>Upload {formatRate(latest?.tx ?? 0)}</span>
						</span>
						<RangeSwitch value={range} onchange={onrange} />
					</div>
					<AreaChart
						{range}
						points={history}
						series={[
							{ key: 'rx', label: 'Download', color: 'var(--accent)' },
							{ key: 'tx', label: 'Upload', color: 'var(--blue)' },
						]}
						format={formatRate}
						height={140}
					/>
				</div>
			{:else if item.id === 'diskChart'}
				<div class="panel {widthClass(item.width)}">
					<div class="panel-title">
						<span class="pt"><Icon name="Activity" size={14} /> Disk activity</span>
						<span class="legend">
							<span><i style="background: var(--accent)"></i>Read {formatRate(latest?.read ?? 0)}</span>
							<span><i style="background: var(--blue)"></i>Write {formatRate(latest?.write ?? 0)}</span>
						</span>
						<RangeSwitch value={range} onchange={onrange} />
					</div>
					<AreaChart
						{range}
						points={history}
						series={[
							{ key: 'read', label: 'Read', color: 'var(--accent)' },
							{ key: 'write', label: 'Write', color: 'var(--blue)' },
						]}
						format={formatRate}
					/>
				</div>
			{:else if item.id === 'volumeChart'}
				<div class="panel {widthClass(item.width)}">
					<div class="panel-title">
						<span class="pt"><Icon name="Folder" size={14} /> Disk space</span>
						<span class="legend">
							{#each volumeSeries as s (s.key)}<span><i style="background: {s.color}"></i>{s.label}</span>{/each}
						</span>
						<RangeSwitch value={range} onchange={onrange} />
					</div>
					<AreaChart {range} points={volumePoints} series={volumeSeries} max={100} format={pctFmt} />
				</div>
			{:else if item.id === 'cores' && snapshot?.perCoreCpu?.length}
				<div class="panel {widthClass(item.width)}">
					<div class="panel-title"><span class="pt"><Icon name="CPU" size={14} /> Per-core load</span> <span>{snapshot.cpuModel ?? ''}</span></div>
					<div class="cores">
						{#each snapshot.perCoreCpu as c, i}
							<div class="core" title="Core {i}: {c.toFixed(1)}%">
								<div class="core-fill {statusFor(c, warn, crit)}" style="height: {Math.max(3, c)}%"></div>
							</div>
						{/each}
					</div>
				</div>
			{:else if item.id === 'disks' && snapshot?.disks?.length}
				<div class="panel {widthClass(item.width)}">
					<div class="panel-title"><span class="pt"><Icon name="Folder" size={14} /> Storage</span> <span>{snapshot.disks.length} volume{snapshot.disks.length > 1 ? 's' : ''}</span></div>
					<div class="disks">
						{#each snapshot.disks as d (d.path)}
							{@const s = statusFor(d.usedPercent, warn, crit)}
							<div class="disk">
								<div class="disk-head">
									<span class="mono">{d.path}</span>
									<span class="muted">{formatBytes(d.usedBytes)} / {formatBytes(d.totalBytes)} · {d.usedPercent.toFixed(0)}%</span>
								</div>
								<div class="bar"><div class="bar-fill {s}" style="width: {d.usedPercent}%"></div></div>
							</div>
						{/each}
					</div>
				</div>
			{:else if item.id === 'containers'}
				<div class="panel {widthClass(item.width)}">
					<div class="panel-title"><span class="pt"><Icon name="Container" size={14} /> Containers</span> <span>{containers.length} total</span></div>
					<div class="counts">
						<div><span class="status-dot good"></span><b>{running}</b> running</div>
						<div><span class="status-dot"></span><b>{stopped}</b> stopped</div>
						<div><span class="status-dot {unhealthy.length ? 'critical' : ''}"></span><b>{unhealthy.length}</b> unhealthy</div>
						{#each unhealthy as c (c.id)}
							<button class="sick" disabled={!can('containers.logs')} title="Show logs for {c.name}" onclick={() => (logsFor = c)}>{c.nickname || c.name}{can('containers.logs') ? ': view logs' : ''}</button>
						{/each}
					</div>
					{#if containers.length}
						<div class="stack" aria-hidden="true">
							<span class="good" style="flex: {running}"></span>
							<span style="flex: {stopped}"></span>
						</div>
					{/if}
				</div>
			{:else if item.id === 'processes' && processes}
				<div class="panel {widthClass(item.width)}">
					<div class="panel-title">
						<span class="pt"><Icon name="Trophy" size={14} /> Top processes</span>
						<button class="link" onclick={() => onnavigate?.('tools')}>Open process manager →</button>
					</div>
					<table class="procs">
						<tbody>
							{#each processes as p (p.pid)}
								<tr>
									<td class="mono name" title={p.command}>{p.name}</td>
									<td class="muted">{p.user}</td>
									<td class="num">{p.cpu.toFixed(1)}%</td>
									<td class="num muted">{formatBytes(p.rss)}</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{:else}
				{@const plugin = pluginFor(item.id)}
				{#if plugin}<PluginWidget plugin={plugin.plugin} widget={plugin.widget} width={item.width} />{/if}
			{/if}
		{/each}
	</div>
</section>

{#if logsFor}
	<LogViewer title={logsFor.nickname || logsFor.name} socketUrl={api.containerLogsSocketUrl(logsFor.id)} onclose={() => (logsFor = null)} />
{/if}

<style>
	.overview {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	.hero {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: 20px;
		padding: 26px 24px;
		border-radius: 20px;
		border: 1px solid var(--border);
		background:
			radial-gradient(120% 140% at 0% 0%, var(--accent-soft), transparent 55%),
			var(--surface);
	}
	.eyebrow {
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 11px;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--muted-strong);
	}
	.reasons {
		text-transform: none;
		letter-spacing: normal;
		color: var(--muted);
	}
	.sick {
		padding: 0;
		border: none;
		background: none;
		color: var(--warning);
		font-size: inherit;
		text-align: left;
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.sick:disabled {
		text-decoration: none;
		cursor: default;
	}
	.sick:hover:enabled,
	.sick:focus-visible {
		color: var(--text);
	}
	h2 {
		margin: 8px 0 8px;
		font-size: 32px;
		letter-spacing: -0.02em;
	}
	.facts {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.facts span {
		padding: 4px 9px;
		border-radius: 999px;
		border: 1px solid var(--border);
		background: var(--sur2);
		font-size: 11px;
		color: var(--muted-strong);
	}
	.hero-stats {
		display: grid;
		grid-template-columns: repeat(4, minmax(90px, auto));
		gap: 24px;
		align-self: center;
	}
	.hero-stats > div {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.k {
		display: flex;
		align-items: center;
		gap: 5px;
		font-size: 10px;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.v {
		font-family: var(--font-number);
		font-size: 22px;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
	}
	.v.small {
		font-size: 16px;
	}
	.sub {
		font-size: 11px;
		color: var(--muted);
	}
	@media (max-width: 760px) {
		.hero-stats {
			grid-template-columns: repeat(2, auto);
		}
	}
	.gauges {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(130px, 1fr));
		gap: 16px;
	}
	.pt {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		color: var(--muted-strong);
	}
	.now {
		margin-left: auto;
	}
	.legend {
		display: flex;
		flex-wrap: wrap;
		margin-left: auto;
		gap: 14px;
		text-transform: none;
		letter-spacing: normal;
		color: var(--muted-strong);
	}
	.legend span {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.legend i {
		width: 8px;
		height: 8px;
		border-radius: 2px;
	}
	.cores {
		display: flex;
		align-items: flex-end;
		gap: 3px;
		height: 120px;
	}
	.core {
		flex: 1;
		height: 100%;
		display: flex;
		align-items: flex-end;
		background: var(--sur2);
		border-radius: 4px;
		overflow: hidden;
	}
	.core-fill {
		width: 100%;
		background: var(--success);
		border-radius: 4px 4px 0 0;
		transition: height 0.5s ease;
	}
	.core-fill.warning,
	.bar-fill.warning {
		background: var(--warning);
	}
	.core-fill.critical,
	.bar-fill.critical {
		background: var(--danger);
	}
	.disks {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.disk-head {
		display: flex;
		justify-content: space-between;
		gap: 8px;
		font-size: 12px;
		margin-bottom: 5px;
	}
	.bar {
		height: 6px;
		border-radius: 3px;
		background: var(--sur2);
		overflow: hidden;
	}
	.bar-fill {
		height: 100%;
		background: var(--success);
		border-radius: 3px;
		transition: width 0.4s ease;
	}
	.muted {
		color: var(--muted);
	}
	.mono {
		font-family: var(--font-mono);
	}
	.counts {
		display: flex;
		flex-direction: column;
		gap: 8px;
		font-size: 13px;
	}
	.counts div {
		display: flex;
		align-items: center;
		gap: 8px;
		color: var(--muted-strong);
	}
	.counts b {
		font-family: var(--font-number);
		font-size: 18px;
		color: var(--text);
	}
	.stack {
		display: flex;
		gap: 2px;
		height: 8px;
		margin-top: 14px;
	}
	.stack span {
		border-radius: 4px;
		background: var(--sur3);
	}
	.stack span.good {
		background: var(--success);
	}
	.link {
		background: none;
		border: none;
		padding: 0;
		color: var(--accent);
		font-size: 10px;
		letter-spacing: 0.04em;
		text-transform: none;
	}
	.procs {
		width: 100%;
		border-collapse: collapse;
		font-size: 12px;
	}
	.procs td {
		padding: 6px 4px;
		border-bottom: 1px solid var(--border);
	}
	.procs tr:last-child td {
		border-bottom: none;
	}
	.procs .name {
		max-width: 160px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.num {
		text-align: right;
		font-variant-numeric: tabular-nums;
	}
</style>
