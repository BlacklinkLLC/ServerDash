// Plain words for what the audit log records.
export const areas = {
	auth: 'Sign-ins', user: 'Users', container: 'Containers', image: 'Images', kubernetes: 'Kubernetes',
	shell: 'Shell sessions', script: 'Scripts', workflow: 'Workflows', automation: 'Automations',
	service: 'Services', process: 'Processes', plugin: 'Plugins', cluster: 'Cluster', settings: 'Settings', audit: 'Audit log',
};
export const results = { success: 'Success', denied: 'Denied', failed: 'Failed' };

export function describe(action) {
	const [area, verb = ''] = action.split('.');
	return `${areas[area] ?? area}: ${verb.replaceAll('-', ' ')}`;
}

export function ago(at, now = Date.now()) {
	const minutes = Math.floor((now - new Date(at)) / 60_000);
	if (minutes < 1) return 'just now';
	if (minutes < 60) return `${minutes} min ago`;
	if (minutes < 24 * 60) return `${Math.floor(minutes / 60)} h ago`;
	const days = Math.floor(minutes / (24 * 60));
	return days === 1 ? 'yesterday' : `${days} days ago`;
}
