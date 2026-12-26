<script>
	import { onDestroy, onMount } from 'svelte';
	import { api } from '../api.js';

	let input = $state('');
	let current = $state('');
	let history = $state([]);
	let index = $state(-1);
	let frameKey = $state(0);
	let loading = $state(false);
	let error = $state(null);
	let forceProxy = $state(false);
	const mode = 'chromium';
	let socket = $state(null);
	let connected = $state(false);
	let frame = $state('');
	let frameWidth = $state(1280);
	let frameHeight = $state(800);
	let canvasEl = $state(null);
	let proxyFrameEl = $state(null);

	let src = $derived(current ? api.browserProxyUrl(current) : '');
	let embedSrc = $derived(current ? youtubeEmbed(current) : null);
	let useEmbed = $derived(Boolean(embedSrc) && !forceProxy);
	let activeSrc = $derived(useEmbed ? embedSrc : src);

	function youtubeEmbed(raw) {
		try {
			const url = new URL(raw);
			const host = url.hostname.replace(/^www\./i, '').toLowerCase();
			if (host === 'youtu.be') {
				const id = url.pathname.slice(1).split('/')[0];
				return id ? `https://www.youtube-nocookie.com/embed/${encodeURIComponent(id)}` : null;
			}
			if (host === 'youtube.com' || host === 'm.youtube.com' || host.endsWith('.youtube.com')) {
				if (url.pathname === '/watch') {
					const id = url.searchParams.get('v');
					return id ? `https://www.youtube-nocookie.com/embed/${encodeURIComponent(id)}` : null;
				}
				if (url.pathname.startsWith('/embed/')) return `${url.origin}${url.pathname}${url.search}`;
			}
		} catch {
			return null;
		}
		return null;
	}

	function normalize(raw) {
		let value = raw.trim();
		if (!value) return '';
		if (!/^https?:\/\//i.test(value)) {
			const local = /^(localhost|127\.|\[::1\]|192\.168\.|10\.|172\.(1[6-9]|2\d|3[01])\.)/i.test(value);
			value = `${local ? 'http' : 'https'}://${value}`;
		}
		try {
			return new URL(value).href;
		} catch {
			throw new Error('Enter a valid URL.');
		}
	}

	function sendChromium(message) {
		if (!socket || socket.readyState !== WebSocket.OPEN) return false;
		socket.send(JSON.stringify(message));
		return true;
	}

	function drawFrame() {
		if (!canvasEl || !frame) return;
		const image = new Image();
		image.onload = () => {
			frameWidth = image.width;
			frameHeight = image.height;
			canvasEl.width = image.width;
			canvasEl.height = image.height;
			const ctx = canvasEl.getContext('2d');
			if (ctx) ctx.drawImage(image, 0, 0);
		};
		image.src = `data:image/jpeg;base64,${frame}`;
	}

	function connectChromium() {
		if (socket && (socket.readyState === WebSocket.OPEN || socket.readyState === WebSocket.CONNECTING)) return;
		try {
			socket = new WebSocket(api.chromiumSocketUrl());
			socket.onopen = () => {
				connected = true;
			};
			socket.onmessage = (event) => {
				try {
					const message = JSON.parse(event.data);
					if (message.type === 'ready') {
						connected = true;
						sendChromium({ type: 'resize', width: 1280, height: 800 });
						if (current) sendChromium({ type: 'navigate', url: current });
					} else if (message.type === 'frame') {
						frame = message.data;
						if (message.width) frameWidth = message.width;
						if (message.height) frameHeight = message.height;
						drawFrame();
						loading = false;
					} else if (message.type === 'url') {
						current = message.url;
						input = message.url;
						loading = false;
					} else if (message.type === 'error') {
						error = message.message;
					} else if (message.type === 'closed') {
						connected = false;
					}
				} catch (e) {
					error = e.message;
				}
			};
			socket.onclose = () => {
				connected = false;
				socket = null;
			};
			socket.onerror = () => {
				error = 'Chromium connection failed.';
			};
		} catch (e) {
			error = e.message;
		}
	}

	function navigate(raw = input) {
		try {
			const url = normalize(raw);
			if (!url) return;
			current = url;
			input = url;
			error = null;
			loading = true;
			if (mode === 'chromium') {
				connectChromium();
				sendChromium({ type: 'navigate', url });
				return;
			}
			const next = history.slice(0, index + 1);
			if (next[next.length - 1] !== url) next.push(url);
			history = next.slice(-30);
			index = history.length - 1;
			frameKey += 1;
		} catch (e) {
			error = e.message;
		}
	}

	function move(delta) {
		const next = index + delta;
		if (next < 0 || next >= history.length) return;
		index = next;
		current = history[index];
		input = current;
		frameKey += 1;
		loading = true;
	}

	function back() {
		if (mode === 'chromium') sendChromium({ type: 'back' });
		else move(-1);
	}

	function forward() {
		if (mode === 'chromium') sendChromium({ type: 'forward' });
		else move(1);
	}

	function reload() {
		if (!current) return;
		loading = true;
		if (mode === 'chromium') sendChromium({ type: 'reload' });
		else frameKey += 1;
	}

	function toggleProxy() {
		forceProxy = !forceProxy;
		frameKey += 1;
		loading = true;
	}

	function openTab() {
		const target = current || input;
		if (!target) return;
		try {
			window.open(normalize(target), '_blank', 'noopener,noreferrer');
		} catch (e) {
			error = e.message;
		}
	}

	function fullscreen() {
		const target = mode === 'chromium' ? canvasEl : proxyFrameEl;
		if (target?.requestFullscreen) target.requestFullscreen();
	}

	async function clearCookies() {
		try {
			if (mode === 'chromium' && sendChromium({ type: 'clearCookies' })) {
				sendChromium({ type: 'reload' });
			} else {
				await api.clearBrowserCookies();
				frameKey += 1;
			}
			error = null;
		} catch (e) {
			error = e.message;
		}
	}

	function canvasPoint(event) {
		const rect = canvasEl.getBoundingClientRect();
		return {
			x: Math.round(((event.clientX - rect.left) / rect.width) * frameWidth),
			y: Math.round(((event.clientY - rect.top) / rect.height) * frameHeight)
		};
	}

	function pointerButton(event) {
		if (event.button === 2) return 'right';
		if (event.button === 1) return 'middle';
		return 'left';
	}

	function onPointerDown(event) {
		event.preventDefault();
		canvasEl?.focus();
		sendChromium({ type: 'mouse', event: 'mousePressed', ...canvasPoint(event), button: pointerButton(event), buttons: event.buttons || 1, clickCount: 1 });
	}

	function onPointerUp(event) {
		event.preventDefault();
		sendChromium({ type: 'mouse', event: 'mouseReleased', ...canvasPoint(event), button: pointerButton(event), buttons: 0, clickCount: 1 });
	}

	function onPointerMove(event) {
		sendChromium({ type: 'mouse', event: 'mouseMoved', ...canvasPoint(event), button: 'none', buttons: event.buttons || 0, clickCount: 0 });
	}

	function onWheel(event) {
		event.preventDefault();
		sendChromium({ type: 'wheel', ...canvasPoint(event), deltaX: event.deltaX, deltaY: event.deltaY });
	}

	function keyModifiers(event) {
		return (event.altKey ? 1 : 0) | (event.ctrlKey ? 2 : 0) | (event.metaKey ? 4 : 0) | (event.shiftKey ? 8 : 0);
	}

	function onKeyDown(event) {
		event.preventDefault();
		const printable = event.key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey;
		sendChromium({
			type: 'key',
			event: 'keyDown',
			key: event.key,
			code: event.code,
			keyCode: event.keyCode,
			modifiers: keyModifiers(event),
			text: printable ? event.key : ''
		});
	}

	function onKeyUp(event) {
		event.preventDefault();
		sendChromium({
			type: 'key',
			event: 'keyUp',
			key: event.key,
			code: event.code,
			keyCode: event.keyCode,
			modifiers: keyModifiers(event)
		});
	}

	onMount(connectChromium);
	onDestroy(() => socket?.close());
