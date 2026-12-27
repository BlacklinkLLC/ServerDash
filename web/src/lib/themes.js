import { luminance, mix, parseHex } from './color.js';

// Every theme is a short list of colors; themeVars() works out the rest.
// The server checks the same built-in ids (validThemes in customization.go).
// A theme's accent is used until someone picks an accent of their own.
const lightStatus = { success: '#1f9d55', warning: '#b7860b', danger: '#d83a3d' };

export const themes = [
	{ id: 'auto', label: 'Match device' },
	{ id: 'dark', label: 'Dark', colors: { bg: '#08080f', surface: '#0f0f1a', sur2: '#141420', sur3: '#191928', border: '#1e1e30', border2: '#252538', text: '#e8e8f0', muted: '#555570', mutedStrong: '#c7cae0' } },
	{ id: 'graphite', label: 'Graphite', colors: { bg: '#121212', surface: '#1a1a1a', sur2: '#212121', sur3: '#292929', border: '#2c2c2c', border2: '#3a3a3a', text: '#ececec', muted: '#7c7c7c', mutedStrong: '#cfcfcf' } },
	{ id: 'midnight', label: 'Midnight', colors: { bg: '#050b18', surface: '#0a1426', sur2: '#0f1b31', sur3: '#14223b', border: '#1a2a47', border2: '#233657', text: '#e8e8f0', muted: '#5d6f92', mutedStrong: '#c3cde3' } },
	{ id: 'terminal', label: 'Terminal', colors: { bg: '#030503', surface: '#070b07', sur2: '#0c120c', sur3: '#111a11', border: '#182418', border2: '#213221', text: '#d5f5d5', muted: '#4f6a4f', mutedStrong: '#b5d8b5' } },
	{ id: 'contrast', label: 'High contrast', colors: { bg: '#000000', surface: '#000000', sur2: '#101010', sur3: '#1c1c1c', border: '#6a6a6a', border2: '#8c8c8c', text: '#ffffff', muted: '#c4c4c4', mutedStrong: '#f0f0f0' } },
	{ id: 'nord', label: 'Nord', accent: '#88c0d0', colors: { bg: '#2e3440', surface: '#3b4252', text: '#eceff4', muted: '#a3adbf', success: '#a3be8c', warning: '#ebcb8b', danger: '#e08c95' } },
	{ id: 'dracula', label: 'Dracula', accent: '#bd93f9', colors: { bg: '#21222c', surface: '#282a36', text: '#f8f8f2', muted: '#8d99c4', success: '#50fa7b', warning: '#f1fa8c', danger: '#ff6e6e' } },
	{ id: 'tokyo-night', label: 'Tokyo Night', accent: '#7aa2f7', colors: { bg: '#16161e', surface: '#1a1b26', text: '#c0caf5', muted: '#7982ab', success: '#9ece6a', warning: '#e0af68', danger: '#f7768e' } },
	{ id: 'mocha', label: 'Mocha', accent: '#cba6f7', colors: { bg: '#181825', surface: '#1e1e2e', text: '#cdd6f4', muted: '#8f95b2', success: '#a6e3a1', warning: '#f9e2af', danger: '#f38ba8' } },
	{ id: 'rose-pine', label: 'Rosé Pine', accent: '#ebbcba', colors: { bg: '#191724', surface: '#1f1d2e', text: '#e0def4', muted: '#908caa', success: '#7fc8a9', warning: '#f6c177', danger: '#eb6f92' } },
	{ id: 'gruvbox', label: 'Gruvbox', accent: '#fe8019', colors: { bg: '#1d2021', surface: '#282828', text: '#ebdbb2', muted: '#a89984', success: '#b8bb26', warning: '#fabd2f', danger: '#fb6a55' } },
	{ id: 'solarized', label: 'Solarized', accent: '#2aa198', colors: { bg: '#002b36', surface: '#073642', text: '#e6e1cf', muted: '#8a9b9d', success: '#9fb300', warning: '#d3a021', danger: '#f2706c' } },
	{ id: 'forest', label: 'Forest', accent: '#a7c080', colors: { bg: '#1e2326', surface: '#272e33', text: '#d3c6aa', muted: '#8f9a90', success: '#a7c080', warning: '#dbbc7f', danger: '#e67e80' } },
	{ id: 'synthwave', label: 'Synthwave', accent: '#ff7edb', colors: { bg: '#1a1326', surface: '#241b36', text: '#f4eeff', muted: '#a294c4', success: '#72f1b8', warning: '#fede5d', danger: '#fe6b70' } },
	{ id: 'light', label: 'Light', colors: { bg: '#f4f4f8', surface: '#ffffff', sur2: '#f0f0f5', sur3: '#e7e7ef', border: '#e0e0ea', border2: '#cfcfdc', text: '#16161f', muted: '#6b6b82', mutedStrong: '#3a3a4c', ...lightStatus } },
	{ id: 'paper', label: 'Paper', colors: { bg: '#f3ede1', surface: '#fbf7ee', sur2: '#f1eadb', sur3: '#e8dfcc', border: '#e2d8c3', border2: '#cfc2a8', text: '#2b2418', muted: '#7a6d57', mutedStrong: '#4a3f2e', ...lightStatus } },
	{ id: 'solarized-light', label: 'Solarized Light', accent: '#268bd2', colors: { bg: '#eee8d5', surface: '#fdf6e3', text: '#073642', muted: '#5f7178', success: '#6c7a00', warning: '#9a7200', danger: '#cb2f2c' } },
	{ id: 'latte', label: 'Latte', accent: '#8839ef', colors: { bg: '#e6e9ef', surface: '#eff1f5', text: '#3b3e54', muted: '#666a80', success: '#2f8a20', warning: '#a86a10', danger: '#d20f39' } },
	{ id: 'dawn', label: 'Dawn', accent: '#b4637a', colors: { bg: '#f7efe8', surface: '#fffaf3', text: '#464261', muted: '#736e8c', success: '#286983', warning: '#a86c14', danger: '#b4435f' } },
	{ id: 'mint', label: 'Mint', accent: '#0f9f7f', colors: { bg: '#eaf4f0', surface: '#ffffff', text: '#12302a', muted: '#56756c', ...lightStatus } },
];

