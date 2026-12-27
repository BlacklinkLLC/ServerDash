<script>
	import { api } from '../api.js';
	import { formatBytes } from '../format.js';
	import Icon from '../Icon.svelte';
	import { crumbs } from './data.js';

	let path = $state('/');
	let draft = $state(null); // the path being typed, while editing it
	let listing = $state(null);
	let error = $state('');
	let loading = $state(false);
	let preview = $state(null);
	let previewText = $state('');

	function ext(entry) {
		const name = entry.name.toLowerCase();
		const dot = name.lastIndexOf('.');
		return dot === -1 ? '' : name.slice(dot);
	}

	function kind(entry) {
		if (entry.isDir) return 'dir';
		const mime = (entry.mime || '').split(';')[0];
		if (mime.startsWith('image/')) return 'image';
		if (mime.startsWith('video/')) return 'video';
		if (mime.startsWith('audio/')) return 'audio';
		if (mime === 'application/pdf') return 'pdf';
		if (mime.startsWith('text/') || ['json', 'js', 'ts', 'svelte', 'go', 'sh', 'py', 'yml', 'yaml', 'toml', 'env', 'log', 'md', 'css', 'html'].includes(ext(entry).replace('.', ''))) return 'text';
		return 'other';
	}

	function iconFor(entry) {
		const k = kind(entry);
		if (k === 'dir') return 'Folder';
		if (k === 'image') return 'Picture';
		if (k === 'video') return 'Camera';
		if (k === 'audio') return 'Music';
		if (/^\.(sh|bash|zsh|py|rb|pl)$/.test(ext(entry))) return 'Script';
		if (/^\.(zip|gz|tgz|xz|bz2|zst|tar|7z|rar|rpm|deb)$/.test(ext(entry))) return 'Package';
		if (/^\.(pem|key|crt|cer|pub)$/.test(ext(entry))) return 'Key';
		if (/^\.(db|sqlite|sqlite3|sql)$/.test(ext(entry))) return 'Stack';
		if (k === 'text') return 'Code';
		return 'Document';
	}

	async function load(next = path) {
		loading = true;
		try {
			listing = await api.files(next);
			path = listing.path;
			draft = null;
			error = '';
		} catch (e) {
			error = e.message;
		} finally {
			loading = false;
		}
	}
	load();

	async function openFile(entry) {
		preview = entry;
		previewText = '';
		if (kind(entry) !== 'text') return;
		try {
			const res = await fetch(api.fileContentUrl(entry.path), { credentials: 'include' });
			if (!res.ok) throw new Error(`${res.status} ${res.statusText}`);
			previewText = await res.text();
		} catch (e) {
			previewText = `Could not load file: ${e.message}`;
		}
	}
	// Hidden columns still count in a colspan, and would add empty ones.
	let width = $state(innerWidth);
	let columns = $derived(width > 720 ? 4 : 2);
</script>

<svelte:window bind:innerWidth={width} />

