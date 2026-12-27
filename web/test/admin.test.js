import assert from 'node:assert/strict';
import test from 'node:test';
import { attention } from '../src/lib/admin/overview.js';
import { ago, describe } from '../src/lib/audit.js';

test('nothing to look at when all is well, or nothing could be read', () => {
	assert.deepEqual(attention({}), []);
	assert.deepEqual(attention({ alerts: { enabled: true, active: [] }, identities: [{ userId: 3 }], updates: { commitsBehind: 0 }, settings: { refreshSeconds: 5 } }), []);
});

test('problems come before people, and people before tips', () => {
	const items = attention({
		alerts: { enabled: false, active: ['Disk / is 95% full'], waitingEmails: 2, lastError: 'refused' },
		identities: [{ email: 'a@x' }, { name: 'B' }, { subject: 'c' }, { email: 'd@x' }, { userId: 1 }],
		updates: { commitsBehind: 1 },
		settings: { refreshSeconds: 0.4 },
	});
	assert.deepEqual(items.map((i) => i.tab), ['alerts', 'alerts', 'sso', 'dashboard', 'updates', 'alerts']);
	assert.equal(items[2].title, '4 people are waiting for approval');
	assert.equal(items[2].text, 'a@x, B, c and 1 more');
	assert.match(items[4].text, /^1 change since/);
});

test('audit entries read as words', () => {
	assert.equal(describe('settings.test-email'), 'Settings: test email');
	assert.equal(describe('odd'), 'odd: ');
	const now = Date.parse('2026-01-10T12:00:00Z');
	assert.deepEqual(['2026-01-10T11:59:40Z', '2026-01-10T11:18:00Z', '2026-01-10T07:00:00Z', '2026-01-09T11:00:00Z', '2026-01-05T11:00:00Z'].map((t) => ago(t, now)), ['just now', '42 min ago', '5 h ago', 'yesterday', '5 days ago']);
});
