<script>
	import { api } from '../api.js';
	import Icon from '../Icon.svelte';

	let status = $state(null);
	let error = $state(null);
	let checking = $state(true);
	let applying = $state(false);
	let done = $state(false); // just updated
	let problem = $state(null); // what an update that failed said, by line

	async function check() {
		checking = true;
		error = null;
		try {
			status = await api.updateStatus();
		} catch (e) {
			error = e.message;
		} finally {
			checking = false;
		}
	}
	check();

	async function apply() {
		if (!confirm('Pull the latest code and rebuild? ServerDash will restart — this page will briefly disconnect.')) return;
		problem = null;
		done = false;
		applying = true;
		error = null;
		try {
			await api.applyUpdate();
			follow();
		} catch (e) {
			// Someone else started one: watch that instead.
			if (e.status === 409) return follow();
			error = e.message;
			applying = false;
		}
	}

	// ServerDash forgets the update when it restarts, so once it answers and
	// knows of none, the update is through.
	async function follow() {
		applying = true;
		while (!gone) {
			await new Promise((r) => (timer = setTimeout(r, 2500)));
			let p;
			try {
				p = await api.updateProgress();
			} catch (e) {
				// Not answering is what a restart looks like. An answer that
				// says no is a version from before this could be followed.
				if (e.status !== 404 && e.status !== 401) continue;
				p = {};
			}
			if (gone || p.running) continue;
			if (p.failed) problem = p.log ?? [];
			else {
				await check();
				done = !status?.error && status?.commitsBehind === 0;
				if (!done && !status?.error) problem = ['It ended, but ServerDash is still on the old version.'];
			}
			break;
		}
		applying = false;
	}

	// Still going, for someone who left this page and came back.
	let gone = false;
	let timer;
	api.updateProgress().then((p) => p.running && !applying && follow()).catch(() => {});
	$effect(() => () => {
		gone = true;
		clearTimeout(timer);
	});
</script>

<div class="tab">
	<p class="intro">
		Updating gets the latest version, rebuilds ServerDash and restarts it, so this page disconnects for a moment. Your
		users, settings, scripts and workflows stay as they are.
	</p>

	{#if error}
		<p class="error">{error}</p>
	{/if}

	{#if problem && !applying}
		<div class="block" role="alert">
			<p class="error"><b>The update didn't work.</b> ServerDash is still running the version it had.</p>
			{#if problem.length}<pre>{problem.join('\n')}</pre>{/if}
			<p class="muted">You can also update from a terminal on the server: <code>sudo serverdash update</code></p>
		</div>
	{:else if done && !applying}
		<div class="block" role="status">
			<p><b>Updated.</b> <button class="btn subtle" onclick={() => location.reload()}><Icon name="Refresh" size={13} /> Load the new dashboard</button></p>
		</div>
	{/if}

	{#if checking && !applying}
		<p class="muted">Checking…</p>
	{:else if applying}
		<div class="block" role="status">
			<p><b>Updating…</b></p>
			<p>This takes a few minutes. ServerDash restarts at the end, and this page says when it's done. You can leave it.</p>
		</div>
	{:else if !status?.enabled}
		{#if status?.directory}
			<div class="block">
				<p>ServerDash was installed from <code>{status.directory}</code>, but its container can't open that folder. To update from here, add this line under <code>volumes:</code> in <code>docker-compose.yml</code>, then run <code>docker compose up -d</code>:</p>
				<pre>- {status.directory}:{status.directory}</pre>
				<p class="muted">On Fedora, RHEL and other systems with SELinux, end the line with <code>:Z</code>.</p>
			</div>
		{:else}
			<p class="muted">
				ServerDash couldn't find the git checkout it was installed from, so it can't update itself. If there is one, set
				<code>SERVERDASH_INSTALL_DIR</code> to its folder in <code>.env</code> and restart ServerDash.
			</p>
		{/if}
	{:else if status.error}
		<p class="error">{status.error}</p>
		<button class="btn subtle" onclick={check}><Icon name="Refresh" size={13} /> Retry</button>
	{:else}
		<div class="block">
			<div class="row">
				<span class="badge-pill {status.commitsBehind > 0 ? 'accent' : 'success'}">
					{status.commitsBehind > 0 ? `${status.commitsBehind} commit${status.commitsBehind === 1 ? '' : 's'} behind` : 'up to date'}
				</span>
				<span class="muted mono">{status.currentCommit} → {status.remoteCommit}</span>
				<span class="muted">on {status.branch}</span>
			</div>

			{#if status.log?.length}
				<ul class="log">
					{#each status.log as line (line)}
						<li>{line}</li>
					{/each}
				</ul>
			{/if}

			<div class="row">
				<button class="btn subtle" onclick={check}><Icon name="Refresh" size={13} /> Check again</button>
				{#if status.commitsBehind > 0}
					<button class="btn primary" onclick={apply}><Icon name="Download" size={13} /> Update now</button>
				{/if}
			</div>
		</div>
	{/if}
</div>

<style>
	.tab {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	.intro {
		margin: 0;
		color: var(--muted);
		font-size: 13px;
		max-width: 640px;
	}
	.block p {
		margin: 0;
		font-size: 13px;
		line-height: 1.5;
	}
	pre {
		margin: 0;
		padding: 10px 12px;
		overflow-x: auto;
		border-radius: 8px;
		background: var(--sur2);
		font-size: 12px;
	}
	.muted {
		color: var(--muted-strong);
		font-size: 12px;
	}
	.mono {
		font-family: var(--font-mono);
	}
	.error {
		color: var(--danger);
		font-size: 13px;
	}
	.block {
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: 14px;
		padding: 18px;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.row {
		display: flex;
		align-items: center;
		gap: 10px;
		flex-wrap: wrap;
	}
	.log {
		margin: 0;
		padding: 0 0 0 18px;
		font-family: var(--font-mono);
		font-size: 11px;
		color: var(--muted-strong);
		max-height: 200px;
		overflow-y: auto;
	}
</style>
