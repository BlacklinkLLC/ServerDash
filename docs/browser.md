# Remote browser

A Chromium browser that runs on the server.

Tools → **Browser** is an admin-only remote browser. It launches a real headless Chromium session on the ServerDash host, streams JPEG screencast frames into the dashboard, and forwards clicks, scrolling, and keyboard input back to Chromium. Because it is Chromium, client-side routing, CORS, cookies, media, and complex pages such as YouTube behave like a normal browser instead of a rewritten proxy page. **Open tab** launches the live URL in your own browser, and **Fullscreen** expands the remote display.

The Chromium runtime is installed separately from the dashboard:

```sh
npm install --prefix ~/.local/lib/serverdash-chromium playwright
PLAYWRIGHT_BROWSERS_PATH=~/.local/lib/serverdash-chromium/browsers \
  ~/.local/lib/serverdash-chromium/node_modules/.bin/playwright install chromium
```

`SERVERDASH_CHROMIUM_RUNTIME` points ServerDash at that directory; `SERVERDASH_PLAYWRIGHT_MODULE` and `PLAYWRIGHT_BROWSERS_PATH` override the module and browser paths individually.

The lightweight proxy fallback is turned off. It would serve other sites' pages from ServerDash's own address, where their scripts could act with your admin session.

---

[← Back to the README](../README.md)
