<script>
	// Where to turn for help, if an admin added a link.
	let { branding } = $props();
</script>

{#if branding?.helpUrl}
	<a href={branding.helpUrl} target="_blank" rel="noopener noreferrer">{branding.helpLabel || 'Get help'}</a>
{/if}

<style>
	a {
		color: var(--muted-strong);
		font-size: 12px;
		text-align: center;
		text-underline-offset: 3px;
	}
</style>
