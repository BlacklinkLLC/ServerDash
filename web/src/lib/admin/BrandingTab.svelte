<script>
	import Announcement from '../Announcement.svelte';
	import { api } from '../api.js';
	import BrandLogo from '../BrandLogo.svelte';
	import HelpLink from '../HelpLink.svelte';
	import Choices from '../settings/Choices.svelte';
	import SaveBar from '../settings/SaveBar.svelte';
	import { settingsDraft } from './draft.svelte.js';
	import Icon from '../Icon.svelte';

	let { settings, onsettings } = $props();
	const keys = ['appName', 'headerText', 'logoHeight', 'faviconFromLogo', 'loginMessage', 'helpLabel', 'helpUrl', 'announcement', 'announcementLevel'];
	const draft = settingsDraft(keys, () => settings, (s) => onsettings(s));
	const set = (changes) => (draft.value = { ...draft.value, ...changes });
	let shown = $derived({ ...settings, ...draft.value });

	const levels = [
		{ id: 'info', label: 'Info' },
		{ id: 'warning', label: 'Warning' },
		{ id: 'critical', label: 'Critical' },
	];

	let error = $state(null);
	let busy = $state(null); // the image being saved

	// Images are saved right away, apart from the rest.
	async function image(name, fn) {
		busy = name;
		error = null;
		try {
			onsettings(await fn());
		} catch (e) {
			error = e.message;
		} finally {
			busy = null;
		}
	}
	function upload(name, e) {
		const file = e.currentTarget.files?.[0];
		e.currentTarget.value = '';
		if (file) image(name, () => api.uploadBrandImage(name, file));
	}
</script>

