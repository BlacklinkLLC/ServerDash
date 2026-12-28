import assert from 'node:assert/strict';
import test from 'node:test';
import { describeDevice, isPhone, passkeyProblem } from '../src/lib/twostep.js';

test('devices get a name people recognize', () => {
	const webkit = 'AppleWebKit/537.36 (KHTML, like Gecko)';
	const cases = {
		'Firefox on Linux': 'Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0',
		'Chrome on Windows': `Mozilla/5.0 (Windows NT 10.0; Win64; x64) ${webkit} Chrome/140.0.0.0 Safari/537.36`,
		'Edge on Windows': `Mozilla/5.0 (Windows NT 10.0; Win64; x64) ${webkit} Chrome/140.0.0.0 Safari/537.36 Edg/140.0.0.0`,
		'Chrome on Android': `Mozilla/5.0 (Linux; Android 10; K) ${webkit} Chrome/140.0.0.0 Mobile Safari/537.36`,
		'Safari on iPhone': 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1',
		'Safari on Mac': 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15',
		curl: 'curl/8.9.1',
		'Unknown device': '',
	};
	for (const [name, agent] of Object.entries(cases)) assert.equal(describeDevice(agent), name);
	assert.equal(describeDevice(undefined), 'Unknown device');
	assert.ok(isPhone(cases['Safari on iPhone']) && !isPhone(cases['Safari on Mac']));
});

test('passkeys are only offered where they can work', () => {
	const at = (hostname) => ({ hostname });
	assert.equal(passkeyProblem(at('dash.example.com'), true, {}), null);
	assert.equal(passkeyProblem(at('localhost'), true, {}), null);
	assert.match(passkeyProblem(at('192.168.1.5'), false, {}), /IP address/);
	assert.match(passkeyProblem(at('[::1]'), true, {}), /IP address/);
	assert.match(passkeyProblem(at('nas.local'), false, {}), /HTTPS/);
	assert.match(passkeyProblem(at('dash.example.com'), true, null), /doesn't support/);
});
