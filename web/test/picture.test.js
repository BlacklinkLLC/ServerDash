import assert from 'node:assert/strict';
import test from 'node:test';
import { middleSquare } from '../src/lib/picture.js';

test('profile pictures use the middle of the photo', () => {
	assert.deepEqual(middleSquare(400, 300), { x: 50, y: 0, side: 300 });
	assert.deepEqual(middleSquare(100, 260), { x: 0, y: 80, side: 100 });
});
