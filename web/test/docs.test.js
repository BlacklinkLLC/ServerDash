import assert from 'node:assert/strict';
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import test from 'node:test';
import { BLOCKS, CHECKS, TEMPLATES, TRIGGERS, VARIABLES } from '../src/lib/automations/catalog.js';

// Guides go out of date without anyone noticing, so these compare them with
// the code they describe.
const root = fileURLToPath(new URL('../../', import.meta.url));
const read = (file) => readFileSync(path.join(root, file), 'utf8');
const guides = readdirSync(path.join(root, 'docs')).filter((f) => f.endsWith('.md')).map((f) => `docs/${f}`);
const pages = ['README.md', 'plugins/README.md', ...guides];
const withoutCode = (text) => text.replace(/^ *```[\s\S]*?^ *```/gm, '');

// The way GitHub turns a heading into an anchor.
const anchor = (heading) =>
	heading
		.toLowerCase()
		.replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
		.replace(/[^\p{L}\p{N}\p{M}\p{Pc}\- ]/gu, '')
		.replaceAll(' ', '-');
const anchors = (file) => new Set([...withoutCode(read(file)).matchAll(/^#+ (.+)$/gm)].map((m) => anchor(m[1].trim())));

function links(file) {
	const text = withoutCode(read(file)).replace(/`[^`\n]*`/g, '');
	return [...text.matchAll(/\]\(([^)\s]+)\)|(?:src|srcset)="([^"]+)"/g)].map((m) => m[1] ?? m[2]).filter((l) => !/^[a-z]+:/.test(l));
}

test('links between the guides work', () => {
	const broken = [];
	for (const file of pages) {
		for (const link of links(file)) {
			const [to, hash] = link.split('#');
			const target = to ? path.join(path.dirname(file), to) : file;
			if (!existsSync(path.join(root, target))) broken.push(`${file}: ${link}`);
			else if (hash && !anchors(target).has(hash)) broken.push(`${file}: ${link} (no such heading)`);
		}
	}
	assert.deepEqual(broken, []);
});

test('every guide can be found from the list of guides', () => {
	const listed = new Set(links('docs/README.md').map((l) => `docs/${l.split('#')[0]}`));
	assert.deepEqual(guides.filter((g) => g !== 'docs/README.md' && !listed.has(g)), []);
});

test('the settings reference has every setting, and no others', () => {
	const doc = read('docs/configuration.md');
	const config = read('server/internal/config/config.go');
	const used = new Set([...config.matchAll(/"(SERVERDASH_[A-Z_]+)"/g)].map((m) => m[1]));
	for (const name of used) assert.ok(doc.includes(`\`${name}\``), `${name} isn't in docs/configuration.md`);

	const code = config + read('server/internal/api/handlers_chromium.go') + read('web/server/index.js');
	for (const [, name] of doc.matchAll(/`(SERVERDASH_[A-Z_]+)`/g)) assert.ok(code.includes(name), `${name} doesn't exist`);

	const compose = read('docker-compose.yml');
	for (const [, name, mark] of doc.matchAll(/^\| `(SERVERDASH_[A-Z_]+)`( 📦)? \|/gm)) {
		const passed = compose.includes(`\${${name}`);
		assert.equal(Boolean(mark), passed, `${name}: 📦 should ${passed ? '' : 'not '}be there`);
	}
});

test('the permissions table matches the app', () => {
	const doc = read('docs/access.md');
	const go = read('server/internal/store/permissions.go');
	const ids = Object.fromEntries([...go.matchAll(/(Perm\w+)\s+Permission = "([\w.]+)"/g)].map((m) => [m[1], m[2]]));
	const all = [...go.matchAll(/\{(Perm\w+), "[^"]+", "([^"]+)", "([^"]*)"\}/g)];
	assert.equal(all.length, Object.keys(ids).length);
	for (const [, name, label, risk] of all) {
		const row = `| ${label} | \`${ids[name]}\` | ${risk && `⚠️ ${risk}`} |`;
		assert.ok(doc.includes(row), `docs/access.md needs: ${row}`);
	}
});

test('the workflow guide has every trigger, block, check, variable and template', () => {
	const doc = read('docs/workflows.md');
	const names = [...TRIGGERS, ...BLOCKS].map((x) => x.label).concat(CHECKS.map((c) => c[1]), TEMPLATES.map((t) => t.name));
	for (const name of names) assert.ok(doc.includes(`**${name}**`), `${name} isn't in docs/workflows.md`);
	for (const [group] of VARIABLES) for (const v of group.split(' ')) assert.ok(doc.includes(`\`${v}\``), v);
});

test('the API guide only names paths that exist', () => {
	const routes = [...read('server/internal/api/api.go').matchAll(/HandleFunc\("(?:(\w+) )?([^"]+)", ([\w.]+)/g)];
	const perms = read('server/internal/store/permissions.go');
	for (const [, method, url, need] of read('docs/api.md').matchAll(/^\| `(\w+) (\/api\/[^`]+)` \|[^|]+\| ([^|]+) \|$/gm)) {
		const route = routes.find((r) => r[1] === method && r[2] === url);
		assert.ok(route, `${method} ${url}`);
		const id = need.match(/^`([\w.]+)`$/)?.[1];
		if (id) assert.match(perms, new RegExp(`${route[3].replace('store.', '')}\\s+Permission = "${id}"`), url);
		else assert.equal(route[3], need.startsWith('None') ? 'public' : 'anyUser', url);
	}
});

test('the command guide has every serverdash command and installer option', () => {
	const sh = read('install.sh');
	const commands = sh.match(/compgen -W "(config port [^"]+)"/)[1].split(' ');
	const doc = read('docs/command-line.md');
	for (const c of commands) assert.ok(doc.includes(`serverdash ${c}`), `serverdash ${c}`);
	const options = [...sh.slice(sh.indexOf('\nparse_args() {')).matchAll(/^\t\t\t(--[a-z-]+)\)/gm)].map((m) => m[1]);
	assert.ok(options.length > 8);
	for (const o of options) assert.ok(read('docs/install.md').includes(`\`${o}`) || read('docs/install.md').includes(`${o}\``), o);
});

test('the number of plugins is right', () => {
	const count = readdirSync(path.join(root, 'plugins'), { withFileTypes: true }).filter((d) => d.isDirectory()).length;
	for (const file of ['README.md', 'docs/plugins.md', 'docs/features.md']) assert.ok(read(file).includes(String(count)), `${file} should say ${count}`);
});