{#snippet picture(name, url, label, about, types)}
	<div class="set-row">
		<div class="what">{label} <small>{about}</small></div>
		<div class="control">
			{#if url}
				<img class="thumb" src={url} alt="" />
				<button class="btn danger" disabled={busy} aria-label="Remove: {label}" onclick={() => image(name, () => api.deleteBrandImage(name))}><Icon name="Trash" size={13} /> Remove</button>
			{/if}
			<label class="btn subtle file">
				<Icon name="Upload" size={13} /> {busy === name ? 'Saving…' : url ? 'Replace' : 'Upload'}
				<input type="file" aria-label="Upload: {label}" accept={types} disabled={busy} onchange={(e) => upload(name, e)} />
			</label>
		</div>
	</div>
{/snippet}

<div class="stack">
	{#if error}<p class="error" role="alert">{error}</p>{/if}

	<div class="previews" aria-hidden="true" inert>
		<div class="set-card">
			<small>Top of every page</small>
			<div class="top">
				<BrandLogo branding={shown} size={Math.min(72, Math.max(16, shown.logoHeight || 22))} />
				<div>{#if shown.headerText}<span class="eyebrow">{shown.headerText}</span>{/if}<b>{shown.appName || 'ServerDash'}</b></div>
			</div>
		</div>
		<div class="set-card signin" class:pictured={settings.signInImageUrl} style:--picture={settings.signInImageUrl && `url("${settings.signInImageUrl}")`}>
			<small>Sign-in page</small>
			<div class="box"><BrandLogo branding={shown} size={34} /> <b>{shown.appName || 'ServerDash'}</b> <span class="muted">{shown.loginMessage || 'Sign in to continue.'}</span> <HelpLink branding={shown} /></div>
		</div>
	</div>

	<div class="set-card">
		<header><h3><Icon name="Flag" size={17} /> Name and logo</h3></header>
		<label class="set-row">
			<span class="what">Name <small>Shown at the top, in the browser tab and on the sign-in page.</small></span>
			<input value={shown.appName} maxlength="60" placeholder="ServerDash" oninput={(e) => set({ appName: e.currentTarget.value })} />
		</label>
		<label class="set-row">
			<span class="what">Text above the name <small>Leave it empty to show only the name.</small></span>
			<input value={shown.headerText} maxlength="40" oninput={(e) => set({ headerText: e.currentTarget.value })} />
		</label>
		{@render picture('logo', settings.logoUrl, 'Logo', 'PNG, JPEG, SVG, WebP or ICO, up to 2 MB. Pictures are saved right away.', 'image/png,image/jpeg,image/svg+xml,image/webp,image/x-icon')}
		{#if settings.logoUrl || settings.logoLightUrl}
			{@render picture('logo-light', settings.logoLightUrl, 'Logo for light themes', 'For a logo that gets lost on a light background. Without one, the logo above is used everywhere.', 'image/png,image/jpeg,image/svg+xml,image/webp,image/x-icon')}
			<label class="set-row">
				<span class="what">Logo height <small>In pixels, from 16 to 72.</small></span>
				<span class="control"><input type="range" min="16" max="72" value={shown.logoHeight} oninput={(e) => set({ logoHeight: Number(e.currentTarget.value) })} /> <span class="size">{shown.logoHeight} px</span></span>
			</label>
		{/if}
		{@render picture('favicon', settings.faviconUrl, 'Browser tab icon', 'A small square picture, up to 1 MB.', 'image/png,image/svg+xml,image/webp,image/x-icon')}
		{#if settings.logoUrl && !settings.faviconUrl}
			<label class="set-row">
				<span class="what">Use the logo in browser tabs <small>Until you upload a tab icon.</small></span>
				<input type="checkbox" class="switch" checked={shown.faviconFromLogo} onchange={(e) => set({ faviconFromLogo: e.currentTarget.checked })} />
			</label>
		{/if}
	</div>

	<div class="set-card">
		<header><h3><Icon name="Fingerprint" size={17} /> Sign-in page</h3><p class="muted">Anyone who opens the page can see all of this, so keep it free of secrets.</p></header>
		<label class="set-row">
			<span class="what">Message</span>
			<input class="long" value={shown.loginMessage} maxlength="200" placeholder="Sign in to continue." oninput={(e) => set({ loginMessage: e.currentTarget.value })} />
		</label>
		{@render picture('sign-in-image', settings.signInImageUrl, 'Background picture', 'PNG, JPEG, SVG or WebP, up to 8 MB. Smaller ones load faster.', 'image/png,image/jpeg,image/svg+xml,image/webp')}
		<label class="set-row">
			<span class="what">Help link <small>A web address, or mailto: and an email address. Also shown to people waiting for approval.</small></span>
			<input class="long" value={shown.helpUrl} maxlength="300" placeholder="https://" oninput={(e) => set({ helpUrl: e.currentTarget.value })} />
		</label>
		{#if shown.helpUrl}
			<label class="set-row">
				<span class="what">Text of the help link</span>
				<input value={shown.helpLabel} maxlength="40" placeholder="Get help" oninput={(e) => set({ helpLabel: e.currentTarget.value })} />
			</label>
		{/if}
	</div>

	<div class="set-card">
		<header><h3><Icon name="Announcement" size={17} /> Announcement</h3><p class="muted">A line at the top of every page, sign-in page included. People can close it, except a critical one.</p></header>
		<label class="set-row">
			<span class="what">Text <small>Empty means there is none.</small></span>
			<input class="long" value={shown.announcement} maxlength="300" placeholder="Restarting tonight at 22:00" oninput={(e) => set({ announcement: e.currentTarget.value })} />
		</label>
		{#if shown.announcement}
			<div class="set-row">
				<div class="what">Kind</div>
				<div class="control"><Choices label="Kind" options={levels} value={shown.announcementLevel} onpick={(v) => set({ announcementLevel: v })} /></div>
			</div>
			<div class="strip"><Announcement branding={shown} preview /></div>
		{/if}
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
	.eyebrow {
		display: block;
		font-size: 9px;
		font-weight: 600;
		letter-spacing: 0.14em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.box {
		display: grid;
		justify-items: center;
		align-content: center;
		justify-self: center;
		gap: 6px;
		text-align: center;
		font-size: 13px;
	}
	.pictured {
		background:
			linear-gradient(color-mix(in srgb, var(--bg) 25%, transparent), color-mix(in srgb, var(--bg) 85%, transparent)),
			var(--picture) center / cover !important;
	}
	.pictured small {
		color: var(--text);
	}
	.pictured .box {
		padding: 14px 22px;
		border-radius: var(--radius);
		background: var(--surface);
	}
	.set-card > header {
		padding-bottom: 6px;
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
	.thumb {
		max-width: 90px;
		height: 34px;
		border-radius: 6px;
		object-fit: contain;
	}
	.strip {
		padding: 0 18px 18px;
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
