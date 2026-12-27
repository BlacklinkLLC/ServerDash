import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { mergeSettings } from '../src/lib/preferences.js';
import { contrast, copyTheme, exportTheme, fillColors, findTheme, importTheme, pickTheme, readability, resolveTheme, themeColors, themes, themeVars } from '../src/lib/themes.js';

const ocean = { id: 'custom-ocean1', name: 'Ocean', colors: { bg: '#101020', surface: '#181830', text: '#eeeeff', accent: '#55b5ff' } };

test('the server knows the same themes and colors', () => {
	const go = (file) => readFileSync(new URL(`../../server/internal/api/${file}`, import.meta.url), 'utf8');
	const ids = (text) => [...text.matchAll(/"([\w-]+)": +(?:true|false)/g)].map((m) => m[1]).sort();
	assert.deepEqual(ids(/validThemes = map\[string\]bool\{([^}]*)\}/.exec(go('customization.go'))[1]), themes.map((t) => t.id).sort());
	assert.deepEqual(ids(/customThemeColors = map\[string\]bool\{([^}]*)\}/.exec(go('themes.go'))[1]), themeColors.map((c) => c.key).sort());
});

test('the new themes are readable, and every theme sets every variable', () => {
	const names = Object.keys(themeVars(themes[1].colors));
	for (const t of themes.filter((t) => t.colors)) {
		const vars = themeVars(t.colors);
		assert.deepEqual(Object.keys(vars), names);
		assert.ok(Object.values(vars).every((v) => /^#[0-9a-f]{6}$|^rgba\(\d+, \d+, \d+, [\d.]+\)$/.test(v)), t.id);
		assert.ok(contrast(t.colors.text, t.colors.surface) >= 7, `${t.id} text`);
		if (!t.accent) continue;
		assert.deepEqual(readability({ ...t.colors, accent: t.accent }), [], t.id);
		for (const key of ['muted', 'success', 'warning', 'danger']) assert.ok(contrast(t.colors[key], t.colors.surface) >= 3, `${t.id} ${key} ${contrast(t.colors[key], t.colors.surface)}`);
	}
});

test('themes resolve to light or dark, and a missing one to the standard one', () => {
	assert.equal(resolveTheme('auto', {}, true).mode, 'light');
	assert.equal(resolveTheme('auto', {}, false).mode, 'dark');
	assert.equal(resolveTheme('paper', {}).mode, 'light');
	assert.equal(resolveTheme(ocean.id, { myThemes: [ocean] }).vars['--bg'], '#101020');
	for (const id of [ocean.id, undefined]) assert.deepEqual(resolveTheme(id, {}), resolveTheme('dark', {}));
});

test("a theme's accent is used until someone picks their own", () => {
	const server = { theme: 'dark', accentColor: '#ffb020', sharedThemes: [ocean] };
	assert.equal(mergeSettings(server, { theme: 'nord' }).accentColor, '#88c0d0');
	assert.equal(mergeSettings(server, { theme: 'nord', accentColor: '#112233' }).accentColor, '#112233');
	assert.equal(mergeSettings(server, { theme: 'paper' }).accentColor, '#ffb020');
	assert.equal(mergeSettings(server, { theme: ocean.id }).accentColor, '#55b5ff');
	assert.equal(mergeSettings({ ...server, sharedThemes: [] }, { theme: ocean.id }).theme, 'dark');

	assert.deepEqual(pickTheme({ theme: 'dark', accentColor: '#112233' }, 'nord'), { theme: 'nord', accentColor: undefined });
	assert.equal(pickTheme({ theme: 'dark', accentColor: '#112233' }, 'paper').accentColor, '#112233');
	// The server always has an accent.
	const admin = { plainAccent: '#ffb020' };
	const nord = pickTheme({ theme: 'dark', accentColor: '#112233' }, 'nord', admin);
	assert.equal(nord.accentColor, '#88c0d0');
	assert.equal(pickTheme(nord, 'dark', admin).accentColor, '#ffb020');
	assert.equal(pickTheme({ ...nord, accentColor: '#112233' }, 'dark', admin).accentColor, '#112233');
});

test('a theme survives being shared', () => {
	const copy = copyTheme(findTheme('paper'), 'My Paper', '#FFB020');
	assert.match(copy.id, /^custom-[a-z0-9]{16}$/);
	assert.equal(copy.colors.accent, '#ffb020');
	assert.ok(!('sur2' in copy.colors));
	const back = importTheme(exportTheme(copy));
	assert.deepEqual([back.name, back.colors], [copy.name, copy.colors]);
	assert.notEqual(back.id, copy.id);
});

test('importing takes only what it knows', () => {
	const { name, colors } = importTheme(JSON.stringify({ name: ' ', colors: { ...ocean.colors, font: 'x' }, script: 1 }));
	assert.equal(name, 'Imported theme');
	assert.deepEqual(colors, ocean.colors);
	assert.throws(() => importTheme('hello'), /isn't a theme/);
	assert.throws(() => importTheme('null'), /isn't a ServerDash theme/);
	assert.throws(() => importTheme(JSON.stringify({ colors: { ...ocean.colors, bg: 'url(x)' } })), /"Page"/);
	assert.throws(() => importTheme(JSON.stringify({ colors: { bg: '#101020' } })), /"Cards"/);
});

test('unreadable colors are pointed out', () => {
	assert.equal(readability(ocean.colors).length, 0);
	assert.match(readability({ ...ocean.colors, text: '#333344' })[0], /Text/);
	assert.match(readability({ ...ocean.colors, accent: '#181830' }).at(-1), /accent/);
	assert.equal(fillColors({ ...ocean.colors, danger: undefined }).danger, '#ff6f71');
});
