# Remote browser

**Tools → Browser** is a real Chromium browser that runs on the server and shows up in your dashboard. Use it for pages only the server can reach, such as a router, a database console, or an app on `localhost`.

It needs a [native install](install.md#native), and only admins can use it at first.

## Set it up

Chromium isn't included, because it's large. Install it on the server:

```sh
DIR=/usr/local/lib/serverdash-chromium
sudo npm install --prefix $DIR playwright
sudo PLAYWRIGHT_BROWSERS_PATH=$DIR/browsers $DIR/node_modules/.bin/playwright install chromium
sudo serverdash config set CHROMIUM_RUNTIME $DIR
```

This needs Node and npm on the server. On Debian and Ubuntu, add `--with-deps` after `install` to also get the system libraries Chromium needs.

Then open **Tools → Browser** and type an address.

## Using it

Click, scroll and type as usual. **Fullscreen** makes it bigger. **Open tab** opens the address in your own browser instead, which only works if your computer can reach it too.

## Good to know

- **It's on the server's network.** It can open internal pages and files that you can't reach yourself, which is why it's a separate [permission](access.md#permissions).
- **Chromium's own sandbox is off,** because it runs as root. Use it for pages you trust, not to browse the web.
- It uses a fair amount of memory while it's open. Leaving the page closes it.

## If it doesn't start

| Message | What to do |
| --- | --- |
| "chromium browser requires node on the server" | Install Node, and make sure root can run `node` |
| "chromium browser bridge is not installed" | You have a container install, or ServerDash can't find its folder. It needs a [native install](install.md#native) |
| Anything about a missing module or browser | Check that `serverdash config get CHROMIUM_RUNTIME` is the folder you installed to |
| Anything about a missing `.so` file | Chromium needs system libraries. Use `--with-deps` on Debian and Ubuntu, or install the libraries it names |

`PLAYWRIGHT_BROWSERS_PATH` and `SERVERDASH_PLAYWRIGHT_MODULE` set the browser folder and the Playwright file one by one, if yours are somewhere else.


---

[← All guides](README.md)
