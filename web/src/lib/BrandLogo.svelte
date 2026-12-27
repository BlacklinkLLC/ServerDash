<script>
	let { branding, size = 22 } = $props();
</script>

{#if branding?.logoUrl}
	<img class="logo" class:dark={branding.logoLightUrl} src={branding.logoUrl} alt={branding.appName} style="height: {size}px" />
	{#if branding.logoLightUrl}<img class="logo light" src={branding.logoLightUrl} alt={branding.appName} style="height: {size}px" />{/if}
{:else}
	<span class="mark" style="width: {size}px; height: {size}px; font-size: {size * 0.55}px">
		{(branding?.appName ?? 'S').charAt(0).toUpperCase()}
	</span>
{/if}

<style>
	.logo {
		width: auto;
		object-fit: contain;
	}
	/* Which one shows depends on the theme. */
	:global([data-theme='light']) .dark,
	:global([data-theme='dark']) .light {
		display: none;
	}
	.mark {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		flex-shrink: 0;
		border-radius: 8px;
		background: var(--accent);
		color: var(--accent-ink);
		font-family: var(--font-display);
		font-weight: 800;
	}
</style>