<div class="toolbar">
	<button class="btn subtle icon-only" title="Up one folder" aria-label="Up one folder" onclick={() => load(listing.parent)} disabled={!listing?.parent || listing.path === '/'}><Icon name="ArrowUp" size={14} /></button>
	{#if draft === null}
		<nav class="crumbs grow" aria-label="Folder">
			{#each crumbs(path) as c, i (c.path)}
				{#if i > 1}<span class="muted" aria-hidden="true">/</span>{/if}
				<button onclick={() => load(c.path)}>{c.name}</button>
			{/each}
		</nav>
		<button class="btn subtle" onclick={() => (draft = path)}><Icon name="Edit" size={13} /> Go to…</button>
	{:else}
		<form class="grow" onsubmit={(e) => { e.preventDefault(); load(draft); }}>
			<!-- svelte-ignore a11y_autofocus -->
			<input class="mono" aria-label="Path" bind:value={draft} autofocus spellcheck="false" onkeydown={(e) => e.key === 'Escape' && (draft = null)} />
			<button class="btn primary" type="submit">Go</button>
			<button class="btn subtle" type="button" onclick={() => (draft = null)}>Cancel</button>
		</form>
	{/if}
	<button class="btn subtle icon-only" title="Refresh" aria-label="Refresh" disabled={loading} onclick={() => load()}><Icon name="Refresh" size={14} /></button>
</div>

{#if error}<p class="error" role="alert">{error}</p>{/if}

{#if listing}
	<div class="sheet" class:loading>
		<table>
			<thead>
				<tr><th>Name</th><th class="size num">Size</th><th class="wide-only when">Changed</th><th class="wide-only get"></th></tr>
			</thead>
			<tbody>
				{#each listing.entries as entry (entry.path)}
					<tr>
						<td>
							<button class="entry" class:folder={entry.isDir} title={entry.name} onclick={() => (entry.isDir ? load(entry.path) : openFile(entry))}>
								<Icon name={iconFor(entry)} size={16} /> <span class="cut">{entry.name}</span>
							</button>
						</td>
						<td class="num muted">{entry.isDir ? '' : formatBytes(entry.size)}</td>
						<td class="wide-only muted">{new Date(entry.modified).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' })}</td>
						<td class="wide-only">
							{#if !entry.isDir}
								<div class="row-actions"><a class="btn subtle small" href={api.fileContentUrl(entry.path, true)} aria-label={`Download ${entry.name}`}><Icon name="Download" size={13} /> Download</a></div>
							{/if}
						</td>
					</tr>
				{:else}
					<tr><td colspan={columns} class="none">This folder is empty.</td></tr>
				{/each}
			</tbody>
		</table>
	</div>
{:else if loading}
	<p class="muted">Loading…</p>
{/if}

{#if preview}
	{@const src = api.fileContentUrl(preview.path)}
	<div class="modal-backdrop" role="presentation" onclick={() => (preview = null)}>
		<div class="modal wide panel" aria-label={preview.name} role="dialog" aria-modal="true" tabindex="-1" onclick={(e) => e.stopPropagation()} onkeydown={(e) => e.key === 'Escape' && (preview = null)}>
			<div class="modal-head">
				<div>
					<h3><Icon name={iconFor(preview)} size={16} /> {preview.name}</h3>
					<p class="muted where">{preview.path} · {formatBytes(preview.size)}</p>
				</div>
				<div class="row-actions">
					<a class="btn subtle" href={api.fileContentUrl(preview.path, true)}><Icon name="Download" size={14} /> Download</a>
					<button class="btn subtle" onclick={() => (preview = null)}>Close</button>
				</div>
			</div>
			{#if kind(preview) === 'image'}
				<img {src} alt={preview.name} />
			{:else if kind(preview) === 'video'}
				<video {src} controls><track kind="captions" /></video>
			{:else if kind(preview) === 'audio'}
				<audio {src} controls></audio>
			{:else if kind(preview) === 'pdf'}
				<iframe {src} title={preview.name}></iframe>
			{:else if kind(preview) === 'text'}
				<pre class="text">{previewText}</pre>
			{:else}
				<div class="panel note"><Icon name="Information" size={18} /> No inline preview for this file type. Download it to open locally.</div>
			{/if}
		</div>
	</div>
{/if}

<style>
	.toolbar > .crumbs {
		flex-basis: 120px;
	}
	.crumbs {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 2px;
		padding: 4px 6px;
		border: 1px solid var(--border);
		border-radius: 10px;
		background: var(--sur2);
	}
	.crumbs button {
		padding: 4px 7px;
		border: 0;
		border-radius: 6px;
		background: none;
		color: var(--muted-strong);
		font-family: var(--font-mono);
		font-size: 12px;
	}
	.crumbs button:hover {
		background: var(--border2);
	}
	.crumbs button:last-child {
		color: var(--text);
		font-weight: 600;
	}
	form {
		display: flex;
		gap: 8px;
	}
	form input {
		flex: 1;
	}
	.loading {
		opacity: 0.6;
	}
	.size {
		width: 100px;
	}
	.when {
		width: 200px;
	}
	.get {
		width: 140px;
	}
	.entry {
		display: flex;
		align-items: center;
		gap: 10px;
		max-width: 100%;
		padding: 3px 0;
		border: 0;
		background: none;
		color: var(--text);
		font-size: 13px;
		text-align: left;
	}
	.entry.folder {
		font-weight: 500;
	}
	.entry.folder :global(.icon) {
		color: var(--accent);
	}
	.entry:hover {
		color: var(--accent);
	}
	.where {
		margin: 0;
		font-size: 12px;
		overflow-wrap: anywhere;
	}
	.modal img,
	.modal video,
	.modal iframe {
		display: block;
		width: 100%;
		max-height: 70vh;
		object-fit: contain;
		border: 1px solid var(--border);
		border-radius: 8px;
		background: #000;
	}
	.modal iframe {
		min-height: 65vh;
	}
	.modal audio {
		width: 100%;
	}
	.modal .text {
		max-height: 68vh;
		margin: 0;
		overflow: auto;
		padding: 12px 14px;
		border-radius: 8px;
		background: var(--bg);
		white-space: pre-wrap;
		overflow-wrap: anywhere;
		font-size: 12px;
		line-height: 1.5;
	}
</style>