</script>

<section class="browser">
	<div class="toolbar">
		<button class="btn subtle" disabled={mode === 'proxy' && index <= 0} onclick={back}>Back</button>
		<button class="btn subtle" disabled={mode === 'proxy' && (index < 0 || index >= history.length - 1)} onclick={forward}>Forward</button>
		<input
			bind:value={input}
			onkeydown={(e) => e.key === 'Enter' && navigate()}
			placeholder="https://example.com or 192.168.1.1"
			spellcheck="false"
		/>
		<button class="btn primary" onclick={() => navigate()}>Go</button>
		<button class="btn subtle" disabled={!current} onclick={reload}>Reload</button>
		<button class="btn subtle" disabled={!current} onclick={openTab}>Open tab</button>
		<button class="btn subtle" disabled={!current} onclick={fullscreen}>Fullscreen</button>
		<button class="btn subtle" onclick={clearCookies}>Clear cookies</button>
		<!-- Proxy mode is switched off: see the note by /api/browser/chromium in api.go. -->
	</div>

	<div class="quick">
		<span class="badge">{mode === 'chromium' ? (connected ? 'Chromium' : 'Connecting') : 'Proxy'}</span>
		<span class="muted">Quick:</span>
		<button class="btn subtle" onclick={() => navigate('https://example.com')}>example.com</button>
		<button class="btn subtle" onclick={() => navigate('http://localhost')}>localhost</button>
		{#if embedSrc && mode === 'proxy'}
			<button class="btn subtle" onclick={toggleProxy}>{forceProxy ? 'Use embed' : 'Use proxy'}</button>
		{/if}
	</div>

	{#if error}
		<p class="error">{error}</p>
	{/if}

	{#if mode === 'chromium'}
		<div class="frame-wrap">
			<canvas
				bind:this={canvasEl}
				width={frameWidth}
				height={frameHeight}
				tabindex="0"
				onpointerdown={onPointerDown}
				onpointerup={onPointerUp}
				onpointermove={onPointerMove}
				onwheel={onWheel}
				onkeydown={onKeyDown}
				onkeyup={onKeyUp}
				oncontextmenu={(e) => e.preventDefault()}
			></canvas>
			{#if !connected}
				<div class="loading">Connecting to Chromium…</div>
			{:else if loading}
				<div class="loading">Loading {current}…</div>
			{:else if !current}
				<div class="empty-overlay">
					<strong>ServerDash Chromium</strong>
					<p>Enter a URL above to drive a real headless Chromium session on the server.</p>
				</div>
			{/if}
		</div>
	{:else if current}
		<div class="frame-wrap">
			{#key frameKey}
				<iframe
					bind:this={proxyFrameEl}
					src={activeSrc}
					title={useEmbed ? 'Embedded video' : 'Proxied web page'}
					allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
					allowfullscreen
					onload={() => (loading = false)}
				></iframe>
			{/key}
			{#if loading}
				<div class="loading">Loading {current}…</div>
			{/if}
		</div>
	{:else}
		<div class="empty">
			<strong>ServerDash Browser</strong>
			<p class="muted">Chromium runs on the server and streams frames here. Open tab launches the live site locally.</p>
		</div>
	{/if}
</section>

<style>
	.browser {
		margin-top: 12px;
	}
	.toolbar {
		display: flex;
		gap: 8px;
		align-items: center;
		flex-wrap: wrap;
	}
	.toolbar input {
		flex: 1;
		min-width: 160px;
	}
	.quick {
		display: flex;
		gap: 8px;
		align-items: center;
		margin-top: 8px;
		flex-wrap: wrap;
	}
	.muted {
		color: var(--muted);
		font-size: 12px;
	}
	.badge {
		padding: 2px 8px;
		border: 1px solid var(--border);
		border-radius: 999px;
		background: rgb(37 99 235 / 12%);
		font-size: 11px;
	}
	.error {
		color: var(--danger);
		font-size: 12px;
	}
	.frame-wrap {
		position: relative;
		margin-top: 12px;
		border: 1px solid var(--border);
		border-radius: 12px;
		overflow: hidden;
		background: #fff;
	}
	canvas {
		display: block;
		width: 100%;
		height: auto;
		border: 0;
		background: #fff;
		touch-action: none;
		outline: none;
	}
	iframe {
		display: block;
		width: 100%;
		height: 620px;
		border: 0;
		background: #fff;
	}
	.loading {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		background: rgb(0 0 0 / 35%);
		color: #fff;
		font-size: 13px;
	}
	.empty-overlay {
		position: absolute;
		inset: 0;
		display: grid;
		place-content: center;
		text-align: center;
		background: rgb(255 255 255 / 92%);
		color: #111827;
	}
	.empty-overlay p {
		margin: 8px auto 0;
		max-width: 420px;
		font-size: 13px;
	}
	.empty {
		padding: 32px;
		margin-top: 12px;
		border: 1px dashed var(--border);
		border-radius: 12px;
		text-align: center;
	}
	.empty p {
		margin: 8px auto 0;
		max-width: 520px;
	}
</style>
