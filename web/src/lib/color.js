/** [r, g, b], or NOVA's amber when it isn't a color. */
export function parseHex(hex) {
	const m = /^#?([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i.exec(hex);
	return m ? m.slice(1).map((part) => parseInt(part, 16)) : [255, 176, 32];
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

/** a with this share of b mixed in. */
export function mix(a, b, share) {
	const [x, y] = [parseHex(a), parseHex(b)];
	return toHex(...x.map((n, i) => n + (y[i] - n) * share));
}

export function luminance(hex) {
	const [r, g, b] = parseHex(hex).map((n) => (n / 255 <= 0.04045 ? n / 255 / 12.92 : ((n / 255 + 0.055) / 1.055) ** 2.4));
	return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

/** Every token derived from an accent color, so a custom one looks
 * intentional (soft washes, hover, readable buttons) rather than half-themed. */
export function accentVars(hex) {
	const [r, g, b] = parseHex(hex);
	const color = toHex(r, g, b);
	const dark = toHex(r * 0.12, g * 0.12, b * 0.12);
	const light = luminance(color) + 0.05;
	// Text on the accent: whichever of dark and white stands out more.
	const useDark = light / (luminance(dark) + 0.05) >= 1.05 / light;
	return {
		'--accent': color,
		'--accent-d': toHex(r * 0.8, g * 0.8, b * 0.8),
		'--accent-soft': `rgba(${r}, ${g}, ${b}, 0.12)`,
		'--accent-glow': `rgba(${r}, ${g}, ${b}, 0.08)`,
		'--border-strong': `rgba(${r}, ${g}, ${b}, 0.28)`,
		'--accent-ink': useDark ? dark : '#ffffff',
		'--accent-hover': toHex(...[r, g, b].map((n) => n + (255 - n) * 0.2)),
	};
}

/** Variables as text for a style attribute. */
export const styleText = (vars) =>
	Object.entries(vars)
		.map(([name, value]) => `${name}: ${value}`)
		.join('; ');
