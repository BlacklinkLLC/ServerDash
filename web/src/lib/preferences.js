import { accentVars } from './color.js';
import { dashboardKeys, lookKeys } from './settings/options.js';
import { findTheme, resolveTheme } from './themes.js';

export const preferenceKeys = [...lookKeys, ...dashboardKeys, 'myThemes'];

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
	const own = pick(preferences);
	const theme = findTheme(own.theme, { ...global, ...own });
	// Someone may have picked a shared theme that was deleted since.
	if (!theme) delete own.theme;
	else if (theme.accent) own.accentColor ??= theme.accent;
	return { ...global, ...own };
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

const deviceLight = globalThis.matchMedia?.('(prefers-color-scheme: light)');
let shown;
function applyColors() {
	const root = document.documentElement;
	const { mode, vars } = resolveTheme(shown?.theme, shown, deviceLight?.matches);
	root.dataset.theme = mode;
	for (const [name, value] of Object.entries({ ...vars, ...accentVars(shown?.accentColor || '#ffb020') })) root.style.setProperty(name, value);
}
// The device may switch by itself in the evening.
deviceLight?.addEventListener('change', applyColors);

export function applyAppearance(settings) {
	document.title = settings?.appName || 'ServerDash';
	const root = document.documentElement;
	shown = settings;
	applyColors();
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
