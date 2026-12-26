<script>
	// Time chart with a crosshair + tooltip. Series share one y-axis (same
	// unit), so callers never mix measures here. Points sit at their real
	// time, and the line breaks where nothing was recorded.
	import { formatPoint, formatTick, nearest, ranges, segments, timeTicks } from './timeaxis.js';

	let {
		points = [], // [{ at, ...values }], oldest first
		series = [], // [{ key, label, color }]
		range = '1h',
		max = null, // fixed y max (e.g. 100 for percent); null = auto
		format = (v) => v.toFixed(1),
		height = 120,
	} = $props();

	const W = 600;
	let hover = $state(null); // index into points
	let el = $state(null);

	let span = $derived(ranges[range].span);
	let times = $derived(points.map((p) => new Date(p.at).getTime()));
	// Ends at the newest point, not the browser's clock, which may differ.
	let end = $derived(times.at(-1) ?? 0);
	let start = $derived(end - span);
	let ticks = $derived(points.length ? timeTicks(start, end, 7) : []);
	let runs = $derived(segments(times, ranges[range].gap));

	let yMax = $derived.by(() => {
		if (max !== null) return max;
		let m = 0;
		for (const p of points) for (const s of series) m = Math.max(m, p[s.key] ?? 0);
		return m > 0 ? m * 1.15 : 1;
	});

	const frac = (t) => (t - start) / span;
	function x(i) {
		return Math.max(0, frac(times[i])) * W;
	}
	function y(v) {
		return height - 4 - ((v ?? 0) / yMax) * (height - 8);
	}
	function runPath(key, [a, b]) {
		let d = '';
		for (let i = a; i <= b; i++) d += `${i === a ? 'M' : 'L'}${x(i).toFixed(1)},${y(points[i][key]).toFixed(1)}`;
		return d;
	}
	function linePath(key) {
		return runs.map((r) => runPath(key, r)).join('');
	}
	function areaPath(key) {
		return runs
			.filter(([a, b]) => b > a)
			.map((r) => `${runPath(key, r)}L${x(r[1]).toFixed(1)},${height}L${x(r[0]).toFixed(1)},${height}Z`)
			.join('');
	}

	function onMove(e) {
		if (!el || points.length < 2) return;
		const rect = el.getBoundingClientRect();
		hover = nearest(times, start + Math.min(1, Math.max(0, (e.clientX - rect.left) / rect.width)) * span);
	}
	let left = $derived(hover === null || !points[hover] ? 0 : Math.max(0, frac(times[hover])) * 100);
</script>

<div
	class="chart"
	bind:this={el}
	onpointermove={onMove}
	onpointerleave={() => (hover = null)}
	role="img"
	aria-label={series.map((s) => s.label).join(' and ') + ` over the last ${ranges[range].label}`}
>
	<div class="plot">
		<svg viewBox="0 0 {W} {height}" preserveAspectRatio="none" style="height: {height}px">
			{#each [0.25, 0.5, 0.75] as g}
				<line class="grid" x1="0" x2={W} y1={height * g} y2={height * g} />
			{/each}
			{#each series as s (s.key)}
				<path d={areaPath(s.key)} fill={s.color} opacity="0.10" />
				<path d={linePath(s.key)} fill="none" stroke={s.color} stroke-width="2" vector-effect="non-scaling-stroke" stroke-linejoin="round" />
			{/each}
			{#if hover !== null && points[hover]}
				<line class="cross" x1={x(hover)} x2={x(hover)} y1="0" y2={height} vector-effect="non-scaling-stroke" />
			{/if}
		</svg>
		{#if hover !== null && points[hover]}
			{#each series as s (s.key)}
				<span class="dot" style="left: {left}%; top: {y(points[hover][s.key])}px; background: {s.color}"></span>
			{/each}
			<div class="tip" style="left: {left}%" class:flip={left > 65}>
				<div class="tip-time">{formatPoint(times[hover], span)}</div>
				{#each series as s (s.key)}
					<div class="tip-row"><span class="swatch" style="background: {s.color}"></span>{s.label}<b>{format(points[hover][s.key] ?? 0)}</b></div>
				{/each}
			</div>
		{/if}
		{#if points.length < 2}
			<div class="empty">Collecting data…</div>
		{/if}
	</div>
	<div class="axis" aria-hidden="true">
		{#each ticks as t (t)}
			{@const at = frac(t) * 100}
			<!-- Labels are centered on their time, so ones at the very edge would be cut off. -->
			{#if at > 4 && at < 96}<span style="left: {at}%">{formatTick(t, span)}</span>{/if}
		{/each}
	</div>
</div>

<style>
	.chart {
		position: relative;
		width: 100%;
		cursor: crosshair;
	}
	.plot {
		position: relative;
	}
	.axis {
		position: relative;
		height: 14px;
		margin-top: 6px;
		font-size: 10px;
		color: var(--muted-strong);
		font-variant-numeric: tabular-nums;
	}
	.axis span {
		position: absolute;
		transform: translateX(-50%);
		white-space: nowrap;
	}
	svg {
		display: block;
		width: 100%;
		overflow: visible;
	}
	.grid {
		stroke: var(--border);
		stroke-width: 1;
		vector-effect: non-scaling-stroke;
		stroke-dasharray: 2 4;
	}
	.cross {
		stroke: var(--muted);
		stroke-width: 1;
	}
	.dot {
		position: absolute;
		width: 9px;
		height: 9px;
		border-radius: 50%;
		transform: translate(-50%, -50%);
		box-shadow: 0 0 0 2px var(--surface);
		pointer-events: none;
	}
	.tip {
		position: absolute;
		top: -6px;
		transform: translate(12px, -100%);
		background: var(--sur3);
		border: 1px solid var(--border2);
		border-radius: 10px;
		padding: 8px 10px;
		font-size: 11px;
		white-space: nowrap;
		pointer-events: none;
		z-index: 5;
		box-shadow: var(--card-shadow);
	}
	.tip.flip {
		transform: translate(calc(-100% - 12px), -100%);
	}
	.tip-time {
		color: var(--muted);
		margin-bottom: 4px;
	}
	.tip-row {
		display: flex;
		align-items: center;
		gap: 6px;
		color: var(--muted-strong);
	}
	.tip-row b {
		margin-left: auto;
		padding-left: 12px;
		color: var(--text);
		font-weight: 500;
	}
	.swatch {
		width: 8px;
		height: 8px;
		border-radius: 2px;
	}
	.empty {
		position: absolute;
		inset: 0;
		display: flex;
		align-items: center;
		justify-content: center;
		color: var(--muted);
		font-size: 11px;
	}
</style>
