const everywhere = new Set(['0.0.0.0', '::', '*', '']);
const isLocal = (a) => a.startsWith('127.') || a === '::1' || a.startsWith('::ffff:127.');

// Who a socket listens to. A firewall may still block the wider ones.
export function reachOf(addresses) {
	if (addresses.some((a) => everywhere.has(a))) return 'all';
	return addresses.every(isLocal) ? 'local' : 'some';
}

// A server usually opens the same port for IPv4 and IPv6, and on several
// addresses. That's one row here, not four.
export function groupPorts(ports) {
	const rows = new Map();
	for (const p of ports) {
		const protocol = p.protocol.replace('6', '');
		const key = `${protocol}|${p.port}|${p.pid}|${p.process ?? ''}`;
		const row = rows.get(key) ?? { key, protocol, port: p.port, pid: p.pid, process: p.process, addresses: [] };
		if (!row.addresses.includes(p.address)) row.addresses.push(p.address);
		rows.set(key, row);
	}
	return [...rows.values()].map((r) => ({ ...r, reach: reachOf(r.addresses) }));
}

// Networks made by containers, virtual machines and the loopback.
export const isVirtual = (name) => /^(lo|br-|docker|podman|veth|virbr|vnet|cni|flannel|cali|kube|dummy|tap)/.test(name);

// Bytes a second between two readings of the interfaces, by name.
export function trafficRates(before, now, seconds) {
	const old = new Map(before.map((i) => [i.name, i]));
	const rate = (a, b) => (seconds > 0 && b >= a ? (b - a) / seconds : 0);
	return Object.fromEntries(
		now.filter((i) => old.has(i.name)).map((i) => [i.name, { rx: rate(old.get(i.name).rxBytes, i.rxBytes), tx: rate(old.get(i.name).txBytes, i.txBytes) }]),
	);
}

export const isIPv4 = (address) => /^\d+\./.test(address);

// systemd's state in plain words, and the color for its dot.
export function serviceState(u) {
	if (u.active === 'failed') return { label: 'Failed', dot: 'critical' };
	if (u.active === 'activating' || u.active === 'reloading') return { label: 'Starting', dot: 'warning' };
	if (u.active === 'deactivating') return { label: 'Stopping', dot: 'warning' };
	if (u.active !== 'active') return { label: 'Stopped', dot: '' };
	return u.sub === 'exited' ? { label: 'Finished', dot: '' } : { label: 'Running', dot: 'good' };
}

// "/var/log" as links: [/, /], [var, /var], [log, /var/log].
export function crumbs(path) {
	const parts = path.split('/').filter(Boolean);
	return [{ name: '/', path: '/' }, ...parts.map((name, i) => ({ name, path: '/' + parts.slice(0, i + 1).join('/') }))];
}
