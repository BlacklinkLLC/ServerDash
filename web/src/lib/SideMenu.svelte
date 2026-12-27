<script>
	// A page with a menu down its side, used by Tools, Admin and Preferences.
	import './tools/tools.css';
	import './settings/settings.css';
	import Icon from './Icon.svelte';

	// groups: [{ name, items: [{ id, label, icon, about, badge? }] }]
	let { label, groups, current, onchoose, children } = $props();
	let item = $derived(groups.flatMap((g) => g.items).find((i) => i.id === current));

	let nav;
	// On a phone the menu scrolls sideways, so keep the chosen item in view.
	$effect(() => {
		void current;
		const on = nav.querySelector('[aria-current]');
		if (on && nav.scrollWidth > nav.clientWidth) nav.scrollTo({ left: on.offsetLeft - (nav.clientWidth - on.offsetWidth) / 2 });
	});
</script>

<section class="tools">
	<nav aria-label={label} bind:this={nav}>
		{#each groups as g (g.name)}
			<div class="group">
				<span class="group-name">{g.name}</span>
				{#each g.items as t (t.id)}
					<button aria-current={current === t.id ? 'page' : undefined} onclick={() => onchoose(t.id)}>
						<Icon name={t.icon} size={16} />
						{t.label}
						{#if t.badge}<span class="badge">{t.badge}</span>{/if}
					</button>
				{/each}
			</div>
		{/each}
	</nav>

	<div class="content">
		<header>
			<h2>{item?.label}</h2>
			<p class="muted">{item?.about}</p>
		</header>
		{@render children()}
	</div>
</section>

<style>
	.tools {
		display: grid;
		grid-template-columns: 200px minmax(0, 1fr);
		gap: 32px;
		align-items: start;
	}
	nav {
		position: sticky;
		top: 84px; /* below the header, which stays in place too */
		display: grid;
		gap: 20px;
	}
	.group {
		display: grid;
		gap: 2px;
	}
	.group-name {
		padding: 0 12px 6px;
		color: var(--muted);
		font-size: 12px;
	}
	nav button {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 9px 12px;
		border: 0;
		border-radius: 10px;
		background: none;
		color: var(--muted-strong);
		font-size: 13px;
		text-align: left;
		white-space: nowrap;
	}
	nav button:hover {
		background: var(--sur2);
	}
	nav button[aria-current] {
		background: var(--accent-soft);
		color: var(--text);
		font-weight: 500;
	}
	nav button[aria-current] :global(.icon) {
		color: var(--accent);
	}
	.badge {
		margin-left: auto;
		padding: 1px 7px;
		border-radius: 999px;
		background: var(--accent);
		color: var(--accent-ink);
		font-size: 11px;
		font-weight: 600;
	}
	.content {
		min-width: 0;
	}
	header {
		margin-bottom: 18px;
	}
	h2 {
		margin: 0;
		font-size: 22px;
	}
	header p {
		margin: 5px 0 0;
		font-size: 13px;
	}
	@media (max-width: 900px) {
		.tools {
			grid-template-columns: minmax(0, 1fr);
			gap: 18px;
		}
		nav {
			position: relative;
			top: 0;
			display: flex;
			gap: 6px;
			margin: 0 -24px;
			padding: 2px 24px;
			overflow-x: auto;
			scrollbar-width: none;
		}
		.group {
			display: flex;
			gap: 6px;
		}
		.group-name {
			display: none;
		}
		nav button {
			min-height: 40px;
			border: 1px solid var(--border);
			background: var(--surface);
		}
	}
</style>
