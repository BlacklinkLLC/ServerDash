import os from 'node:os';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

const home = os.homedir();
const browsers = process.env.PLAYWRIGHT_BROWSERS_PATH || path.join(home, '.local', 'lib', 'serverdash-chromium', 'browsers');
process.env.PLAYWRIGHT_BROWSERS_PATH = browsers;
const modulePath = process.env.SERVERDASH_PLAYWRIGHT_MODULE || path.join(home, '.local', 'lib', 'serverdash-chromium', 'node_modules', 'playwright', 'index.mjs');
const { chromium } = await import(pathToFileURL(modulePath).href);

function send(message) {
  process.stdout.write(`${JSON.stringify(message)}\n`);
}

let browser;
let context;
let page;
let cdp;
let closing = false;
let ready = false;
const queued = [];
let width = Number(process.env.SERVERDASH_BROWSER_WIDTH || 1280);
let height = Number(process.env.SERVERDASH_BROWSER_HEIGHT || 800);

async function start() {
  browser = await chromium.launch({
    headless: true,
    args: ['--no-sandbox', '--disable-dev-shm-usage', '--autoplay-policy=no-user-gesture-required']
  });
  context = await browser.newContext({
    viewport: { width, height },
    deviceScaleFactor: 1,
    ignoreHTTPSErrors: true,
    locale: 'en-US'
  });
  page = await context.newPage();
  cdp = await context.newCDPSession(page);
  await cdp.send('Page.enable');
  cdp.on('Page.screencastFrame', async (event) => {
    send({
      type: 'frame',
      data: event.data,
      width: event.metadata?.deviceWidth || width,
      height: event.metadata?.deviceHeight || height
    });
    try {
      await cdp.send('Page.screencastFrameAck', { sessionId: event.sessionId });
    } catch (error) {
      send({ type: 'error', message: String(error) });
    }
  });
  cdp.on('Page.frameNavigated', (event) => {
    if (!event.frame.parentId) send({ type: 'url', url: event.frame.url });
  });
  page.on('close', () => send({ type: 'closed' }));
  await cdp.send('Page.startScreencast', {
    format: 'jpeg',
    quality: 75,
    maxWidth: width,
    maxHeight: height,
    everyNthFrame: 2
  });
  ready = true;
  send({ type: 'ready' });
  for (const message of queued) handle(message).catch((error) => send({ type: 'error', message: String(error) }));
  queued.length = 0;
}

async function resize(message) {
  width = Math.max(320, Math.min(3840, Number(message.width) || width));
  height = Math.max(240, Math.min(2160, Number(message.height) || height));
  await page.setViewportSize({ width, height });
  await cdp.send('Emulation.setDeviceMetricsOverride', {
    width,
    height,
    deviceScaleFactor: 1,
    mobile: false
  });
  await cdp.send('Page.startScreencast', {
    format: 'jpeg',
    quality: 75,
    maxWidth: width,
    maxHeight: height,
    everyNthFrame: 2
  });
}

async function handle(message) {
  if (!ready && message.type !== 'close') {
    queued.push(message);
    return;
  }
  switch (message.type) {
    case 'navigate':
      await page.goto(message.url, { waitUntil: 'domcontentloaded', timeout: 30000 });
      send({ type: 'url', url: page.url() });
      break;
    case 'back':
      await page.goBack({ waitUntil: 'domcontentloaded', timeout: 15000 });
      send({ type: 'url', url: page.url() });
      break;
    case 'forward':
      await page.goForward({ waitUntil: 'domcontentloaded', timeout: 15000 });
      send({ type: 'url', url: page.url() });
      break;
    case 'reload':
      await page.reload({ waitUntil: 'domcontentloaded', timeout: 30000 });
      send({ type: 'url', url: page.url() });
      break;
    case 'resize':
      await resize(message);
      break;
    case 'mouse': {
      const pressed = Number(message.buttons || 0) > 0;
      await cdp.send('Input.dispatchMouseEvent', {
        type: message.event,
        x: Number(message.x) || 0,
        y: Number(message.y) || 0,
        button: pressed ? message.button || 'left' : 'none',
        buttons: Number(message.buttons || 0),
        clickCount: Number(message.clickCount || 1)
      });
      break;
    }
    case 'wheel':
      await cdp.send('Input.dispatchMouseEvent', {
        type: 'mouseWheel',
        x: Number(message.x) || 0,
        y: Number(message.y) || 0,
        button: 'none',
        buttons: 0,
        deltaX: Number(message.deltaX) || 0,
        deltaY: Number(message.deltaY) || 0
      });
      break;
    case 'key': {
      const params = {
        type: message.event === 'keyUp' ? 'keyUp' : 'keyDown',
        key: message.key || '',
        code: message.code || '',
        windowsVirtualKeyCode: Number(message.keyCode || 0),
        nativeVirtualKeyCode: Number(message.keyCode || 0),
        modifiers: Number(message.modifiers || 0)
      };
      if (params.type === 'keyDown' && message.text) params.text = message.text;
      await cdp.send('Input.dispatchKeyEvent', params);
      break;
    }
    case 'insert':
      await cdp.send('Input.insertText', { text: message.text || '' });
      break;
    case 'clearCookies':
      await context.clearCookies();
      break;
    case 'close':
      await shutdown();
      break;
    default:
      send({ type: 'error', message: `Unknown command: ${message.type}` });
  }
}

async function shutdown() {
  if (closing) return;
  closing = true;
  try {
    await browser?.close();
  } catch (error) {
    send({ type: 'error', message: String(error) });
  }
  process.exit(0);
}

process.stdin.setEncoding('utf8');
let buffer = '';
process.stdin.on('data', (chunk) => {
  buffer += chunk;
  let index;
  while ((index = buffer.indexOf('\n')) >= 0) {
    const line = buffer.slice(0, index);
    buffer = buffer.slice(index + 1);
    if (!line.trim()) continue;
    try {
      handle(JSON.parse(line)).catch((error) => send({ type: 'error', message: String(error) }));
    } catch (error) {
      send({ type: 'error', message: String(error) });
    }
  }
});
process.stdin.on('end', shutdown);

await start();
