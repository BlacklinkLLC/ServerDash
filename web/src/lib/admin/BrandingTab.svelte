<script>
	import { api } from '../api.js';
	import BrandLogo from '../BrandLogo.svelte';
	import SaveBar from '../settings/SaveBar.svelte';
	import { settingsDraft } from './draft.svelte.js';

	let { settings, onsettings } = $props();
	const draft = settingsDraft(['appName', 'logoHeight', 'faviconFromLogo', 'loginMessage'], () => settings, (s) => onsettings(s));
	const set = (changes) => (draft.value = { ...draft.value, ...changes });
	let shown = $derived({ ...settings, ...draft.value });

	let error = $state(null);
	let busy = $state(false);

	// The logo is saved right away, apart from the rest.
	async function logo(fn) {
		busy = true;
		error = null;
		try {
			onsettings(await fn());
		} catch (e) {
			error = e.message;
		} finally {
			busy = false;
		}
	}
	function upload(e) {
		const file = e.currentTarget.files?.[0];
		e.currentTarget.value = '';
		if (file) logo(() => api.uploadLogo(file));
	}
</script>

<div class="stack">
	{#if error}<p class="error" role="alert">{error}</p>{/if}

	<div class="previews" aria-hidden="true">
		<div class="set-card">
			<small>Top of every page</small>
			<div class="top"><BrandLogo branding={shown} size={Math.min(72, Math.max(16, shown.logoHeight || 22))} /> <b>{shown.appName || 'ServerDash'}</b></div>
		</div>
		<div class="set-card">
			<small>Sign-in page</small>
			<div class="signin"><BrandLogo branding={shown} size={34} /> <b>{shown.appName || 'ServerDash'}</b> <span class="muted">{shown.loginMessage || 'Sign in to continue.'}</span></div>
		</div>
	</div>

	<div class="set-card">
		<label class="set-row">
			<span class="what">Name <small>Shown at the top, in the browser tab and on the sign-in page.</small></span>
			<input value={shown.appName} maxlength="60" placeholder="ServerDash" oninput={(e) => set({ appName: e.currentTarget.value })} />
		</label>
		<div class="set-row">
			<div class="what">Logo <small>PNG, JPEG, SVG, WebP or ICO, up to 2 MB. Saved right away.</small></div>
			<div class="control">
				{#if settings.logoUrl}<button class="btn danger" disabled={busy} onclick={() => logo(api.deleteLogo)}>Remove</button>{/if}
				<label class="btn subtle file">
					{busy ? 'Saving…' : settings.logoUrl ? 'Replace' : 'Upload'}
					<input type="file" aria-label="Upload a logo" accept="image/png,image/jpeg,image/svg+xml,image/webp,image/x-icon" disabled={busy} onchange={upload} />
				</label>
			</div>
		</div>
		<label class="set-row">
			<span class="what">Logo height <small>In pixels, from 16 to 72.</small></span>
			<span class="control"><input type="range" min="16" max="72" value={shown.logoHeight} oninput={(e) => set({ logoHeight: Number(e.currentTarget.value) })} /> <span class="size">{shown.logoHeight} px</span></span>
		</label>
		<label class="set-row">
			<span class="what">Use the logo in browser tabs <small>Once you've uploaded one.</small></span>
			<input type="checkbox" class="switch" checked={shown.faviconFromLogo} onchange={(e) => set({ faviconFromLogo: e.currentTarget.checked })} />
		</label>
		<label class="set-row">
			<span class="what">Sign-in message <small>Anyone who opens the page can read this, so keep it free of secrets.</small></span>
			<input class="long" value={shown.loginMessage} maxlength="200" placeholder="Sign in to continue." oninput={(e) => set({ loginMessage: e.currentTarget.value })} />
		</label>
	</div>
	<p class="muted">The ServerDash and Blacklink Enterprise credits in the footer always stay.</p>
	<SaveBar {...draft.bar} />
</div>

<style>
	.previews {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
		gap: 12px;
	}
	.previews .set-card {
		display: grid;
		grid-template-rows: auto 1fr;
		gap: 12px;
		padding: 14px 16px;
	}
	.previews small {
		color: var(--muted);
		font-size: 12px;
	}
	.previews b {
		font-family: var(--font-display);
		font-size: 16px;
		overflow-wrap: anywhere;
	}
	.top {
		display: flex;
		align-items: center;
		gap: 11px;
		min-height: 72px;
	}
	.signin {
		display: grid;
		justify-items: center;
		align-content: center;
		gap: 6px;
		text-align: center;
		font-size: 13px;
	}
	.set-row > input:not(.switch) {
		flex: 0 1 260px;
	}
	.set-row > input.long {
		flex-basis: 340px;
	}
	input[type='range'] {
		padding: 0;
		accent-color: var(--accent);
	}
	.size {
		min-width: 42px;
		font-size: 12px;
		font-variant-numeric: tabular-nums;
	}
	.file {
		position: relative;
		overflow: hidden;
	}
	.file input {
		position: absolute;
		inset: 0;
		opacity: 0;
		cursor: pointer;
	}
</style>
