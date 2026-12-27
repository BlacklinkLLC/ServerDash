<script>
	import { api } from '../api.js';
	import Avatar from '../Avatar.svelte';
	import { squarePicture } from '../picture.js';
	import Icon from '../Icon.svelte';

	let { user, onuser } = $props();

	let picture = $state({});
	let busy = $state(false);
	let error = $state(null);
	api.profileAvatar().then((p) => (picture = p)).catch(() => {});

	async function run(fn) {
		busy = true;
		error = null;
		try {
			picture = await fn();
			onuser(await api.me());
		} catch (e) {
			error = e.message;
		} finally {
			busy = false;
		}
	}
	function upload(e) {
		const file = e.currentTarget.files?.[0];
		e.currentTarget.value = '';
		if (file) run(async () => api.uploadAvatar(await squarePicture(file)));
	}
	const notes = {
		upload: 'You chose this picture here.',
		sso: 'From the account you sign in with. It stays up to date by itself.',
	};
</script>

<div class="set-card">
	<div class="profile">
		<Avatar {user} size={84} />
		<div class="who">
			<b>{user.username}</b>
			<span class="muted">{user.roleName}</span>
		</div>
	</div>
	<div class="set-row">
		<div class="what">Picture <small>{(user.avatarUrl && notes[picture.source]) || 'Without one, your initial is shown.'} You and people who manage users can see it.</small></div>
		<div class="control">
			{#if user.avatarUrl}<button class="btn subtle" disabled={busy} onclick={() => run(api.removeAvatar)}><Icon name="Trash" size={13} /> Remove</button>{/if}
			{#if picture.signIn && picture.source !== 'sso'}<button class="btn subtle" disabled={busy} onclick={() => run(api.useSignInAvatar)}><Icon name="Key" size={13} /> Use my sign-in picture</button>{/if}
			<label class="btn file">
				<Icon name="Upload" size={13} /> {busy ? 'Saving…' : user.avatarUrl ? 'Replace' : 'Upload'}
				<input type="file" aria-label="Upload a picture" accept="image/*" disabled={busy} onchange={upload} />
			</label>
		</div>
	</div>
	{#if error}<p class="set-row problem" role="alert">{error}</p>{/if}
</div>

<style>
	.profile {
		display: flex;
		align-items: center;
		gap: 18px;
		padding: 20px 18px;
		border-bottom: 1px solid var(--border);
	}
	.who {
		display: grid;
		gap: 3px;
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.who b {
		font-family: var(--font-display);
		font-size: 18px;
	}
	.problem {
		color: var(--danger);
	}
	.file {
		position: relative;
		overflow: hidden;
	}
	.file input {
		position: absolute;
		inset: 0;
		opacity: 0;
		cursor: pointer;
	}
</style>
