import { applyAccentColor } from './color.js';
import { dashboardKeys, lookKeys } from './settings/options.js';

export const preferenceKeys = [...lookKeys, ...dashboardKeys];

// Only the given settings that have a value, always in the same order, so two
// sets can be compared as text.
export function pick(settings, keys = preferenceKeys) {
	return Object.fromEntries(keys.filter((k) => settings?.[k] !== undefined && settings[k] !== null).map((k) => [k, settings[k]]));
}

export const same = (a, b, keys) => JSON.stringify(pick(a, keys)) === JSON.stringify(pick(b, keys));

const defaultWidths = {
	health: 'full',
	gauges: 'full',
	cpuChart: 'half',
	memChart: 'half',
	netChart: 'full',
	diskChart: 'half',
	volumeChart: 'half',
	cores: 'half',
	disks: 'half',
	containers: 'half',
	processes: 'half',
};

export function mergeSettings(global, preferences = {}) {
	return { ...global, ...pick(preferences) };
}

export function resolveWidgetLayout(settings, pluginWidgets = []) {
	const catalog = settings?.widgetCatalog ?? [];
	const builtins = ['health', 'gauges', 'cpuChart', 'memChart', 'netChart', 'diskChart', 'volumeChart', 'cores', 'disks', 'containers', 'processes'];
	const known = new Set([...builtins, ...catalog.map((item) => item.id)]);
	if (Array.isArray(settings?.widgetLayout) && settings.widgetLayout.length) {
		return settings.widgetLayout.filter((item) => known.has(item.id));
	}
	const items = builtins.map((id) => ({
		id,
		enabled: true,
		width: catalog.find((item) => item.id === id)?.width || defaultWidths[id] || 'half',
	}));
	for (const item of pluginWidgets) {
		items.push({ id: item.id, enabled: true, width: item.widget?.wide ? 'full' : 'half' });
	}
	return items;
}

// Every widget there is, for the layout editor: the shown ones in order, then
// the rest. Without a saved layout they are all on, as on the dashboard.
export function editableWidgets(settings) {
	const saved = Boolean(settings?.widgetLayout?.length);
	const items = resolveWidgetLayout(settings).map((item) => ({ ...item }));
	for (const { id, width } of settings?.widgetCatalog ?? []) {
		if (!items.some((item) => item.id === id)) items.push({ id, enabled: !saved, width: width || 'half' });
	}
	return items;
}

export const resolveTheme = (theme, deviceIsLight) => (theme === 'auto' ? (deviceIsLight ? 'light' : 'dark') : theme || 'dark');

const deviceLight = globalThis.matchMedia?.('(prefers-color-scheme: light)');
let theme;
const applyTheme = () => (document.documentElement.dataset.theme = resolveTheme(theme, deviceLight?.matches));
// The device may switch by itself in the evening.
deviceLight?.addEventListener('change', applyTheme);

export function applyAppearance(settings) {
	document.title = settings?.appName || 'ServerDash';
	applyAccentColor(settings?.accentColor || '#ffb020');
	const root = document.documentElement;
	theme = settings?.theme;
	applyTheme();
	root.dataset.density = settings?.density || 'comfortable';
	root.dataset.font = settings?.fontFamily || 'modern';
	root.dataset.radius = settings?.borderRadius || 'default';
	root.dataset.pattern = settings?.backgroundPattern || 'none';
	updateFavicon(settings?.logoUrl, settings?.faviconFromLogo !== false);
}

function updateFavicon(logoUrl, enabled) {
	let link = document.querySelector('link[data-serverdash-favicon]');
	if (enabled && logoUrl) {
		if (!link) {
			link = document.createElement('link');
			link.rel = 'icon';
			link.dataset.serverdashFavicon = 'true';
			document.head.appendChild(link);
		}
		link.href = logoUrl;
		return;
	}
	link?.remove();
}
