// Permissions that are no use without another one.
const needs = {
	'containers.logs': 'containers.view',
	'containers.control': 'containers.view',
	'containers.deploy': 'containers.view',
	'containers.delete': 'containers.view',
	'containers.terminal': 'containers.view',
	'kubernetes.logs': 'kubernetes.view',
	'kubernetes.manage': 'kubernetes.view',
	'server.signal': 'server.processes',
	'services.control': 'services.view',
};

// Ticks or unticks a permission, along with whatever goes with it.
export function togglePermission(list, id, on) {
	if (on) return [...new Set([...list, id, ...(needs[id] ? [needs[id]] : [])])];
	return list.filter((p) => p !== id && needs[p] !== id);
}

export function byArea(permissions) {
	const areas = new Map();
	for (const p of permissions) areas.set(p.area, [...(areas.get(p.area) ?? []), p]);
	return [...areas].map(([name, items]) => ({ name, items }));
}

// Whether a role includes something that can lead to control of the server.
export function isPowerful(role, permissions) {
	return permissions.some((p) => p.risk && role?.permissions.includes(p.id));
}
