import assert from 'node:assert/strict';
import test from 'node:test';
import { accentVars } from '../src/lib/color.js';
import { editableWidgets, mergeSettings, pick, resolveTheme, same } from '../src/lib/preferences.js';

test('personal choices win, and everything else follows the server', () => {
	const server = { appName: 'Box', theme: 'dark', accentColor: '#ffb020', showSystem: true };
	assert.deepEqual(mergeSettings(server, { theme: 'paper', showSystem: false, accentColor: null, appName: 'Mine' }), { appName: 'Box', theme: 'paper', accentColor: '#ffb020', showSystem: false });
});

test('comparing ignores order, unset values and other settings', () => {
	assert.ok(same({ theme: 'dark', density: 'compact' }, { density: 'compact', theme: 'dark', warnThreshold: undefined, appName: 'x' }));
	assert.ok(!same({ theme: 'dark' }, {}));
	assert.ok(same({ theme: 'dark', refreshSeconds: 5 }, { theme: 'light', refreshSeconds: 5 }, ['refreshSeconds']));
	assert.deepEqual(pick({ showSystem: false, theme: undefined }), { showSystem: false });
});

test('matching the device picks light or dark', () => {
	assert.equal(resolveTheme('auto', true), 'light');
	assert.equal(resolveTheme('auto', false), 'dark');
	assert.equal(resolveTheme('paper', false), 'paper');
	assert.equal(resolveTheme(undefined, true), 'dark');
});

test('the layout editor lists every widget as the dashboard shows it', () => {
	const widgetCatalog = [{ id: 'health', width: 'full' }, { id: 'plugin:a:b', width: 'third' }];
	const plugin = (settings) => editableWidgets(settings).find((w) => w.id === 'plugin:a:b');
	assert.deepEqual(plugin({ widgetCatalog }), { id: 'plugin:a:b', enabled: true, width: 'third' });
	const saved = { widgetCatalog, widgetLayout: [{ id: 'health', enabled: true, width: 'full' }] };
	assert.equal(plugin(saved).enabled, false);
	assert.equal(editableWidgets(saved)[0].id, 'health');
});

test('text on an accent color stays readable', () => {
	assert.equal(accentVars('#ffb020')['--accent-ink'], '#1f1504');
	assert.equal(accentVars('#1d2fbf')['--accent-ink'], '#ffffff');
	assert.equal(accentVars('nonsense')['--accent'], '#ffb020');
});
