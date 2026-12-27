import { api } from '../api.js';

// Unsaved changes to some of the server's settings. Only those keys are
// sent, so that one page can't undo what was changed on another.
export function settingsDraft(keys, getSettings, onsettings) {
	const read = () => Object.fromEntries(keys.map((k) => [k, getSettings()[k]]));
	let value = $state.raw(read());
	let busy = $state(false);
	let error = $state(null);
	let saved = $state(false);
	const compare = (a) => JSON.stringify(keys.map((k) => a[k] ?? null));

	return {
		get value() {
			return value;
		},
		set value(v) {
			value = v;
			saved = false;
		},
		get bar() {
			return { dirty: compare(value) !== compare(getSettings()), busy, error, done: saved, onsave: this.save, ondiscard: this.discard };
		},
		discard() {
			value = read();
			error = null;
		},
		async save() {
			busy = true;
			error = null;
			try {
				// The server always wants a name.
				onsettings(await api.updateSettings({ appName: getSettings().appName, ...value }));
				value = read();
				saved = true;
			} catch (e) {
				error = e.message;
			} finally {
				busy = false;
			}
		},
	};
}
