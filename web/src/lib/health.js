import { formatPercent, statusFor } from './format.js';

/** Docker only reports health inside the status text, e.g. "Up 2 hours (unhealthy)". */
export function unhealthyContainers(containers) {
	return containers.filter((c) => /\(unhealthy\)/i.test(c.status ?? ''));
}

/**
 * Overall health is the worst of the headline resources. `reasons` lists what
 * pushed it there, so the banner says why; `unhealthy` is kept apart because
 * each of those opens its container's logs.
 */
export function overallHealth(snapshot, containers, warn, crit) {
	if (!snapshot) return { level: 'unknown', reasons: [], unhealthy: [] };
	const checks = [
		['CPU', snapshot.cpuPercent],
		['Memory', snapshot.memUsedPercent],
		...(snapshot.disks ?? []).map((d) => [`Disk ${d.path}`, d.usedPercent]),
	];
	if (snapshot.swapTotalBytes) checks.push(['Swap', snapshot.swapPercent]);
	const rank = { good: 0, warning: 1, critical: 2 };
	let level = 'good';
	const reasons = [];
	for (const [name, v] of checks) {
		const s = statusFor(v, warn, crit);
		if (s in rank && s !== 'good') reasons.push(`${name} at ${formatPercent(v)}`);
		if (rank[s] > rank[level]) level = s;
	}
	const unhealthy = unhealthyContainers(containers);
	if (unhealthy.length && level === 'good') level = 'warning';
	return { level, reasons, unhealthy };
}

/** Green while healthy, amber for warnings, red when critical, gray with no reading. */
export function statusColor(status) {
	return { good: 'var(--success)', warning: 'var(--warning)', critical: 'var(--danger)' }[status] ?? 'var(--muted)';
}
