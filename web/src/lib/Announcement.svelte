<script>
	// preview: always shown, for the Branding page.
	let { branding, preview = false } = $props();

	const key = 'serverdash-announcement-closed';
	const stored = () => {
		try {
			return localStorage.getItem(key);
		} catch {
			return null; // private windows may not allow it
		}
	};
	let closed = $state(stored());
	let level = $derived(branding?.announcementLevel ?? 'info');
	let text = $derived(branding?.announcement);
	// Tied to the text, so that a new one shows up again.
	let hidden = $derived(!preview && level !== 'critical' && closed === text);

	function close() {
		closed = text;
		try {
			localStorage.setItem(key, text);
		} catch {
			// Then it's back after a reload.
		}
	}
</script>

{#if text && !hidden}
	<div class="announcement {level}" role={preview ? undefined : 'status'}>
		<span>{text}</span>
		{#if level !== 'critical' && !preview}<button type="button" onclick={close}>Close</button>{/if}
	</div>
{/if}

<style>
	.announcement {
		--tone: var(--accent);
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 14px;
		padding: 10px 24px;
		border-bottom: 1px solid color-mix(in srgb, var(--tone) 35%, transparent);
		background: color-mix(in srgb, var(--tone) 14%, var(--surface));
		color: var(--text);
		font-size: 13px;
		line-height: 1.45;
	}
	.warning {
		--tone: var(--warning);
	}
	.critical {
		--tone: var(--danger);
	}
	span {
		min-width: 0;
		overflow-wrap: anywhere;
	}
	button {
		padding: 0;
		border: 0;
		background: none;
		color: var(--muted-strong);
		font-size: 12px;
		text-decoration: underline;
		text-underline-offset: 3px;
	}
</style>
