import assert from 'node:assert/strict';
import { test } from 'node:test';
import { overallHealth, statusColor, unhealthyContainers } from '../src/lib/health.js';

const calm = { cpuPercent: 10, memUsedPercent: 20, disks: [{ path: '/', usedPercent: 30 }] };
const sick = { id: 'a', name: 'db', state: 'running', status: 'Up 2 hours (unhealthy)' };
const fine = { id: 'b', name: 'web', state: 'running', status: 'Up 2 hours (healthy)' };

test('only failing health checks count as unhealthy', () => {
	assert.deepEqual(unhealthyContainers([sick, fine, { id: 'c', state: 'exited' }]), [sick]);
});

test('an unhealthy container raises a warning and is returned for its logs', () => {
	const h = overallHealth(calm, [fine, sick], 75, 90);
	assert.equal(h.level, 'warning');
	assert.deepEqual(h.unhealthy, [sick]);
	assert.deepEqual(h.reasons, []);
});

test('the worst resource sets the level', () => {
	const h = overallHealth({ ...calm, cpuPercent: 80, disks: [{ path: '/', usedPercent: 95 }] }, [sick], 75, 90);
	assert.equal(h.level, 'critical');
	assert.deepEqual(h.reasons, ['CPU at 80.0%', 'Disk / at 95.0%']);
});

test('no snapshot is unknown, not healthy', () => {
	assert.equal(overallHealth(null, [], 75, 90).level, 'unknown');
});

test('healthy never uses the brand accent', () => {
	assert.equal(statusColor('good'), 'var(--success)');
	assert.equal(statusColor('warning'), 'var(--warning)');
	assert.equal(statusColor('critical'), 'var(--danger)');
	assert.equal(statusColor('unknown'), 'var(--muted)');
});
