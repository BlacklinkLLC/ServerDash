import assert from 'node:assert/strict';
import { test } from 'node:test';
import { formatTick, nearest, ranges, segments, timeTicks } from '../src/lib/charts/timeaxis.js';

test('ticks land on round local times inside every range', () => {
	const end = new Date(2026, 2, 20, 14, 37, 12).getTime();
	for (const { span } of Object.values(ranges)) {
		const ticks = timeTicks(end - span, end);
		assert.ok(ticks.length >= 3 && ticks.length <= 7, `${ticks.length} ticks`);
		for (const t of ticks) {
			assert.ok(t >= end - span && t <= end);
			assert.equal(new Date(t).getMinutes() % 5, 0);
			assert.equal(new Date(t).getSeconds(), 0);
		}
	}
});

test('week ticks are local midnights', () => {
	const end = new Date(2026, 2, 20, 14, 37).getTime();
	const ticks = timeTicks(end - ranges['7d'].span, end, 7);
	assert.equal(ticks.length, 7);
	for (const t of ticks) assert.equal(new Date(t).getHours(), 0);
});

test('tick labels show days for a week and times for a day', () => {
	const t = new Date(2026, 2, 20, 14, 30).getTime();
	assert.match(formatTick(t, ranges['7d'].span, 'en-US'), /Fri/);
	assert.match(formatTick(t, ranges['24h'].span, 'en-GB'), /^14:30$/);
});

test('nearest picks the closest point', () => {
	const times = [0, 10, 20, 100];
	assert.equal(nearest(times, -5), 0);
	assert.equal(nearest(times, 14), 1);
	assert.equal(nearest(times, 61), 3);
	assert.equal(nearest(times, 500), 3);
	assert.equal(nearest([], 5), -1);
});

test('a long gap splits the line', () => {
	assert.deepEqual(segments([0, 5, 10, 100, 105], 20), [[0, 2], [3, 4]]);
	assert.deepEqual(segments([], 20), []);
	assert.deepEqual(segments([7], 20), [[0, 0]]);
});
