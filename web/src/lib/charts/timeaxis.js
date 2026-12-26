// Time-axis math for the history charts, kept free of Svelte so it can be
// tested with plain `node --test`.

const MIN = 60_000;
const HOUR = 60 * MIN;
const DAY = 24 * HOUR;

// span: the period shown. gap: points further apart than this weren't
// recorded in a row (ServerDash was stopped), so the line breaks there.
export const ranges = {
	'1h': { label: '1h', span: HOUR, gap: 2 * MIN },
	'24h': { label: '24h', span: DAY, gap: 15 * MIN },
	'7d': { label: '7d', span: 7 * DAY, gap: 3 * HOUR },
};

const steps = [5 * MIN, 10 * MIN, 15 * MIN, 30 * MIN, HOUR, 2 * HOUR, 3 * HOUR, 6 * HOUR, 12 * HOUR, DAY, 2 * DAY, 7 * DAY];

/** Round local times between start and end, at most `max` of them. */
export function timeTicks(start, end, max = 6) {
	const step = steps.find((s) => (end - start) / s <= max) ?? steps.at(-1);
	const ticks = [];
	const d = new Date(start);
	if (step >= DAY) {
		// Whole days go through the calendar, so a clock change can't shift them off midnight.
		d.setHours(0, 0, 0, 0);
		while (d.getTime() <= end) {
			if (d.getTime() >= start) ticks.push(d.getTime());
			d.setDate(d.getDate() + step / DAY);
		}
		return ticks;
	}
	d.setHours(0, 0, 0, 0);
	const midnight = d.getTime();
	for (let t = midnight + Math.ceil((start - midnight) / step) * step; t <= end; t += step) ticks.push(t);
	return ticks;
}

export function formatTick(t, span, locale = []) {
	const date = new Date(t);
	if (span > DAY) return date.toLocaleDateString(locale, { weekday: 'short', day: 'numeric' });
	return date.toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit' });
}

/** Tooltip time: seconds only matter on the live hour, the day only beyond it. */
export function formatPoint(t, span, locale = []) {
	const time = span > HOUR ? { hour: '2-digit', minute: '2-digit' } : { hour: '2-digit', minute: '2-digit', second: '2-digit' };
	const day = span > HOUR ? { weekday: 'short', month: 'short', day: 'numeric' } : {};
	return new Date(t).toLocaleString(locale, { ...day, ...time });
}

/** Index of the time in `times` (ascending) closest to t, or -1. */
export function nearest(times, t) {
	if (!times.length) return -1;
	let lo = 0;
	let hi = times.length - 1;
	while (lo < hi) {
		const mid = (lo + hi) >> 1;
		if (times[mid] < t) lo = mid + 1;
		else hi = mid;
	}
	return lo > 0 && t - times[lo - 1] <= times[lo] - t ? lo - 1 : lo;
}

/** Splits times into [first, last] index runs with no gap longer than `gap`. */
export function segments(times, gap) {
	const out = [];
	let first = 0;
	for (let i = 1; i <= times.length; i++) {
		if (i === times.length || times[i] - times[i - 1] > gap) {
			out.push([first, i - 1]);
			first = i;
		}
	}
	return out;
}
