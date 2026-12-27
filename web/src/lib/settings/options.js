// The choices for how ServerDash looks, shared by personal preferences and
// the server's defaults. The server checks the same ids (customization.go).
export const themes = [
	{ id: 'auto', label: 'Match device' },
	{ id: 'dark', label: 'Dark' },
	{ id: 'graphite', label: 'Graphite' },
	{ id: 'midnight', label: 'Midnight' },
	{ id: 'terminal', label: 'Terminal' },
	{ id: 'contrast', label: 'High contrast' },
	{ id: 'light', label: 'Light' },
	{ id: 'paper', label: 'Paper' },
];
export const fonts = [
	{ id: 'modern', label: 'Modern' },
	{ id: 'classic', label: 'Classic' },
	{ id: 'rounded', label: 'Rounded' },
	{ id: 'mono', label: 'Monospace' },
];
export const densities = [
	{ id: 'comfortable', label: 'Comfortable' },
	{ id: 'compact', label: 'Compact' },
];
export const radii = [
	{ id: 'sharp', label: 'Sharp' },
	{ id: 'soft', label: 'Soft' },
	{ id: 'default', label: 'Default' },
	{ id: 'round', label: 'Round' },
];
export const patterns = [
	{ id: 'none', label: 'None' },
	{ id: 'grid', label: 'Grid' },
	{ id: 'dots', label: 'Dots' },
	{ id: 'radiant', label: 'Glow' },
];
export const widths = [
	{ id: 'full', label: 'Full' },
	{ id: 'half', label: 'Half' },
	{ id: 'third', label: 'Third' },
];
export const refreshRates = [
	{ id: 2, label: '2 s' },
	{ id: 5, label: '5 s' },
	{ id: 10, label: '10 s' },
	{ id: 30, label: '30 s' },
	{ id: 60, label: '1 min' },
];
export const accents = ['#ffb020', '#55b5ff', '#65db93', '#b18cff', '#ff6f9c', '#ff7a45', '#2dd4bf'];

// Which settings belong to which page, so each one saves only its own.
export const lookKeys = ['theme', 'accentColor', 'fontFamily', 'density', 'borderRadius', 'backgroundPattern'];
export const dashboardKeys = ['refreshSeconds', 'warnThreshold', 'critThreshold', 'showSystem', 'showContainers', 'widgetLayout'];
