<script module>
	const ICONS_URL = 'https://cdn.blacklink.net/blacklink-icons.js';
	let libPromise;

	// Names the icon library doesn't have, drawn with one it does: turned by
	// so many degrees, or the closest match. If it adds one, that's used.
	const STAND_INS = {
		ArrowLeft: ['ArrowRight', 180],
		ArrowUp: ['ArrowRight', -90],
		ArrowDown: ['ArrowRight', 90],
		ChevronRight: ['ChevronDown', -90],
		ChevronLeft: ['ChevronDown', 90],
		ChevronUp: ['ChevronDown', 180],
	};

	function loadIcons() {
		libPromise ??= import(/* @vite-ignore */ ICONS_URL)
			.then((m) => {
				m.defineIconElement?.();
				return m;
			})
			.catch((e) => {
				libPromise = undefined;
				throw e;
			});
		return libPromise;
	}
</script>

<script>
	let { name, size = 16, variant = 'mono', label = undefined } = $props();
	let lib = $state.raw(null);
	let [shown, turn] = $derived((!lib?.hasIcon?.(name) && STAND_INS[name]) || [name, 0]);

	$effect(() => {
		let cancelled = false;
		loadIcons().then(
			(m) => {
				if (!cancelled) lib = m;
			},
			() => {
				if (!cancelled) lib = null;
			},
		);
		return () => {
			cancelled = true;
		};
	});
</script>

<span
	class="icon"
	style="width: {size}px; height: {size}px{turn ? `; transform: rotate(${turn}deg)` : ''}"
	role={label ? 'img' : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : 'true'}
>
	{#if lib}
		<blacklink-icon name={shown} {variant} {size} label={label}></blacklink-icon>
	{/if}
</span>

<style>
	.icon {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		flex-shrink: 0;
		line-height: 0;
	}
	.icon :global(svg),
	.icon :global(img) {
		width: 100%;
		height: 100%;
	}
</style>
