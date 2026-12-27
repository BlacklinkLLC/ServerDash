<script>
	import { api } from '../api.js';
	import Icon from '../Icon.svelte';

	let form = $state(null);
	let saved = $state(null); // what the server has, to spot unsaved changes
	let status = $state(null);
	let resendKey = $state('');
	let smtpPassword = $state('');
	let recipients = $state('');
	let error = $state(null);
	let notice = $state(null);
	let busy = $state(false);

	const fields = [
		'enabled', 'provider', 'from', 'smtpHost', 'smtpPort', 'smtpSecurity', 'smtpUsername',
		'disks', 'diskPercent', 'containers', 'cpu', 'cpuPercent', 'memory', 'memoryPercent', 'sustainedMinutes', 'cooldownMinutes',
	];
	const usualPorts = { starttls: 587, tls: 465, none: 25 };

	let current = $derived(form ? JSON.stringify([form, recipients]) : null);
	let dirty = $derived(current !== saved || Boolean(resendKey) || Boolean(smtpPassword));

	function show(data) {
		status = data;
		form = Object.fromEntries(fields.map((f) => [f, data[f]]));
		recipients = data.recipients.join('\n');
		saved = JSON.stringify([form, recipients]);
		resendKey = '';
		smtpPassword = '';
	}

	api.alerts()
		.then(show)
		.catch((e) => (error = e.message));

	async function run(fn, done) {
		busy = true;
		error = null;
		notice = null;
		try {
			await fn();
			notice = done;
		} catch (e) {
			error = e.message;
		} finally {
			busy = false;
		}
	}

	function save(e) {
		e.preventDefault();
		run(async () => {
			const body = { ...form, recipients: recipients.split(/[\n,;]+/).map((r) => r.trim()).filter(Boolean) };
			// Left blank, a saved secret stays as it is.
			if (resendKey) body.resendKey = resendKey;
			if (smtpPassword) body.smtpPassword = smtpPassword;
			show(await api.updateAlerts(body));
		}, 'Saved.');
	}

	const test = () => run(() => api.testAlert(), `Test email sent. Check ${status.recipients.join(', ')}.`);

	function setSecurity(value) {
		if (Object.values(usualPorts).includes(form.smtpPort)) form.smtpPort = usualPorts[value];
		form.smtpSecurity = value;
	}
</script>

