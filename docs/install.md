# Install

Every way to install ServerDash. For the short version, see [Getting started](getting-started.md).

**On this page:** [Which one to pick](#which-one-to-pick) · [Docker](#docker) · [Podman](#podman) · [Native](#native) · [Setting up in the browser](#setting-up-in-the-browser) · [Installer options](#installer-options) · [Docker Compose by hand](#docker-compose-by-hand) · [Extra access for containers](#extra-access-for-containers) · [SELinux](#selinux)

## Which one to pick

| | Docker or Podman | Native |
| --- | --- | --- |
| Runs as | A container | One program, as a systemd service |
| Dashboard, containers, workflows, alerts | ✅ | ✅ |
| systemd services and system logs | ❌ | ✅ |
| [ServerDash Containers](containers.md#serverdash-containers) | ❌ | ✅ with Docker or Podman |
| [Remote browser](browser.md) | ❌ | ✅ |
| Scripts and workflow commands run | Inside the container | On the server itself |
| Host shell | Can look, but not change files | Full control |
| Projects for workflows | Have to be [mounted](#folders-for-workflows) | Just work |
| Update button | Needs [one mount](#update-from-the-dashboard) | Just works |
| Data is in | The `serverdash-data` volume | `/var/lib/serverdash` |

If you want ServerDash to manage the server itself, pick **native**. If you mostly want to watch it and control containers, either works.

Whichever you pick, ServerDash has full control of the server. See [Security](security.md).

## Docker

```sh
curl -fsSL https://raw.githubusercontent.com/BlacklinkLLC/ServerDash/main/install.sh | sudo bash
```

The installer:

1. installs Docker if it's missing
2. downloads ServerDash to `/opt/serverdash` and writes its settings to `.env` there
3. builds the image, which takes a few minutes the first time
4. runs it as the `serverdash` systemd service, so it starts with the server
5. creates the first admin account and prints its password once
6. adds the [`serverdash` command](command-line.md)

It's safe to run again. That updates an existing install and keeps its settings and data.

Without a terminal, for example in cron or CI, it doesn't ask anything. Add `--yes` to skip the questions in a terminal too.

## Podman

```sh
curl -fsSL https://raw.githubusercontent.com/BlacklinkLLC/ServerDash/main/install.sh | sudo bash -s -- --runtime podman
```

ServerDash talks to Podman the same way as to Docker, but the container expects Docker's socket. If your system has no `/var/run/docker.sock`, open `docker-compose.yml` in the install folder and change this line:

```yaml
# from
- /var/run/docker.sock:/var/run/docker.sock
# to
- /run/podman/podman.sock:/var/run/docker.sock
```

Then run `sudo serverdash restart`. On many systems, installing the `podman-docker` package creates that path for you instead.

`/run/podman/podman.sock` shows the containers of root. For the containers of one user, use `/run/user/<their user ID>/podman/podman.sock`.

## Native

```sh
curl -fsSL https://raw.githubusercontent.com/BlacklinkLLC/ServerDash/main/install.sh | sudo bash -s -- --runtime native
```

No container runtime is needed. The installer builds ServerDash from source and runs it as one systemd service.

- **Building** uses your Go (1.21 or newer) and Node (20.19, 22.12 or newer). If they're missing or too old, it downloads its own copies to `/usr/local/lib/serverdash-toolchain`. Only the build uses those.
- **Running** needs neither, except that the [remote browser](browser.md) uses Node.
- **Docker and Podman** still work if one is installed. For Podman, run `sudo serverdash config set DOCKER_HOST unix:///run/podman/podman.sock`.

**Switching from a container install to native:** run the command above. It stops the old container first. Your data stays in the old volume and isn't moved, so [copy it over](maintenance.md#move-from-a-container-to-a-native-install) if you want to keep it.

## Setting up in the browser

To choose your account, name and theme on a web page instead of in the terminal, add `--web-setup`:

```sh
curl -fsSL https://raw.githubusercontent.com/BlacklinkLLC/ServerDash/main/install.sh | sudo bash -s -- --web-setup
```

The installer prints the address and a one-time **setup code**. The page asks for that code before it creates the admin account, so nobody who finds the page first can take over the server. Lost it? Run `sudo serverdash setup-code`.

## Installer options

Put options after `bash -s --`, or after `sudo ./install.sh` in a checkout.

| Option | What it does | Default |
| --- | --- | --- |
| `--runtime docker\|podman\|native` | How ServerDash runs | What's already installed, else `docker` |
| `--dir PATH` | Where to install | `/opt/serverdash` |
| `--public-host HOST` | The name you open the dashboard at | `localhost` |
| `--port PORT` | The dashboard's port | `9900` |
| `--branch NAME` | Git branch or tag to install | `main` |
| `--admin-user NAME` | First admin's username | `admin` |
| `--admin-password PASS` | First admin's password. Other users on the server can see it while the installer runs, so set `SERVERDASH_ADMIN_PASSWORD` instead | A random one, shown once |
| `--no-admin` | Don't create an account. The first person to open the page does | |
| `--web-setup` | Finish [in the browser](#setting-up-in-the-browser) | |
| `--no-start` | Install without starting | |
| `--uninstall` | [Remove ServerDash](maintenance.md#uninstall). Add `--keep-data` to keep the data | |
| `-y`, `--yes` | Don't ask anything | |

> [!WARNING]
> With `--no-admin`, whoever opens the page first becomes the admin. Use `--web-setup` if others can reach the server.

## Docker Compose by hand

Without the installer:

```sh
git clone https://github.com/BlacklinkLLC/ServerDash.git
cd ServerDash
cp .env.example .env
echo "SERVERDASH_SETUP_CODE=$(openssl rand -hex 8)" >> .env
docker compose up -d --build
```

Open `http://<your server>:9900`. The page asks for the setup code, which is on the last line of `.env`.

### Change the Compose file safely

Put your changes in a file called `docker-compose.override.yml`, next to `docker-compose.yml`. Docker Compose reads both. If you edit `docker-compose.yml` itself, an update that changes the same file stops with an error.

Apply changes with `docker compose up -d`, or `sudo serverdash restart` if you used the installer.

## Extra access for containers

A container only sees what it's given. The examples below go in `docker-compose.override.yml`. If you use more than one, merge them under the same `serverdash:` and `volumes:`.

### Kubernetes

```yaml
services:
  serverdash:
    volumes:
      - /root/.kube/config:/kubeconfig:ro
```

Then set `SERVERDASH_KUBECONFIG=/kubeconfig` in `.env`. For a local minikube or kind cluster, also add `network_mode: host`, because their addresses only work on the host itself.

Native installs use root's own `~/.kube/config`, or the file in `SERVERDASH_KUBECONFIG`. They need `kubectl` installed.

### Folders for workflows

A workflow can only use a project folder the container can open, at the **same path** as on the server:

```yaml
services:
  serverdash:
    volumes:
      - /opt:/opt
```

Don't mount `/tmp`: Docker may see a different `/tmp` than you do.

### Update from the dashboard

**Admin → Updates** needs ServerDash's own folder, also at the same path:

```yaml
services:
  serverdash:
    volumes:
      - /opt/serverdash:/opt/serverdash
```

If that page can't open the folder, it shows the exact line for your server. `sudo serverdash update` works without this.

## SELinux

This applies to Fedora, RHEL, CentOS and similar systems, when SELinux is on. Native installs need nothing extra: the installer sets the labels.

For container installs:

- **Extra folders you mount** need `:Z` at the end, such as `/root/.kube/config:/kubeconfig:ro,Z`. Without it, the container can't read them, not even as root. Never put `:Z` on a system folder such as `/`, `/etc` or `/home`: it changes the labels of everything inside.
- **Git pull and Rebuild & run blocks** need more. SELinux also stops the `git` and `docker` programs inside a container from using Docker's socket. To allow it, add this to the override file:

  ```yaml
  services:
    serverdash:
      security_opt:
        - label=disable
  ```

  This removes the protection SELinux gives this container, so only add it if you use those blocks.

The dashboard's own container buttons and self-update work without that second step.


---

[← All guides](README.md)
