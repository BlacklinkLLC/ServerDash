# ServerDash

A self-hosted dashboard for monitoring your servers and managing the Docker, Podman, and Kubernetes workloads running on them. It ships as a single container, and Blacklink runs it at **server.blacklink.net**.

- **Monitor** CPU, memory, load, and disk usage in real time.
- **Control** containers and pods: create, deploy, start, stop, restart, stream logs, or open a shell.
- **Automate** with scheduled tasks, shell scripts, and block-based deployment workflows.
- **Make it yours**: name, logo, accent color, density, dashboard widgets, and refresh speed are configurable globally or per user, while the required ServerDash/Blacklink footer branding stays fixed.

The UI follows Blacklink's NOVA design system (dark, amber accent). The styles live in `web/src/app.css`.

## Contents

- [Quick start](#quick-start)
- [Installing on a server](#installing-on-a-server)
- [Features](#features)
- [Customization and preferences](#customization-and-preferences)
- [ServerDash Containers](#serverdash-containers)
- [Roles and first run](#roles-and-first-run)
- [Single sign-on](#single-sign-on)
- [Configuration notes](#configuration-notes)
- [Data persistence](#data-persistence)
- [Metrics history](#metrics-history)
- [Email alerts](#email-alerts)
- [Audit log](#audit-log)
- [Workflows](#workflows)
- [Plugins](#plugins)
- [Self-update](#self-update)
- [Web terminal](#web-terminal)
- [Web browser](#web-browser)
- [Architecture](#architecture)
- [Local development](#local-development)
- [Roadmap](#roadmap)

## Quick start

```sh
cp .env.example .env   # set SERVERDASH_PUBLIC_HOST, SERVERDASH_PORT, etc.
docker compose up -d --build
```

ServerDash will be available at `http://localhost:9900` (or whatever `SERVERDASH_PORT` is set to). Open it and create your administrator account to finish setup. For a real deployment, put it behind a reverse proxy (Blacklink uses **server.blacklink.net**).

## Installing on a server

On a bare server, one command does everything:

```sh
curl -fsSL https://raw.githubusercontent.com/BlacklinkLLC/ServerDash/main/install.sh | sudo bash
```

The script installs Docker if it's missing (or Podman, with `--runtime podman`), clones ServerDash to `/opt/serverdash`, builds the image, and runs it as a systemd service. Check on it with `systemctl status serverdash`.

It's safe to re-run, which also upgrades an existing install. Run `install.sh --help` for the full list of options: `--dir`, `--public-host`, `--port`, `--branch`, and `--no-start`.

### Setting up in the browser

Add `--web-setup` (or choose **In your browser** in the interactive installer) to install with defaults and finish on a web page instead of the terminal:

```sh
curl -fsSL https://raw.githubusercontent.com/BlacklinkLLC/ServerDash/main/install.sh | sudo bash -s -- --web-setup
```

The installer prints the dashboard address and a one-time **setup code**. The setup screen asks for that code before it creates the admin account, so nobody who reaches the page first can take over the server. It then walks through branding (name, accent color, theme) and the server's [cluster](#clusters-nodes-and-replicas) role. Lost the code? Run `sudo serverdash setup-code`. Without the installer, set `SERVERDASH_SETUP_CODE` yourself to get the same protection.

### Without Docker (native install)

ServerDash can also run directly on the host, with no container runtime:

```sh
curl -fsSL https://raw.githubusercontent.com/BlacklinkLLC/ServerDash/main/install.sh | sudo bash -s -- --runtime native
```

The interactive installer offers the same choice under "How should ServerDash run?". A native install:

- builds ServerDash from source with `scripts/build-native.sh`. It uses the system's Go and Node if they're new enough (Go 1.21+, Node 20.19+/22.12+), and otherwise downloads official toolchains into `/usr/local/lib/serverdash-toolchain`, used only for building
- runs as one process: the Go binary (`bin/serverdash`) serves both the API and the dashboard, so Node isn't needed at runtime
- runs as the `serverdash` systemd service, reading settings from the same `.env` file and storing data in `/var/lib/serverdash`
- turns on **Tools → Services** (start, stop, restart, enable, or disable systemd services and read their logs) and **Tools → System logs** (search and filter the system journal)

Containers still work if Docker or Podman is installed. Native installs also unlock **ServerDash Containers**, which keep container definitions in ServerDash's own database and can deploy, restart, and roll them back. Without a container runtime, the container sections are simply hidden. `serverdash logs` follows the journal and `serverdash update` rebuilds and restarts; if the service fails to start, run `sudo ./fix.sh` from the checkout for the interactive ServerDash Doctor repair flow. Re-running the installer on an existing native install keeps it native, and switching an existing container install to `--runtime native` stops the old container first; the `serverdash-data` volume isn't migrated automatically.

To run it by hand without the installer:

```sh
scripts/build-native.sh
SERVERDASH_WEB_DIR=$PWD/web/dist SERVERDASH_PORT=9900 SERVERDASH_DB_PATH=/var/lib/serverdash/serverdash.db sudo -E bin/serverdash
```

## Clusters, nodes, and replicas

Several ServerDash instances can be linked so one dashboard manages them all.

- **Primary**: the server you manage the others from. Any server becomes a primary when you create its first join token.
- **Node**: sends the primary its status (CPU, memory, disk, containers) every 15 seconds. If the primary can reach the node's address, you can switch to the node in the header's server picker and use its dashboard, tools, containers, and pods from the primary, with your own role's permissions.
- **Replica**: a node that also mirrors the primary's users (password hashes, never plaintext) and appearance settings, so the same logins and branding work there. A replica's own users are **replaced** by the primary's. Changes sync within one heartbeat.

To add a server, go to **Cluster → Add a server** on the primary, choose Node or Replica, and create a join token (single-use, expires in 1 hour to 7 days). Paste it into the new server's browser setup, or into **Cluster → Join a cluster** on an existing server.

How it works:

- Nodes always connect *to* the primary, so a node behind NAT still reports its status. Managing it from the primary also needs the primary to reach the node's address.
- The primary authenticates to each node with its own random secret. Your session cookie is never forwarded to a node.
- Only server-scoped endpoints (metrics, containers, Kubernetes, tools, services, journal) can be reached through the primary. Users, settings, automation, and cluster settings always stay local to each server.
- Use HTTPS addresses for servers that talk over untrusted networks: heartbeats carry the node's secret and, for replicas, user password hashes.

Removing a node revokes its secret; it keeps running standalone until it joins again. **Leave cluster** on a node does the same from its side, keeping any users and settings it already had.

## Features

**Monitoring**
- Server overview: health banner, resource gauges, and saved CPU, memory, disk, and network [history](#metrics-history) over 1 hour, 24 hours, or 7 days
- Per-core CPU, swap, storage volumes, container summary, and top processes

**Server tools**
- Process manager: search, sort, and stop or kill processes (admin)
- Listening ports and network interfaces
- systemd services and the system journal (native installs)
- Admin-only filesystem browser, host PTY terminal, saved-test runner, and a Chromium-powered remote browser with live screencast

**Containers and pods**
- One **Containers** page that switches between Docker/Podman and Kubernetes, with the choice remembered in the browser
- Docker and Podman: create and remove containers, pull/remove images, start/stop/restart, live log streaming, and an admin-only [web terminal](#web-terminal)
- Adopt an already-running container into [ServerDash Containers](#serverdash-containers), preserving its image, env vars, ports, volumes, command, and restart policy (native installs only)
- [ServerDash Containers](#serverdash-containers): persist container definitions, deploy them from images, and restart or roll them back (native installs only)
- Kubernetes: list pods, deployments, and services across contexts and namespaces; scale or restart deployments, delete pods, and stream logs
- Nicknames: give any container or pod a friendlier display name

**Automation**
- Built-in rules: auto-restart unhealthy containers, scheduled prune, and scheduled tar+gzip backups with retention
- Scripts: admin-written shell scripts that run on demand or on a cron schedule, with run history and captured output
- [Workflows](#workflows): scheduled, block-based deployment automation (git pull, compose up, restart, run a command, wait)

**Administration**
- Session-cookie login, forced first-run admin setup, and roles with permissions, including your own
- An admin area with an overview of what needs attention, and server-wide branding, default look and dashboard layout
- Per-user preferences: everyone picks their own theme (or makes one), accent color, font, spacing, corners, background, refresh speed and widget order, saved to their account
- [Profile pictures](#profile-pictures), taken from the single sign-on account or uploaded
- The ServerDash/Blacklink Enterprise footer is intentional and cannot be hidden or edited from settings
- [Self-update](#self-update): check for upstream changes and redeploy from the Admin panel

## Customization and preferences

Admins set what everyone gets, on three pages under **Admin**:

- **Branding**: app name and the text above it, logo (with another one for light themes if you like), browser tab icon, the sign-in page's message, background picture and help link, and an announcement for the top of every page
- **Default look**: theme, accent color, font, spacing, corners and background
- **Dashboard**: refresh interval, warning levels, and which widgets appear, in what order and width

The dashboard uses a sticky, grouped navigation bar that stays usable on narrow screens.

Every signed-in user can pick their own look and dashboard under **Preferences** (or by clicking their name). It's saved to their account, so it's the same on every device, and it changes nobody else's view. No special permission is needed. Whatever someone hasn't changed keeps following the server's defaults, and each setting has a **Use server default** button to go back.

There are 20 built-in themes, dark and light. Some come with an accent color, which is used until you pick your own. **Match device** switches between Dark and Light along with each person's phone or computer.

### Custom themes

**Make your own** (under **Preferences → Look**) starts a new theme from the one that's selected. Four colors are enough: page, cards, text and accent. ServerDash works out the rest, and **More colors** lets you set those too. It warns you when text would be hard to read.

Themes you make under Preferences are only for you. Themes an admin makes under **Admin → Default look** are offered to everyone, and one of them can be the default. Each place holds up to 30. If a shared theme is deleted, whoever used it goes back to the server's default.

To pass a theme on, open it and choose **Copy to share** or **Download**; the other person uses **Import**. A theme is a small JSON file with a name and hex colors, and nothing else in it is read.

Everything under **Branding** is visible before signing in, the announcement included, so keep it free of secrets. In a cluster, replicas copy the text but not the pictures.

The refresh interval accepts fractions as small as `0.1` seconds, but below 2 seconds every open dashboard keeps the server's CPU busy. Unknown plugin widget IDs left in an old layout are ignored instead of breaking the dashboard, so a removed or renamed plugin doesn't lock you out.

The footer is deliberately excluded from customization. It always shows ServerDash by Blacklink Enterprise, the Blacklink wordmark, the Enterprise badge, the default support links, and the current-year copyright line. Settings that try to change or hide it are ignored.

Each dashboard widget is full, half, or a third of the page wide. On screens 1600 pixels or wider, half-width widgets shrink to a third, so the dashboard gets a third column. Gauges and bars are green while healthy, amber past the warning threshold, and red past the critical one, whatever your accent color is.

When a container fails its health check, click it in the health banner to open its logs.

## ServerDash Containers

On native installs with Docker or Podman reachable locally, the **Containers** page adds a **Managed** tab. Managed containers are defined and stored in ServerDash's own SQLite database, so they survive ServerDash restarts and can be edited from the UI.

A managed container records the image, environment variables, ports, volumes, command, and restart policy. From the UI, people whose [role](#roles-and-first-run) allows it can deploy, start, stop, restart, edit, delete, and roll back to a previous definition. Each deploy is recorded in the container's history.

Existing Docker/Podman containers can be adopted from the **Containers** tab with **Manage**. ServerDash reads the live container config, keeps its current name, and records an "adopted" entry in the history; the next deploy recreates it from the saved definition instead of renaming it. Adopted containers are marked **Existing** in the Managed tab.

Managed containers are hidden on containerized ServerDash installs and when no Docker/Podman socket is available; ordinary Docker/Podman controls remain available.

## Roles and first run

On first start, with an empty database, every page redirects to a setup screen that requires you to create an administrator account. Until that account exists, nothing else works: the dashboard, the container and Kubernetes views, and every API route except health, setup, and login are blocked. After setup, everyone must sign in.

Everyone has a role, and a role is a set of permissions. Set them under **Admin → Users** and **Admin → Roles**.

| Role | Can do |
| --- | --- |
| Admin | Everything |
| Operator | Create and control containers and pods, run operator plugin actions, and see processes, services and system logs |
| Viewer | See the dashboard, containers, pods and their logs |
| Auditor | See what a viewer sees, plus processes, services, system logs and the audit log. Changes nothing |
| Deployer | Create, deploy, restart and read logs for containers. Can't delete them or open a terminal |
| Automation manager | See what a viewer sees, and edit and run scripts and workflows |

If none of these fit, make your own role under **Admin → Roles**: start a new one or copy one, then tick its permissions. For example, a role can see containers without their logs, which can contain secrets.

- Changes apply right away, also to people who are signed in: an open terminal closes when someone loses access to it. They're recorded in the audit log.
- Nobody can give out a permission they don't have, change their own role, or change the account of someone who has permissions they don't.
- The last admin can't be deleted or given another role.
- Some permissions can lead to control of the whole server, for example terminals, files, scripts, workflows, creating containers and managing plugins. The Roles page says which and why. Give those only to people you trust with the server.
- Permissions apply to every container, not to one at a time.

**Upgrading:** admins, operators and viewers keep exactly the access they had. If you go back to an older version, people with any other role become viewers there.

**Clusters:** what someone may do also applies to the other servers they open from this one. Update every server to use the newer roles everywhere: a replica on an older version treats people with one as viewers.

## Single sign-on

ServerDash can sign people in through an OpenID Connect provider (Authentik, Keycloak, Google, Entra ID and others), through Cloudflare Access, or both. Both are off by default. Set them up under **Admin → Single sign-on**; changes work right away, without a restart. Signing in with a local username and password always keeps working.

**Nobody new gets in automatically.** The first time someone signs in through SSO, they appear under **Admin → Single sign-on**. Meanwhile they see a page that says they're waiting, and it lets them in by itself once they're approved. An admin approves them with a role, or links them to an existing account. People are recognized by the provider's permanent ID for them (issuer and subject), never by email or username, so nobody can take over an account by having a matching email.

### OpenID Connect

1. Create a web application with your provider and give it this redirect URL: `https://<your ServerDash host>/api/auth/oidc/callback`
2. Under **Admin → Single sign-on → OpenID Connect**, enter the issuer URL, client ID and client secret, tick **Let people sign in this way** and save. ServerDash checks that the provider answers before it turns this on.

The client secret is stored encrypted and never shown again. If you change the issuer or client ID, you have to enter it again.

ServerDash uses the authorization code flow with PKCE (S256) and asks only for `openid profile email`.

### Cloudflare Access

If Access already protects your dashboard, ServerDash can use its sign-in instead of asking again:

1. Open the dashboard at its Cloudflare address and go to **Admin → Single sign-on**.
2. Press **Fill in from my connection**, or enter your team domain (`your-team.cloudflareaccess.com`) and the application's Audience (AUD) tag yourself, then save.
3. Press **Link to my account**, so Access signs you in as yourself.

ServerDash checks the signature, issuer, audience and expiry of the token Access adds to each request, so sending the header yourself from inside your network does nothing. Signing out also signs you out of Access.

### Profile pictures

If the provider has a picture of someone, ServerDash uses it for their account. With OpenID Connect that works by itself when the provider sends the standard `picture` claim, as Google does. Cloudflare Access leaves it out unless you ask for it: in the Zero Trust dashboard, edit your identity provider and add `picture` under **OIDC Claims**.

Anyone can upload a different picture or remove theirs under **Preferences → Profile**, and signing in never overrides that choice. Someone's picture is only visible to them and to people who can manage users.

ServerDash downloads the picture itself, so browsers never contact the provider for it. It accepts PNG, JPEG, GIF and WebP up to 1 MB, and it won't open addresses on your private network unless they belong to the provider. Pictures are stored in the database and aren't copied to replicas.

### Good to know

- Changing these settings needs the **Set up single sign-on** permission, which only admins have at first. Give it only to people you trust with the server: whoever chooses the provider can decide who gets in as whom.
- ServerDash refuses to turn off or replace a provider while no admin has a password, so you can't lock everyone out.
- You can set providers up in `.env` instead, with the `SERVERDASH_OIDC_*` and `SERVERDASH_ACCESS_*` settings in `.env.example`. Those always win, and the page shows them as read-only. To manage a provider in the app, remove its lines from `.env`, restart, and enter it there.
- In a cluster, each server has its own single sign-on settings.

## Configuration notes

`docker-compose.yml` is set up for the common case. Here is what it does and what you may need to change.

**Container runtime.** It mounts the Docker socket. To manage Podman instead, swap in Podman's socket and set `SERVERDASH_DOCKER_HOST`. It also works unmodified with `podman-compose` and Podman's rootless socket.

**Host metrics.** The host's `/proc`, `/sys`, and root filesystem are bind-mounted read-only so the numbers reflect the real machine, not the container's own view. `pid: host` and the `/rootfs` mount are both required. The comments in the file explain why.

**Kubernetes.** The kubeconfig mount is commented out. To enable the Kubernetes tab, uncomment it and set `SERVERDASH_KUBECONFIG=/kubeconfig` in `.env`.
- On SELinux-enforcing hosts (Fedora, RHEL, CentOS), add `:Z` to the mount, or the container can't read the file even as root.
- For a local minikube or kind cluster, also set `network_mode: host`, because their kubeconfigs point at the host's loopback address. A remote cluster with embedded certs and a real endpoint doesn't need this.

**Workflows and self-update.** These need extra filesystem access, covered in [Workflows](#workflows) and [Self-update](#self-update).

## Data persistence

Everything ServerDash stores (users, sessions, nicknames, settings and branding, user preferences, managed container definitions and deploy history, scripts, workflows, and metrics history, and alert settings) lives in one SQLite file at `SERVERDASH_DB_PATH`, which defaults to `/data/serverdash.db` inside the container. Uploaded logos, icons and backgrounds are stored next to it under `SERVERDASH_DATA_DIR`, which defaults to the same `/data`.

`docker-compose.yml` keeps `/data` in a named volume, `serverdash-data`. Like any Docker volume, it survives `docker compose up -d --build`, image rebuilds, and `docker compose down` (without `-v`). Your data is lost only if you delete the volume or run ServerDash another way, such as plain `docker run`, without mounting a persistent path at `/data`.

At startup, ServerDash logs exactly where it is storing data, with a loud warning if it is about to use the non-persistent default. If something seems to have reset, check `docker logs`.

### Metrics history

ServerDash saves CPU, memory, load, network, disk activity, and disk space every 30 seconds, so the dashboard's charts survive restarts. After each hour it also saves that hour's averages. Detailed samples are deleted after 7 days and hourly averages after 90. To change that, set these in `.env` and restart:

| Setting | Default | Allowed |
| --- | --- | --- |
| `SERVERDASH_HISTORY_DETAILED_DAYS` | `7` | 1 to 90 |
| `SERVERDASH_HISTORY_HOURLY_DAYS` | `90` | 1 to 3650 |

The switch on each chart covers 1 hour, 24 hours, or 7 days. Longer periods are available from the API: `GET /api/system/history?range=30d` or `range=90d`.

If you've customized your dashboard layout, the two disk charts start hidden. Turn them on under **Preferences**.

## Email alerts

ServerDash can email you when something goes wrong, and again when it's fixed. Alerts are off until an admin sets them up under **Admin → Alerts**.

**What it watches** (each can be turned off):

- Disks that are nearly full (90% by default).
- Containers that fail their health check, crash, run out of memory, or keep restarting. Stopping a container yourself doesn't count.
- CPU or memory that averages above a limit (90% over 10 minutes by default). Short spikes don't count.

Checks run every 30 seconds. A problem sends one email when it starts and one when it's resolved. If the same problem comes back within the cooldown (60 minutes by default), ServerDash stays quiet unless it's still there when the cooldown ends.

**Providers:**

- **Resend**: enter an API key and a from address on a domain you've verified with Resend.
- **SMTP**: any server, using STARTTLS (usually port 587) or TLS (usually port 465). Unencrypted connections are only for a trusted local relay, and ServerDash won't send a password over one.

**Send test email** uses the saved settings and shows the provider's own error if it fails. Alerts that can't be sent are kept and retried for up to 23 hours, including across restarts.

The API key and SMTP password are encrypted in the database and never shown again after you save them. The encryption key is a separate file, `secret.key`, in `SERVERDASH_DATA_DIR`. Back it up separately: if you restore the database without it, enter the key and password again.

A container that exits with an error while ServerDash itself is stopped isn't reported.

## Audit log

**Admin → Audit log** shows who did what, to what, when, from which address, and whether it worked. It covers sign-ins, container and image actions, shell and browser sessions (opened and closed), scripts, workflows and other automations (including ones that run by themselves), users, plugins, the cluster, and settings changes. You can filter it and export the result as CSV or JSON.

- **It can't be edited.** There's no way to change or delete entries in the dashboard, and the database refuses to change them or delete recent ones. Someone with root on the server can still alter the database file, so export or back it up elsewhere if you need proof against that.
- **It never holds secrets.** Passwords, keys, tokens, script contents and environment variables aren't recorded. Neither is what's typed in a shell. A failed sign-in only shows the username if that account exists, in case someone typed a password there.
- **Entries are kept for a year.** Change that with `SERVERDASH_AUDIT_DAYS` (at least 30).
- **Behind a reverse proxy or tunnel,** set `SERVERDASH_TRUSTED_PROXIES` to its address, or the log shows the proxy instead of the visitor. Only list proxies you control: anyone else could fake the address.

Actions on another server in a cluster are recorded on both: here with your name, and there as `primary/<your name>`.

## Workflows

Admins get an **Automations** tab with four sections: Workflows, Activity (a feed of recent runs across all workflows), Scripts, and Built-in rules.

A workflow is a trigger plus an ordered list of typed blocks. Start from scratch or from a template (nightly redeploy, disk-space alert, restart a crashed container, and others).

**Triggers:**
- Schedules: daily, weekly, every N minutes, or a cron expression.
- Server events: CPU, memory, or disk above a threshold for N minutes; a container stopping or starting; a systemd service changing state. Events are checked every 20 seconds, and each trigger has a cooldown (15 minutes by default).
- Webhook: `POST /api/hooks/<token>`. The token in the URL is the credential, and the request body is available as `{{payload}}`.
- Manual only.

**Blocks:** Git Pull, Rebuild & Run, start/stop/restart container, Run Command, Run Script, HTTP request, Notify (Discord, Slack, ntfy, or JSON webhook), systemd service action, Docker prune, Wait, and Check.

A **Check** block tests a condition, such as CPU or memory or disk above a value, a container running or stopped, a URL returning 2xx, a command succeeding, or the previous output containing some text. If the condition is false, the run either stops quietly or fails.

Blocks run top to bottom and stop at the first failure, unless the block has "continue on error" set. Text fields can use variables: `{{workflow}}`, `{{trigger}}`, `{{event}}`, `{{payload}}`, `{{output}}` (the previous block's output), `{{host}}`, `{{time}}`, `{{date}}`, `{{cpu}}`, `{{mem}}`, `{{disk}}`, and `{{load}}`. In shell commands the values are quoted safely, and they are also exported as `SERVERDASH_*` environment variables.

Each workflow can post an alert to a Discord, Slack, ntfy, or JSON webhook when a run fails. Every run is logged block by block in the workflow's history.

### Filesystem access

Because ServerDash itself runs in a container, the default `docker-compose.yml` can't reach your projects. A workflow's `dir` must exist inside ServerDash's container at the same path as on the host, so that the bundled `git` and `docker compose` can find it.

Uncomment the mount in `docker-compose.yml` and point it at the parent directory that holds your deployed projects (for example, `/opt:/opt`). Don't use `/tmp`. Under a systemd-managed Docker daemon with `PrivateTmp`, `/tmp` resolves to dockerd's own empty tmpfs rather than the host's, so the mount would silently bind the wrong directory.

### SELinux hosts

On SELinux-enforcing hosts (Fedora, RHEL, CentOS), two extra steps apply:

- Bind-mounted directories need `:Z` to be readable, the same as the kubeconfig mount.
- `:Z` is not enough for the `git_pull` and `compose_up` blocks. SELinux's container policy separately blocks a container's own nested `docker` and `git` CLI calls against the mounted socket. The dashboard's normal container controls (start, stop, restart) are unaffected because they call the Engine API directly instead of going through the CLI.

To use those two blocks, uncomment `security_opt: label=disable` in `docker-compose.yml`. This runs ServerDash unconfined, which is a real reduction in isolation, so only do it if you need them.

Git's "dubious ownership" check, which would otherwise trigger because the container runs as root over a host-user-owned directory, is handled for you. No `safe.directory` setup is needed.

## Plugins

The **Plugins** page adds widgets and tools to ServerDash. Each plugin is a folder with a `plugin.json` and a few shell scripts; 148 plugin folders ship with ServerDash.

All plugins start turned off. Under Plugins → Manage, an admin can turn one on, change its settings, and show its widgets on the dashboard. Plugin actions can also run from a workflow with the **Run plugin action** block. Plugin widgets use the same width system as built-in widgets, and stale widget IDs are ignored if a plugin is later removed.

**Permissions.** Each plugin lists what it needs, such as the network, Docker or this server's files. An admin sees that list and approves it before the plugin runs, and again if an update asks for more. ServerDash doesn't pass a plugin anything it wasn't approved for. Plugins that were already on when you updated keep running and are marked for review.

This isn't a sandbox. A plugin's scripts run as the same user as ServerDash, so only add plugins you trust.

**When a plugin breaks,** the problem stays in its own panel. Plugins run as separate processes with time and output limits, and anything they leave running is stopped when they time out.

To write your own, see [plugins/README.md](plugins/README.md) and the example in [examples/plugins/url-check](examples/plugins/url-check).

## Self-update

Admin → Updates compares ServerDash's own git checkout against its remote (`git fetch`, then `HEAD` against `origin/<branch>`). If something new is available, one click pulls and redeploys it.

**Native installs** need no setup: ServerDash finds its checkout by itself, and compares the version that's running, not just the files on disk.

**Containers** need the checkout mounted at the same path as on the host. Admin → Updates shows the exact line to add to `docker-compose.yml`. Set `SERVERDASH_INSTALL_DIR` only if ServerDash can't find the folder. This is the same requirement as the workflow git blocks, and the same `:Z` note applies on SELinux hosts.

Unlike those workflow blocks, self-update does not need `security_opt: label=disable`. The `git pull` runs directly in ServerDash's container, but the `docker compose up -d --build` runs in a separate, short-lived helper container. That helper is started with `docker run -d` from the image ServerDash is already running, so nothing extra needs pulling. It is unconfined on its own and exits once the rebuild has been handed off.

Your data is unaffected either way. See [Data persistence](#data-persistence).

## Web terminal

Admins see a **Terminal** button on every running container in the Containers page. It opens an interactive shell in the browser: xterm.js talking to the Engine API's exec/attach endpoints over WebSocket, with full PTY resize support. It tries `bash` first and falls back to `sh` for minimal images. It works with Podman containers unmodified, because it uses the same Engine API client as every other container control.

## Web browser

Tools → **Browser** is an admin-only remote browser. It launches a real headless Chromium session on the ServerDash host, streams JPEG screencast frames into the dashboard, and forwards clicks, scrolling, and keyboard input back to Chromium. Because it is Chromium, client-side routing, CORS, cookies, media, and complex pages such as YouTube behave like a normal browser instead of a rewritten proxy page. **Open tab** launches the live URL in your own browser, and **Fullscreen** expands the remote display.

The Chromium runtime is installed separately from the dashboard:

```sh
npm install --prefix ~/.local/lib/serverdash-chromium playwright
PLAYWRIGHT_BROWSERS_PATH=~/.local/lib/serverdash-chromium/browsers \
  ~/.local/lib/serverdash-chromium/node_modules/.bin/playwright install chromium
```

`SERVERDASH_CHROMIUM_RUNTIME` points ServerDash at that directory; `SERVERDASH_PLAYWRIGHT_MODULE` and `PLAYWRIGHT_BROWSERS_PATH` override the module and browser paths individually.

The lightweight proxy fallback is turned off. It would serve other sites' pages from ServerDash's own address, where their scripts could act with your admin session.

## Architecture

| Component | Stack | Role |
| --- | --- | --- |
| `server/` | Go | Backend and API |
| `web/` | Svelte + Vite, served by Express or the native Go binary | Dashboard UI; proxies `/api` (including WebSocket log and terminal streams) to the backend, so the browser talks to a single origin |
| `install.sh` | Shell | Installs the runtime if needed, fetches ServerDash, and runs it as a systemd service |

Both processes run in one container under `supervisord` (see `Dockerfile` and `docker/supervisord.conf`).

**What the backend does:**
- **Host metrics** (CPU, memory, load, disk) via gopsutil.
- **Container control** through the Docker Engine API. Podman's socket is API-compatible, so the same client handles both. This also powers container creation/removal, image management, and the web terminal.
- **ServerDash Containers** on native installs: managed definitions, deploy history, and rollback stored alongside the rest of ServerDash's data.
- **Kubernetes** pods, deployments, services, scaling, restarts, and logs by shelling out to `kubectl`. This reuses whatever kubeconfig, contexts, and auth plugins you already have instead of reimplementing cluster auth.
- **Storage** of auth (session cookies, bcrypt), users and roles, nicknames, automation rules, scripts, workflows, settings, user preferences, and managed container definitions in an embedded SQLite database (`internal/store`).
- **Scheduling** of automation rules, scripts, and workflows through a cron runner (`internal/automation`), including per-workflow time zones.
- **Workflows** via `internal/workflow`, the block-based deployment language described [above](#workflows).
- **Self-update** via `internal/selfupdate`, described [above](#self-update).
- An authenticated HTTP and WebSocket API that exposes all of it.

## Local development

```sh
# Terminal 1: Go API on :8080
cd server && go run ./cmd/serverdash

# Terminal 2: Svelte dev server on :5173, proxying /api to :8080
cd web && npm install && npm run dev
```

## Roadmap

Everything above is implemented. What follows is planned and **not built yet**.

### Core dashboard
- Network usage, temperature monitoring (where available), and storage health
- Online/offline status, last heartbeat, and a quick health indicator for every server
- Server groups and tags, and a multi-server overview

### Service management
- Container resource usage, uptime, exposed ports, mounted volumes, and image/version
- Environment variables with secrets hidden
- Toggle automatic restart and recreate containers from saved definitions
- Service dependencies and health checks

### Logs
- Search, plus filtering by severity and time
- Download, clear, and rotate logs
- Automatic detection of common errors

### Deployments
- Deploy new services and update existing ones from git repositories
- Deployment status and logs, plus scheduled deployments
- Health verification after each deploy and automatic rollback on failure (manual rollback is already supported)

### Server administration
- SSH terminal and file upload/download (local file browsing and host terminal are already supported)
- Service configuration editor and environment variable management
- Firewall status and DNS configuration (systemd service management and network interfaces are already supported)
- Reboot/shutdown controls and package update status

### Networking
- Port and service map, open ports, listening processes, and internal service addresses
- Reverse proxy, Cloudflare Tunnel, and DNS status
- Network traffic graphs and connection monitoring

### Storage and backups
- Volume management, storage cleanup, large-file detection, disk health, and snapshot status
- Create, restore, and verify backups, with history and retention policies
- Remote backup destinations and backup encryption

### Security
- Blacklink Auth integration and 2FA
- API keys, session management, automatic session expiration, and login history
- IP allow/deny lists and secrets management
- Confirmation prompts for destructive actions

### Monitoring and alerts
- Alerts for service down, high temperature, SSL certificate expiry, and failed deployments
- Custom alerts, webhook notifications, and alert history
- Maintenance mode

### Blacklink-specific
- A Blacklink service registry with product logos and service ownership
- Production, staging, and development environments, with version tracking and deployment channels
- Internal domains
- Status for Blacklink Auth, Cloudflare, R2, and databases, plus API health checks
- Dependency visualization

### Planned: Service Details page

A single page per service that pulls it all together. A rough sketch:

```
BellRinger
Production • Online

Version:    2.4.1
Server:     BL-SRV-01
Container:  blacklink-bellringer
Uptime:     14d 6h
CPU:        4.2%
Memory:     312 MB

[Restart]  [Update]  [Terminal]  [Logs]

Health
  ✓ Application
  ✓ Database
  ✓ API
  ✓ Cloudflare Tunnel

Recent deployments
  2.4.1 — Aug 26 — Successful
  2.4.0 — Aug 20 — Successful
  2.3.9 — Aug 12 — Successful
```
