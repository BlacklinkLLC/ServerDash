// Passkeys in the browser, and naming the devices someone is signed in on.

const toBase64 = (buffer) =>
	btoa(String.fromCharCode(...new Uint8Array(buffer)))
		.replaceAll('+', '-')
		.replaceAll('/', '_')
		.replace(/=+$/, '');
const fromBase64 = (text) => Uint8Array.from(atob(text.replaceAll('-', '+').replaceAll('_', '/')), (c) => c.charCodeAt(0));

// Browsers only allow passkeys over HTTPS or on localhost, and never for an
// address that's just numbers.
export function passkeyProblem(at = window.location, secure = window.isSecureContext, browser = window.PublicKeyCredential) {
	if (/^[\d.]+$|^\[/.test(at.hostname)) return "Passkeys need a name in the address bar, and this is an IP address.";
	if (!secure) return 'Passkeys need HTTPS.';
	if (!browser) return "This browser doesn't support passkeys.";
	return null;
}

// What browsers say about these is written for developers.
function plainly(e) {
	if (e.name === 'NotAllowedError') return new Error("The passkey wasn't used. Try again, or use another way.");
	if (e.name === 'InvalidStateError') return new Error('This device already has a passkey for your account.');
	return e;
}

export async function createPasskey({ challenge, user, username, have }, appName) {
	try {
		const made = await navigator.credentials.create({
			publicKey: {
				challenge: fromBase64(challenge),
				rp: { name: appName, id: window.location.hostname },
				user: { id: fromBase64(user), name: username, displayName: username },
				// ES256 and RS256, which the server knows.
				pubKeyCredParams: [-7, -257].map((alg) => ({ type: 'public-key', alg })),
				excludeCredentials: have.filter((k) => k.host === window.location.hostname).map((k) => ({ type: 'public-key', id: fromBase64(k.id) })),
				authenticatorSelection: { userVerification: 'preferred' },
				attestation: 'none',
			},
		});
		const key = made.response.getPublicKey?.();
		if (!key) throw new Error("This browser or passkey isn't supported. Try another one.");
		return {
			id: made.id,
			clientData: toBase64(made.response.clientDataJSON),
			authData: toBase64(made.response.getAuthenticatorData()),
			publicKey: toBase64(key),
		};
	} catch (e) {
		throw plainly(e);
	}
}

export async function usePasskey(challenge, ids) {
	try {
		const used = await navigator.credentials.get({
			publicKey: {
				challenge: fromBase64(challenge),
				rpId: window.location.hostname,
				allowCredentials: ids.map((id) => ({ type: 'public-key', id: fromBase64(id) })),
				userVerification: 'preferred',
			},
		});
		return {
			id: used.id,
			clientData: toBase64(used.response.clientDataJSON),
			authData: toBase64(used.response.authenticatorData),
			signature: toBase64(used.response.signature),
		};
	} catch (e) {
		throw plainly(e);
	}
}

// Browsers name each other in what they say about themselves, so the most
// specific come first.
const browsers = [
	[/\bEdgA?\/|EdgiOS\//, 'Edge'],
	[/\bOPR\//, 'Opera'],
	[/SamsungBrowser\//, 'Samsung Internet'],
	[/Firefox\/|FxiOS\//, 'Firefox'],
	[/Chrome\/|CriOS\//, 'Chrome'],
	[/Version\/[\d.]+.*Safari\//, 'Safari'],
	[/^curl\//, 'curl'],
];
const systems = [
	[/iPhone/, 'iPhone'],
	[/iPad/, 'iPad'],
	[/Android/, 'Android'],
	[/Windows/, 'Windows'],
	[/CrOS/, 'ChromeOS'],
	[/Mac OS X|Macintosh/, 'Mac'],
	[/Linux/, 'Linux'],
];

export function describeDevice(agent = '') {
	const find = (list) => list.find(([pattern]) => pattern.test(agent))?.[1];
	const browser = find(browsers);
	const system = find(systems);
	if (browser && system) return `${browser} on ${system}`;
	return browser ?? system ?? 'Unknown device';
}

export const isPhone = (agent = '') => /iPhone|Android|iPad/.test(agent);
