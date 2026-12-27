function hexToRgb(hex) {
	const m = /^#?([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i.exec(hex);
	if (!m) return { r: 255, g: 176, b: 32 }; // falls back to NOVA's amber
	return { r: parseInt(m[1], 16), g: parseInt(m[2], 16), b: parseInt(m[3], 16) };
}

function toHex(...rgb) {
	return `#${rgb
		.map((n) =>
			Math.max(0, Math.min(255, Math.round(n)))
				.toString(16)
				.padStart(2, '0'),
		)
		.join('')}`;
}

function luminance(...rgb) {
	const [r, g, b] = rgb.map((n) => (n / 255 <= 0.04045 ? n / 255 / 12.92 : ((n / 255 + 0.055) / 1.055) ** 2.4));
	return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

/** Every token derived from an accent color, so a custom one looks
 * intentional (soft washes, hover, readable buttons) rather than half-themed. */
export function accentVars(hex) {
	const { r, g, b } = hexToRgb(hex);
	const dark = [r, g, b].map((n) => n * 0.12);
	const light = luminance(r, g, b) + 0.05;
	// Text on the accent: whichever of dark and white stands out more.
	const useDark = light / (luminance(...dark) + 0.05) >= 1.05 / light;
	return {
		'--accent': toHex(r, g, b),
		'--accent-d': toHex(r * 0.8, g * 0.8, b * 0.8),
		'--accent-soft': `rgba(${r}, ${g}, ${b}, 0.12)`,
		'--accent-glow': `rgba(${r}, ${g}, ${b}, 0.08)`,
		'--border-strong': `rgba(${r}, ${g}, ${b}, 0.28)`,
		'--accent-ink': useDark ? toHex(...dark) : '#ffffff',
		'--accent-hover': toHex(...[r, g, b].map((n) => n + (255 - n) * 0.2)),
	};
}

export function applyAccentColor(hex) {
	const root = document.documentElement.style;
	for (const [name, value] of Object.entries(accentVars(hex))) root.setProperty(name, value);
}

/** The same tokens for a style attribute. */
export const accentStyle = (hex) =>
	Object.entries(accentVars(hex))
		.map(([name, value]) => `${name}: ${value}`)
		.join('; ');
