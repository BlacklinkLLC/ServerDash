# Troubleshooting

Find what you see, and what to do about it.

**Start here:** `serverdash status` says whether it's running, and `sudo serverdash logs` says why not. If it won't start, try [ServerDash Doctor](command-line.md#serverdash-doctor).

**On this page:** [Opening the dashboard](#opening-the-dashboard) · [Signing in](#signing-in) · [Containers and Kubernetes](#containers-and-kubernetes) · [Missing pages and buttons](#missing-pages-and-buttons) · [Workflows](#workflows) · [Alerts](#alerts) · [Updates](#updates) · [Speed](#speed) · [Ask for help](#ask-for-help)

## Opening the dashboard

**The page doesn't load.**
1. Run `serverdash status`. If it says stopped, run `sudo serverdash start`.
2. On the server, run `curl http://localhost:9900/api/health`. If it answers `{"status":"ok"}`, ServerDash is fine and something blocks the way to it, usually a firewall.
3. If the port is taken by another program, choose another: `sudo serverdash port 9901`.

**"request blocked: it came from another website".** ServerDash doesn't recognize the address you're using. Run `sudo serverdash config set public-host <the name in your address bar>`. If that doesn't help, your proxy changes the `Host` header. See [HTTPS and remote access](https.md#if-it-doesnt-work).

**Live logs or terminals stay empty, but the rest works.** Your proxy doesn't pass WebSockets through. See the [nginx example](https.md#nginx).

**Everything was reset, and it asks for a new admin account.** ServerDash is using an empty database. The log says where at startup: look for `data (users, sessions, …) stored at`. For a container, check that the `serverdash-data` volume is still used: `docker volume ls`. A folder with a new name gets a new volume, and the old one is still there.

## Signing in

**I lost the password the installer showed.** If another person can manage users, they can set a new one under **Admin → Users**. If not, see the next answer.

**No admin can sign in any more.** With root access to the server, you can set a password yourself. This needs `htpasswd` (package `apache2-utils` or `httpd-tools`) and `sqlite3`. On a native install:

```sh
HASH=$(htpasswd -nB admin | cut -d: -f2)     # asks for the new password
sudo serverdash stop
sudo sqlite3 /var/lib/serverdash/serverdash.db \
  "UPDATE users SET password_hash = '$HASH' WHERE username = 'admin';"
sudo serverdash start
```

Replace `admin` with the username. Use at least 8 characters. On a container install, `sqlite3` is already in the container, so set `HASH` the same way and then run:

```sh
sudo docker compose exec serverdash sqlite3 /data/serverdash.db \
  "UPDATE users SET password_hash = '$HASH' WHERE username = 'admin';"
```

**I lost my phone and my recovery codes.** Someone who manages users can press **Turn off two-step** next to your name under **Admin → Users**. If you're the only admin, do it with root access to the server:

```sh
sudo sqlite3 /var/lib/serverdash/serverdash.db "
  DELETE FROM user_totp WHERE user_id = (SELECT id FROM users WHERE username = 'admin');
  DELETE FROM passkeys WHERE user_id = (SELECT id FROM users WHERE username = 'admin');"
```

On a container install, run the same `sqlite3` command through `sudo docker compose exec serverdash`, on `/data/serverdash.db`. Your password works on its own again right away.

**My code is never right.** Codes depend on the time. Check that the clock is right on the server (`timedatectl`) and on your phone. After restoring a backup without `secret.key`, app codes can't be checked at all: use a passkey or a recovery code, then set the app up again.

**My passkey isn't offered.** It only works at the address where you added it, over HTTPS. Open that address, or use another way.

**"too many tries".** After 10 wrong passwords for one account, or 50 in total, your address has to wait up to 15 minutes. To skip the wait, run `sudo serverdash restart`. If this happens to everyone at once, someone may be guessing: look in the audit log, and set [`SERVERDASH_TRUSTED_PROXIES`](configuration.md#behind-a-proxy) if you use a proxy, so ServerDash can tell visitors apart.

**I sign in and get the sign-in page again.** Open the `https://` address, not `http://`. Behind an HTTPS proxy, the browser only keeps the sign-in over HTTPS.

**The setup page wants a code.** Run `sudo serverdash setup-code`.

**Single sign-on works, but the page says I'm waiting.** That's on purpose: an admin has to approve each new person under **Admin → Single sign-on**. The page moves on by itself afterwards.

## Containers and Kubernetes

**No containers are shown, or the Containers page is missing.** ServerDash can't reach Docker or Podman.
- Is it running? `sudo systemctl status docker`
- Podman in a container install: `SERVERDASH_DOCKER_SOCKET` in `.env` has to be [Podman's socket](install.md#podman).
- Podman on a native install: `sudo systemctl enable --now podman.socket`, then `sudo serverdash config set DOCKER_HOST unix:///run/podman/podman.sock`
- Your role may not include seeing containers. Ask an admin.

**The Managed tab isn't there.** [ServerDash Containers](containers.md#serverdash-containers) need a native install, a working Docker or Podman, and a role that can deploy.

**Kubernetes is unavailable.** Container installs need the [kubeconfig mounted](install.md#kubernetes). Native installs need `kubectl` and a kubeconfig that works for root: try `sudo kubectl get pods`.

**A mounted file can't be read on Fedora or RHEL.** That's SELinux. Add `:Z` to the mount. See [SELinux](install.md#selinux).

## Missing pages and buttons

**Tools has no Services or System logs.** They need a [native install](install.md#native).

**Someone doesn't see a page or button.** Their role doesn't include it. See [Permissions](access.md#permissions).

**A plugin says it needs approval.** An admin has to look at what it asks for, under **Plugins → Manage**.

**The remote browser doesn't start.** See [Remote browser](browser.md#if-it-doesnt-start).

## Workflows

**It never runs.** Check that it's turned on. A container or service trigger fires only when something *changes*: a container that was already stopped doesn't count. After it has fired, it waits for the cooldown.

**"no such file or directory" for a folder that exists.** In a container install, that folder has to be [mounted](install.md#folders-for-workflows).

**It runs at the wrong hour.** Daily and weekly schedules have their own time zone, set in the workflow. Cron schedules use the server's, or the container's, which is normally UTC. To choose one in a workflow, start the expression with it: `CRON_TZ=Europe/Paris 0 3 * * *`.

**Git pull fails with "Permission denied" or asks for a password.** It runs as root, so root needs access to the repository. Test with `sudo git -C /opt/app pull`.

**A webhook answers 404.** The token in the address is wrong. **409** means the workflow is turned off. If you get a sign-in page, something in front of ServerDash is [blocking it](https.md#add-cloudflare-access).

## Alerts

**No email arrives.** Press **Send test email** under **Admin → Alerts**. It shows the provider's own error. Then check the spam folder.

**It asks for the API key or password again.** The file `secret.key` is missing or changed, often after a restore. Enter the key again and save.

## Updates

**Admin → Updates can't find or open its folder.** Native installs normally find it. For a container, add the line the page shows. See [Update from the dashboard](install.md#update-from-the-dashboard).

**Update now does nothing.** Versions before December 28, 2026 could say "Update triggered" and then stop without a word on native installs. Run `sudo serverdash update` once; the button works from then on, and shows the reason if an update fails.

**An update stops with a git error.** You changed a file that came with ServerDash. See [Update](maintenance.md#update).

**It doesn't come back after an update.** Run `sudo serverdash logs` for the reason, then [ServerDash Doctor](command-line.md#serverdash-doctor).

## Speed

**ServerDash uses a lot of CPU.** Every open dashboard asks for new numbers again and again. Set the refresh interval to 5 seconds or more under **Admin → Dashboard**, and under **Preferences → Dashboard** if you set your own. Close tabs you don't use.

**The history charts have gaps.** ServerDash only saves numbers while it's running.

## Ask for help

Open an issue at [github.com/BlacklinkLLC/ServerDash/issues](https://github.com/BlacklinkLLC/ServerDash/issues) with:

- what you did, what you expected and what happened
- your system and whether you use Docker, Podman or a native install
- the output of `serverdash version`
- the lines from `sudo serverdash logs` around the time it happened

Issues are public. Read the log lines first and remove addresses, names and anything secret, including webhook addresses.


---

[← All guides](README.md)
