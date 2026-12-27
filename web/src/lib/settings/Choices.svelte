<script>
	let { options, value, onpick, label } = $props();
</script>

<div class="choices" role="group" aria-label={label}>
	{#each options as o (o.id)}
		<button type="button" aria-pressed={value === o.id} onclick={() => onpick(o.id)}>{o.label}</button>
	{/each}
</div>
