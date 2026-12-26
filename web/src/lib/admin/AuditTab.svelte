<script>
	import { api } from '../api.js';

	const areas = {
		auth: 'Sign-ins', user: 'Users', container: 'Containers', image: 'Images', kubernetes: 'Kubernetes',
		shell: 'Shell sessions', script: 'Scripts', workflow: 'Workflows', automation: 'Automations',
		service: 'Services', process: 'Processes', plugin: 'Plugins', cluster: 'Cluster', settings: 'Settings', audit: 'Audit log',
	};
	const results = { success: 'Success', denied: 'Denied', failed: 'Failed' };

	let user = $state('');
	let area = $state('');
	let result = $state('');
	let q = $state('');
	let from = $state('');
	let to = $state('');

	let entries = $state([]);
	let users = $state([]);
	let more = $state(false);
	let error = $state(null);
	let loading = $state(false);
	let latest = 0;

	// Dates are the viewer's own days; "to" includes the whole day.
	const dayStart = (d, add = 0) => {
		const [y, m, day] = d.split('-').map(Number);
		return new Date(y, m - 1, day + add).toISOString();
	};
	let filters = $derived(
		Object.fromEntries(
			Object.entries({ user, area, result, q: q.trim(), from: from && dayStart(from), to: to && dayStart(to, 1) }).filter(([, v]) => v),
		),
	);

	async function load(older = false) {
		const turn = ++latest;
		loading = true;
		try {
			const page = await api.audit(older ? { ...filters, before: entries.at(-1).id } : filters);
			if (turn !== latest) return; // a newer filter is already loading
			entries = older ? [...entries, ...page.entries] : page.entries;
			users = page.users;
			more = page.more;
			error = null;
		} catch (e) {
			if (turn === latest) error = e.message;
		} finally {
			if (turn === latest) loading = false;
		}
	}

	$effect(() => {
		void filters;
		const t = setTimeout(() => load(), 200);
		return () => clearTimeout(t);
	});

	function describe(action) {
		const [a, verb] = action.split('.');
		return `${areas[a] ?? a}: ${verb.replaceAll('-', ' ')}`;
	}
</script>

<div class="tab">
	<div class="filters">
		<input type="search" placeholder="Search" aria-label="Search" bind:value={q} />
		<select aria-label="User" bind:value={user}>
			<option value="">Everyone</option>
			{#each users as u (u)}<option value={u}>{u}</option>{/each}
		</select>
		<select aria-label="Type" bind:value={area}>
			<option value="">Everything</option>
			{#each Object.entries(areas) as [id, label] (id)}<option value={id}>{label}</option>{/each}
		</select>
		<select aria-label="Result" bind:value={result}>
			<option value="">Any result</option>
			{#each Object.entries(results) as [id, label] (id)}<option value={id}>{label}</option>{/each}
		</select>
		<label>From <input type="date" bind:value={from} max={to || undefined} /></label>
		<label>To <input type="date" bind:value={to} min={from || undefined} /></label>
		<span class="export">
			<a class="btn subtle" href={api.auditExportUrl(filters, 'csv')} download>Export CSV</a>
			<a class="btn subtle" href={api.auditExportUrl(filters, 'json')} download>Export JSON</a>
		</span>
	</div>

	{#if error}<p class="error" role="alert">{error}</p>{/if}

	<div class="scroll">
		<table class="token-table">
			<thead>
				<tr><th>Time</th><th>Who</th><th>What</th><th>Target</th><th>Result</th><th>Address</th><th>Details</th></tr>
			</thead>
			<tbody>
				{#each entries as e (e.id)}
					<tr>
						<td class="time">{new Date(e.at).toLocaleString()}</td>
						<td title={e.role}>{e.user || '—'}</td>
						<td>{describe(e.action)}</td>
						<td class="wrap">{e.target || '—'}</td>
						<td class={e.result}>{results[e.result] ?? e.result}</td>
						<td class="muted">{e.ip || '—'}</td>
						<td class="muted wrap">{e.detail}</td>
					</tr>
				{:else}
					<tr><td colspan="7" class="muted">{loading ? 'Loading…' : 'Nothing matches.'}</td></tr>
				{/each}
			</tbody>
		</table>
	</div>
	{#if more}
		<button class="btn subtle more" disabled={loading} onclick={() => load(true)}>Show older</button>
	{/if}
</div>

<style>
	.tab {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	.filters {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px;
	}
	.filters input,
	.filters select {
		width: auto;
		padding: 8px 10px;
	}
	label {
		display: flex;
		align-items: center;
		gap: 6px;
		font-size: 12px;
		color: var(--muted-strong);
	}
	.export {
		display: flex;
		gap: 6px;
		margin-left: auto;
	}
	.export a {
		text-decoration: none;
	}
	.scroll {
		overflow-x: auto;
	}
	.time {
		white-space: nowrap;
	}
	.wrap {
		overflow-wrap: anywhere;
		min-width: 120px;
	}
	.muted {
		color: var(--muted-strong);
	}
	.success {
		color: var(--success);
	}
	.denied {
		color: var(--warning);
	}
	.failed,
	.error {
		color: var(--danger);
	}
	.more {
		align-self: center;
	}
</style>
