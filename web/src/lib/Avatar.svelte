<script>
	// Someone's picture, or their initial.
	let { user, size = 30 } = $props();
	let failed = $state(null); // the address that didn't load
</script>

<span class="avatar" style="width: {size}px; height: {size}px; font-size: {Math.round(size * 0.42)}px" aria-hidden="true">
	{#if user.avatarUrl && failed !== user.avatarUrl}
		<img src={user.avatarUrl} alt="" onerror={() => (failed = user.avatarUrl)} />
	{:else}
		{user.username.charAt(0).toUpperCase()}
	{/if}
</span>

<style>
	.avatar {
		display: grid;
		place-items: center;
		flex: none;
		overflow: hidden;
		border: 1px solid var(--border-strong);
		border-radius: 50%;
		background: var(--accent-soft);
		color: var(--accent-text);
		font-weight: 600;
		line-height: 1;
	}
	img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
</style>
