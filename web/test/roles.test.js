import assert from 'node:assert/strict';
import test from 'node:test';
import { byArea, isPowerful, togglePermission } from '../src/lib/roles.js';

test('ticking a permission also ticks the one it needs', () => {
	assert.deepEqual(togglePermission([], 'containers.logs', true), ['containers.logs', 'containers.view']);
	assert.deepEqual(togglePermission(['containers.view'], 'containers.logs', true), ['containers.view', 'containers.logs']);
	assert.deepEqual(togglePermission([], 'audit.view', true), ['audit.view']);
});

test('unticking one also unticks what depends on it', () => {
	assert.deepEqual(togglePermission(['containers.view', 'containers.logs', 'audit.view'], 'containers.view', false), ['audit.view']);
	assert.deepEqual(togglePermission(['containers.view', 'containers.logs'], 'containers.logs', false), ['containers.view']);
});

test('groups keep their order, and risky roles are marked', () => {
	const list = [{ id: 'a', area: 'One' }, { id: 'b', area: 'Two', risk: 'x' }, { id: 'c', area: 'One' }];
	assert.deepEqual(byArea(list).map((g) => [g.name, g.items.length]), [['One', 2], ['Two', 1]]);
	assert.equal(isPowerful({ permissions: ['a', 'c'] }, list), false);
	assert.equal(isPowerful({ permissions: ['b'] }, list), true);
	assert.equal(isPowerful(undefined, list), false);
});