// What a custom theme can set, in the order the editor shows it. The server
// accepts exactly these (customThemeColors in themes.go).
export const themeColors = [
	{ key: 'bg', label: 'Page' },
	{ key: 'surface', label: 'Cards' },
	{ key: 'text', label: 'Text' },
	{ key: 'accent', label: 'Accent' },
	{ key: 'muted', label: 'Quiet text', optional: true },
	{ key: 'border', label: 'Lines', optional: true },
	{ key: 'success', label: 'Good', optional: true },
	{ key: 'warning', label: 'Warning', optional: true },
	{ key: 'danger', label: 'Critical', optional: true },
];
export const maxThemes = 30;

// Custom themes keep their accent among the colors.
const custom = (t) => ({ ...t, label: t.name, accent: t.colors.accent });
export const customThemes = (settings) => [...(settings?.myThemes ?? []), ...(settings?.sharedThemes ?? [])].map(custom);
export const findTheme = (id, settings) => themes.find((t) => t.id === id) ?? customThemes(settings).find((t) => t.id === id);

export const isLight = (colors) => luminance(colors.bg) > 0.35;

// Colors nobody chose, so a theme of four colors looks finished.
export function fillColors(colors) {
	const { bg, surface, text } = colors;
	const light = isLight(colors);
	const step = (n) => mix(surface, text, n);
	const border = colors.border || step(light ? 0.12 : 0.11);
	return {
		sur2: light ? mix(surface, bg, 0.7) : step(0.04),
		sur3: light ? mix(bg, text, 0.06) : step(0.09),
		border2: mix(border, text, 0.1),
		muted: step(0.62),
		mutedStrong: step(0.82),
		...(light ? lightStatus : { success: '#65db93', warning: '#f5c542', danger: '#ff6f71' }),
		...Object.fromEntries(Object.entries(colors).filter(([, v]) => v)),
		border,
	};
}

const alpha = (hex, a) => `rgba(${parseHex(hex).join(', ')}, ${a})`;