{#if form}
	<form class="tab" onsubmit={save}>
		{#if status.active.length}
			<div class="block problem">
				<strong>Happening now</strong>
				<ul>{#each status.active as a (a)}<li>{a}</li>{/each}</ul>
			</div>
		{/if}
		{#if status.waitingEmails && status.lastError}
			<p class="error">{status.waitingEmails} email{status.waitingEmails === 1 ? '' : 's'} waiting to be sent. Last error: {status.lastError}</p>
		{/if}

		<label class="check"><input type="checkbox" class="switch" bind:checked={form.enabled} /> Send email alerts</label>

		<div class="block">
			<h3><Icon name="Mail" size={17} /> Email provider</h3>
			<div class="row">
				<label class="check"><input type="radio" value="resend" bind:group={form.provider} /> Resend</label>
				<label class="check"><input type="radio" value="smtp" bind:group={form.provider} /> SMTP server</label>
			</div>
			{#if form.provider === 'resend'}
				<label>
					API key
					<input type="password" autocomplete="off" bind:value={resendKey} placeholder={status.hasResendKey ? 'Saved. Enter a new key to replace it.' : 're_…'} />
				</label>
				<p class="muted">The from address must use a domain you've verified with Resend.</p>
			{:else}
				<div class="grid">
					<label>Server <input bind:value={form.smtpHost} placeholder="smtp.example.com" /></label>
					<label>
						Encryption
						<select value={form.smtpSecurity} onchange={(e) => setSecurity(e.currentTarget.value)}>
							<option value="starttls">STARTTLS</option>
							<option value="tls">TLS</option>
							<option value="none">None (trusted local relay)</option>
						</select>
					</label>
					<label>Port <input type="number" min="1" max="65535" bind:value={form.smtpPort} /></label>
					<label>Username <input autocomplete="off" bind:value={form.smtpUsername} placeholder="Leave empty if not needed" /></label>
					<label>
						Password
						<input type="password" autocomplete="new-password" bind:value={smtpPassword} placeholder={status.hasSmtpPassword ? 'Saved. Enter a new one to replace it.' : ''} />
					</label>
				</div>
			{/if}
			<div class="grid">
				<label>From address <input bind:value={form.from} placeholder="ServerDash <alerts@example.com>" /></label>
				<label>Recipients, one per line <textarea rows="2" bind:value={recipients} placeholder="you@example.com"></textarea></label>
			</div>
		</div>

		<div class="block">
			<h3><Icon name="Eye" size={17} /> What to watch</h3>
			<div class="rule">
				<label class="check"><input type="checkbox" class="switch" bind:checked={form.disks} /> Full disks</label>
				<label class="num">at <input type="number" min="1" max="100" bind:value={form.diskPercent} disabled={!form.disks} />% used</label>
			</div>
			<div class="rule">
				<label class="check"><input type="checkbox" class="switch" bind:checked={form.containers} /> Unhealthy or crashed containers</label>
			</div>
			<div class="rule">
				<label class="check"><input type="checkbox" class="switch" bind:checked={form.cpu} /> High CPU</label>
				<label class="num">averaging <input type="number" min="1" max="100" bind:value={form.cpuPercent} disabled={!form.cpu} />%</label>
			</div>
			<div class="rule">
				<label class="check"><input type="checkbox" class="switch" bind:checked={form.memory} /> High memory</label>
				<label class="num">averaging <input type="number" min="1" max="100" bind:value={form.memoryPercent} disabled={!form.memory} />%</label>
			</div>
			<div class="rule">
				<span>CPU and memory must stay high for</span>
				<label class="num"><input type="number" min="1" max="55" bind:value={form.sustainedMinutes} /> minutes</label>
			</div>
			<div class="rule">
				<span>Don't email about the same problem again within</span>
				<label class="num"><input type="number" min="0" max="10080" bind:value={form.cooldownMinutes} /> minutes</label>
			</div>
		</div>

		{#if error}<p class="error" role="alert">{error}</p>{/if}
		{#if notice}<p class="ok" role="status">{notice}</p>{/if}
		<div class="row">
			<button class="btn primary" type="submit" disabled={busy || !dirty}><Icon name="Save" size={13} /> Save</button>
			<button class="btn subtle" type="button" disabled={busy || dirty} title={dirty ? 'Save your changes first' : ''} onclick={test}><Icon name="Send" size={13} /> Send test email</button>
			{#if dirty}<span class="muted">Save before sending a test.</span>{/if}
		</div>
	</form>
{:else if error}
	<p class="error">{error}</p>
{:else}
	<p class="muted">Loading…</p>
{/if}

<style>
	.tab {
		display: flex;
		flex-direction: column;
		gap: 16px;
		max-width: 760px;
	}
	h3 {
		margin: 0;
		font-size: 14px;
	}
	.block {
		display: flex;
		flex-direction: column;
		gap: 12px;
		padding: 16px;
		border: 1px solid var(--border);
		border-radius: 14px;
		background: var(--surface);
	}
	.problem {
		border-color: var(--warning);
	}
	ul {
		margin: 0;
		padding-left: 18px;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
		gap: 12px;
	}
	label {
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 12px;
		color: var(--muted-strong);
	}
	.check,
	.num {
		flex-direction: row;
		align-items: center;
		gap: 8px;
		font-size: 13px;
		color: var(--text);
	}
	.num input {
		width: 76px;
		padding: 7px 9px;
	}
	.row,
	.rule {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 10px 16px;
	}
	.rule {
		justify-content: space-between;
		min-height: 34px;
	}
	p {
		margin: 0;
	}
	.muted {
		color: var(--muted-strong);
		font-size: 12px;
	}
	.error {
		color: var(--danger);
		font-size: 13px;
		overflow-wrap: anywhere;
	}
	.ok {
		color: var(--success);
		font-size: 13px;
	}
</style>
