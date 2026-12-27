<script>
	import { onMount } from 'svelte';
	import { api } from '../api.js';
	import Icon from '../Icon.svelte';

	const presets = ['go test ./...', 'npm test', 'npm run build', 'make test', 'pytest', 'cargo test'];
	// The project folder, remembered by this browser.
	const dirKey = 'serverdash-test-dir';

	let scripts = $state([]);
	let name = $state('');
	let command = $state('');
	let dir = $state(localStorage.getItem(dirKey) ?? '');
	let result = $state(null);
	let running = $state(false);
	let error = $state('');

	onMount(async () => {
		try {
			scripts = await api.scripts();
		} catch (e) {
			error = e.message;
		}
	});

	function submit(e) {
		e.preventDefault();
		run({ name: name.trim() || command.trim().split('\n')[0], command, dir: dir.trim() });
	}

	async function run(test) {
		running = true;
		result = null;
		if (test.dir !== undefined) localStorage.setItem(dirKey, test.dir);
		error = '';
		try {
			result = await api.runTest(test);
		} catch (e) {
			error = e.message;
		} finally {
			running = false;
		}
	}
</script>

{#if error}<p class="error" role="alert">{error}</p>{/if}

<div class="columns">
	<div class="stack">
		<form class="panel" onsubmit={submit}>
			<label>
				Command
				<textarea class="mono" rows="3" bind:value={command} placeholder="npm test" spellcheck="false" required></textarea>
			</label>
			<div class="presets">
				{#each presets as p (p)}<button class="btn subtle small mono" type="button" onclick={() => (command = p)}>{p}</button>{/each}
			</div>
			<label>
				Folder to run it in
				<input class="mono" bind:value={dir} placeholder="/path/to/your/project" spellcheck="false" />
			</label>
			<label>
				Name <input bind:value={name} placeholder="Optional" />
			</label>
			<button class="btn primary" type="submit" disabled={running || !command.trim()}><Icon name="Play" size={13} /> {running ? 'Running…' : 'Run'}</button>
		</form>

		{#if scripts.length}
			<div class="panel">
				<h4>Saved scripts</h4>
				<p class="muted">These runs are kept in the script's history.</p>
				{#each scripts as script (script.id)}
					<div class="saved">
						<span class="cut" title={script.name}>{script.name}</span>
						<button class="btn subtle small" disabled={running} onclick={() => run({ scriptId: script.id, name: script.name })}><Icon name="Play" size={12} /> Run</button>
					</div>
				{/each}
			</div>
		{/if}
	</div>

	<div class="panel result" aria-live="polite">
		{#if result}
			<header>
				<span class="state"><span class="status-dot {result.ok ? 'good' : 'critical'}"></span> <b>{result.ok ? 'Passed' : 'Failed'}</b> <span class="muted cut">{result.name}</span></span>
				<span class="muted">Exit code {result.exitCode}, {(result.durationMs / 1000).toFixed(1)} s</span>
			</header>
			<pre>{result.output || '(no output)'}</pre>
		{:else}
			<div class="waiting muted"><Icon name={running ? 'Hourglass' : 'Beaker'} size={26} /> {running ? 'Running…' : 'The output shows up here.'}</div>
		{/if}
	</div>
</div>

<style>
	.columns {
		display: grid;
		grid-template-columns: minmax(280px, 380px) minmax(0, 1fr);
		gap: 16px;
		align-items: start;
	}
	.stack,
	form {
		display: grid;
		gap: 14px;
	}
	label {
		display: grid;
		gap: 6px;
		font-size: 12px;
		color: var(--muted);
	}
	textarea {
		resize: vertical;
	}
	.presets {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
		margin-top: -4px;
	}
	h4 {
		margin: 0;
		font-family: var(--font-sans);
		font-size: 14px;
	}
	h4 + p {
		margin: 4px 0 10px;
		font-size: 12px;
	}
	.saved {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 10px;
		padding: 8px 0;
		border-top: 1px solid var(--border);
	}
	.result {
		min-height: 320px;
	}
	.result header {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: 6px 14px;
		margin-bottom: 12px;
	}
	pre {
		max-height: 62vh;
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
	.waiting {
		display: grid;
		place-items: center;
		align-content: center;
		gap: 12px;
		min-height: 280px;
	}
	@media (max-width: 1100px) {
		.columns {
			grid-template-columns: minmax(0, 1fr);
		}
		.result,
		.waiting {
			min-height: 160px;
		}
	}
</style>