/** The CSS variables for a theme's colors, except its accent. */
export function themeVars(colors) {
	const c = fillColors(colors);
	return {
		'--bg': c.bg,
		'--surface': c.surface,
		'--sur2': c.sur2,
		'--sur3': c.sur3,
		'--border': c.border,
		'--border2': c.border2,
		'--text': c.text,
		'--muted': c.muted,
		'--muted-strong': c.mutedStrong,
		'--success': c.success,
		'--success-soft': alpha(c.success, 0.12),
		'--success-border': alpha(c.success, 0.25),
		'--warning': c.warning,
		'--warning-soft': alpha(c.warning, 0.12),
		'--danger': c.danger,
		'--danger-soft': alpha(c.danger, 0.12),
		'--border-danger': alpha(c.danger, 0.26),
	};
}

/** Whether a theme is light or dark, and its variables. A theme that's gone
 * (someone deleted it) looks like the standard dark one. */
export function resolveTheme(id, settings, deviceIsLight) {
	const theme = id === 'auto' ? findTheme(deviceIsLight ? 'light' : 'dark') : (findTheme(id, settings) ?? findTheme('dark'));
	return { mode: isLight(theme.colors) ? 'light' : 'dark', vars: themeVars(theme.colors) };
}

export function contrast(a, b) {
	const [x, y] = [luminance(a), luminance(b)].sort((m, n) => n - m);
	return (x + 0.05) / (y + 0.05);
}

/** What would be hard to read in a theme, in words. */
export function readability(colors) {
	const c = fillColors(colors);
	const worst = (color) => Math.min(contrast(color, c.bg), contrast(color, c.surface));
	return [
		worst(c.text) < 4.5 && 'Text is hard to read on these backgrounds.',
		worst(c.muted) < 2.5 && 'Quiet text is hard to read on these backgrounds.',
		worst(c.accent ?? c.text) < 1.8 && 'The accent hardly stands out from the background.',
	].filter(Boolean);
}

const newId = () => `custom-${Array.from(crypto.getRandomValues(new Uint8Array(8)), (n) => n.toString(16).padStart(2, '0')).join('')}`;

/** A new theme with the colors of another one. */
export function copyTheme(theme, name, accent) {
	const c = { ...theme.colors, accent: theme.accent ?? accent };
	const colors = Object.fromEntries(themeColors.filter(({ key }) => c[key]).map(({ key }) => [key, c[key].toLowerCase()]));
	return { id: newId(), name, colors };
}

/** Text to share a theme with. */
export const exportTheme = ({ name, colors }) => JSON.stringify({ serverdashTheme: 1, name, colors: Object.fromEntries(themeColors.filter(({ key }) => colors[key]).map(({ key }) => [key, colors[key]])) }, null, 2);

/** The reverse. Takes only what it knows, and throws a message for people. */
export function importTheme(text) {
	let data;
	try {
		data = JSON.parse(text);
	} catch {
		throw new Error("That isn't a theme. Paste everything, from { to }.");
	}
	if (!data?.colors || typeof data.colors !== 'object') throw new Error("That isn't a ServerDash theme.");
	const colors = {};
	for (const { key, label, optional } of themeColors) {
		const value = data.colors[key];
		if (value === undefined && optional) continue;
		if (!/^#[0-9a-f]{6}$/i.test(value)) throw new Error(`The theme's "${label}" color is missing or isn't a code like #ffb020.`);
		colors[key] = value.toLowerCase();
	}
	const name = String(data.name ?? '').trim().slice(0, 40) || 'Imported theme';
	return { id: newId(), name, colors };
}

/** The settings after picking a theme. A theme with an accent brings it along;
 * leaving one takes that accent away again, but never one someone picked. */
export function pickTheme(settings, id, { all = settings, plainAccent = undefined } = {}) {
	const next = findTheme(id, all);
	const before = findTheme(settings.theme, all);
	let { accentColor } = settings;
	if (next?.accent) accentColor = plainAccent ? next.accent : undefined;
	else if (plainAccent && before?.accent && before.accent === accentColor) accentColor = plainAccent;
	return { ...settings, theme: id, accentColor };
}
