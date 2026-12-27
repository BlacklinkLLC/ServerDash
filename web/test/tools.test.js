import assert from 'node:assert/strict';
import test from 'node:test';
import { crumbs, groupPorts, isVirtual, reachOf, serviceState, trafficRates } from '../src/lib/tools/data.js';

test('a port open on IPv4 and IPv6 is one row', () => {
	const rows = groupPorts([
		{ protocol: 'tcp', address: '0.0.0.0', port: 80, pid: 7, process: 'web' },
		{ protocol: 'tcp6', address: '::', port: 80, pid: 7, process: 'web' },
		{ protocol: 'udp', address: '0.0.0.0', port: 80, pid: 7, process: 'web' },
		{ protocol: 'tcp', address: '127.0.0.1', port: 80, pid: 9, process: 'other' },
	]);
	assert.deepEqual(rows.map((r) => [r.protocol, r.pid, r.addresses.length, r.reach]), [['tcp', 7, 2, 'all'], ['udp', 7, 1, 'all'], ['tcp', 9, 1, 'local']]);
});

test('only loopback counts as this server only', () => {
	assert.equal(reachOf(['127.0.0.53', '::1']), 'local');
	assert.equal(reachOf(['127.0.0.1', '192.168.1.5']), 'some');
	assert.equal(reachOf(['127.0.0.1', '::']), 'all');
});

test('container networks are told apart from real ones', () => {
	for (const n of ['lo', 'br-63a0317c160a', 'docker0', 'veth12ab']) assert.ok(isVirtual(n), n);
	for (const n of ['eth0', 'enp4s0', 'wlo1', 'tailscale0', 'bond0', 'br0']) assert.ok(!isVirtual(n), n);
});

test('traffic rates, including a counter that started over', () => {
	const r = trafficRates([{ name: 'a', rxBytes: 100, txBytes: 500 }], [{ name: 'a', rxBytes: 300, txBytes: 10 }, { name: 'new', rxBytes: 9, txBytes: 9 }], 2);
	assert.deepEqual(r, { a: { rx: 100, tx: 0 } });
});

test('service states in plain words', () => {
	assert.equal(serviceState({ active: 'active', sub: 'running' }).label, 'Running');
	assert.equal(serviceState({ active: 'active', sub: 'exited' }).label, 'Finished');
	assert.equal(serviceState({ active: 'failed', sub: 'failed' }).dot, 'critical');
	assert.equal(serviceState({ active: 'inactive', sub: 'dead' }).label, 'Stopped');
});

test('breadcrumbs lead to each folder', () => {
	assert.deepEqual(crumbs('/var/log').map((c) => c.path), ['/', '/var', '/var/log']);
	assert.deepEqual(crumbs('/').map((c) => c.path), ['/']);
});
