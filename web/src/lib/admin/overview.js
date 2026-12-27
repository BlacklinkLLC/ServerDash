// What an admin should look at, most urgent first. Every part of the data can
// be missing: the person may lack the permission, or the request failed.
export function attention({ alerts, identities, updates, settings }) {
	const items = [];
	const add = (tone, tab, title, text, action) => items.push({ tone, tab, title, text, action });

	for (const problem of alerts?.active ?? []) add('critical', 'alerts', problem, 'Happening now.', 'See alerts');
	if (alerts?.waitingEmails && alerts.lastError) add('critical', 'alerts', "Alert emails aren't going out", alerts.lastError, 'Fix it');

	const waiting = (identities ?? []).filter((i) => !i.userId);
	if (waiting.length) {
		const names = waiting.slice(0, 3).map((i) => i.email || i.name || i.subject).join(', ');
		add('warning', 'sso', waiting.length === 1 ? 'Someone is waiting for approval' : `${waiting.length} people are waiting for approval`, waiting.length > 3 ? `${names} and ${waiting.length - 3} more` : names, 'Review');
	}
	if (settings?.refreshSeconds < 2) {
		add('warning', 'dashboard', 'Dashboards refresh very often', `Every ${settings.refreshSeconds} seconds, which keeps the CPU busy while a page is open. 5 seconds is enough for most.`, 'Change');
	}
	if (updates?.commitsBehind > 0) {
		add('info', 'updates', 'An update is available', `${updates.commitsBehind} change${updates.commitsBehind === 1 ? '' : 's'} since your version.`, 'See updates');
	}
	if (alerts && !alerts.enabled) add('info', 'alerts', 'Email alerts are off', 'Turn them on to hear about full disks and crashed containers.', 'Set up');
	return items;
}
