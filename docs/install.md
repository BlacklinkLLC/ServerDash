# Installing ServerDash

Every way to install, configure and update ServerDash.

## One command

On a bare server, one command does everything:

```sh
curl -fsSL https://raw.githubusercontent.com/BlacklinkLLC/ServerDash/main/install.sh | sudo bash
```

The script installs Docker if it's missing (or Podman, with `--runtime podman`), clones ServerDash to `/opt/serverdash`, builds the image, and runs it as a systemd service. Check on it with `systemctl status serverdash`.

It's safe to re-run, which also upgrades an existing install. Run `install.sh --help` for the full list of options: `--dir`, `--public-host`, `--port`, `--branch`, and `--no-start`.

## Setting up in the browser

Add `--web-setup` (or choose **In your browser** in the interactive installer) to install with defaults and finish on a web page instead of the terminal:

```sh
curl -fsSL https://raw.githubusercontent.com/BlacklinkLLC/ServerDash/main/install.sh | sudo bash -s -- --web-setup
```

The installer prints the dashboard address and a one-time **setup code**. The setup screen asks for that code before it creates the admin account, so nobody who reaches the page first can take over the server. It then walks through branding (name, accent color, theme) and the server's [cluster](clusters.md) role. Lost the code? Run `sudo serverdash setup-code`. Without the installer, set `SERVERDASH_SETUP_CODE` yourself to get the same protection.

## Without Docker (native install)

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

## Configuration

`docker-compose.yml` is set up for the common case. Here is what it does and what you may need to change.

**Container runtime.** It mounts the Docker socket. To manage Podman instead, swap in Podman's socket and set `SERVERDASH_DOCKER_HOST`. It also works unmodified with `podman-compose` and Podman's rootless socket.

**Host metrics.** The host's `/proc`, `/sys`, and root filesystem are bind-mounted read-only so the numbers reflect the real machine, not the container's own view. `pid: host` and the `/rootfs` mount are both required. The comments in the file explain why.

**Kubernetes.** The kubeconfig mount is commented out. To enable the Kubernetes tab, uncomment it and set `SERVERDASH_KUBECONFIG=/kubeconfig` in `.env`.
- On SELinux-enforcing hosts (Fedora, RHEL, CentOS), add `:Z` to the mount, or the container can't read the file even as root.
- For a local minikube or kind cluster, also set `network_mode: host`, because their kubeconfigs point at the host's loopback address. A remote cluster with embedded certs and a real endpoint doesn't need this.

**Workflows and self-update.** These need extra filesystem access, covered in [Workflows](workflows.md) and [Self-update](#self-update).

## Data persistence

Everything ServerDash stores (users, sessions, nicknames, settings and branding, user preferences, managed container definitions and deploy history, scripts, workflows, and metrics history, and alert settings) lives in one SQLite file at `SERVERDASH_DB_PATH`, which defaults to `/data/serverdash.db` inside the container. Uploaded logos, icons and backgrounds are stored next to it under `SERVERDASH_DATA_DIR`, which defaults to the same `/data`.

`docker-compose.yml` keeps `/data` in a named volume, `serverdash-data`. Like any Docker volume, it survives `docker compose up -d --build`, image rebuilds, and `docker compose down` (without `-v`). Your data is lost only if you delete the volume or run ServerDash another way, such as plain `docker run`, without mounting a persistent path at `/data`.

At startup, ServerDash logs exactly where it is storing data, with a loud warning if it is about to use the non-persistent default. If something seems to have reset, check `docker logs`.

## Metrics history

ServerDash saves CPU, memory, load, network, disk activity, and disk space every 30 seconds, so the dashboard's charts survive restarts. After each hour it also saves that hour's averages. Detailed samples are deleted after 7 days and hourly averages after 90. To change that, set these in `.env` and restart:

| Setting | Default | Allowed |
| --- | --- | --- |
| `SERVERDASH_HISTORY_DETAILED_DAYS` | `7` | 1 to 90 |
| `SERVERDASH_HISTORY_HOURLY_DAYS` | `90` | 1 to 3650 |

The switch on each chart covers 1 hour, 24 hours, or 7 days. Longer periods are available from the API: `GET /api/system/history?range=30d` or `range=90d`.

If you've customized your dashboard layout, the two disk charts start hidden. Turn them on under **Preferences**.

## Self-update

Admin → Updates compares the version that's running with the latest one in its git remote. If something new is available, one click pulls and redeploys it.

**Native installs** need no setup: ServerDash finds its git checkout by itself.

**Containers** need the checkout mounted at the same path as on the host. Admin → Updates shows the exact line to add to `docker-compose.yml`. Set `SERVERDASH_INSTALL_DIR` only if ServerDash can't find the folder. This is the same requirement as the workflow git blocks, and the same `:Z` note applies on SELinux hosts.

Unlike those workflow blocks, self-update does not need `security_opt: label=disable`. The `git pull` runs directly in ServerDash's container, but the `docker compose up -d --build` runs in a separate, short-lived helper container. That helper is started with `docker run -d` from the image ServerDash is already running, so nothing extra needs pulling. It is unconfined on its own and exits once the rebuild has been handed off.

Your data is unaffected either way. See [Data persistence](#data-persistence).

---

[← Back to the README](../README.md)
