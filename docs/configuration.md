# Settings reference

Most things are set in the dashboard. This page is about the few that live in a file.

## Changing a setting

Settings are in `.env` in the install folder, normally `/opt/serverdash/.env`. The easiest way to change one:

```sh
sudo serverdash config                          # pick from a list
sudo serverdash config set public-host dash.example.com
sudo serverdash port 8080
```

This restarts ServerDash for you. If you edit the file by hand, run `sudo serverdash restart` afterwards. An empty value counts as not set.

**Container installs** only pass on the settings marked 📦 below. To use another one, add it under `environment:` in [`docker-compose.override.yml`](install.md#change-the-compose-file-safely).

## Basics

| Setting | Default | What it does |
| --- | --- | --- |
| `SERVERDASH_PORT` 📦 | `9900` | The dashboard's port |
| `SERVERDASH_PUBLIC_HOST` 📦 | `localhost` | The name you open the dashboard at, without `https://` or a port. ServerDash blocks changes that come from pages on other sites, and uses this to recognize its own |
| `SERVERDASH_SETUP_CODE` 📦 | | If set, the first-run page asks for it before it creates the admin account. It does nothing after that |

## Containers and Kubernetes

| Setting | Default | What it does |
| --- | --- | --- |
| `SERVERDASH_DOCKER_SOCKET` 📦 | `/var/run/docker.sock` | Container installs: where the Docker or Podman socket is on the server. The installer sets it for Podman |
| `SERVERDASH_DOCKER_HOST` 📦 | Found by itself | Native installs: the socket to use, such as `unix:///run/podman/podman.sock`. Without a value, ServerDash looks for Docker first and then Podman |
| `SERVERDASH_COMPOSE_CMD` 📦 | `docker compose` | What **Rebuild & run** and self-update run. Use `podman-compose` if that's what you have |
| `SERVERDASH_KUBECONFIG` 📦 | `kubectl`'s own | Path to a kubeconfig file |

## History and audit log

| Setting | Default | Allowed | What it does |
| --- | --- | --- | --- |
| `SERVERDASH_HISTORY_DETAILED_DAYS` 📦 | `7` | 1 to 90 | How long the 30-second samples are kept |
| `SERVERDASH_HISTORY_HOURLY_DAYS` 📦 | `90` | 1 to 3650 | How long hourly averages are kept |
| `SERVERDASH_AUDIT_DAYS` 📦 | `365` | 30 to 3650 | How long audit log entries are kept |

A value outside the range is ignored, and the log says so.

## Behind a proxy

| Setting | Default | What it does |
| --- | --- | --- |
| `SERVERDASH_TRUSTED_PROXIES` 📦 | | Addresses or ranges of your own proxies, separated by commas. The audit log then shows visitors instead of the proxy, and the limit on wrong passwords counts them apart. See [HTTPS and remote access](https.md#show-the-right-address-in-the-audit-log) |

## Single sign-on

It's easier to set this up under **Admin → Single sign-on**. Anything set here wins, and is read-only there. See [Single sign-on](access.md#single-sign-on).

| Setting | What it does |
| --- | --- |
| `SERVERDASH_OIDC_ISSUER` 📦 | The provider's issuer URL |
| `SERVERDASH_OIDC_CLIENT_ID` 📦 | Client ID |
| `SERVERDASH_OIDC_CLIENT_SECRET` 📦 | Client secret |
| `SERVERDASH_OIDC_REDIRECT_URL` 📦 | Only if yours isn't `https://<public host>/api/auth/oidc/callback` |
| `SERVERDASH_OIDC_NAME` 📦 | What the sign-in button says |
| `SERVERDASH_ACCESS_TEAM_DOMAIN` 📦 | Cloudflare Access team domain, such as `your-team.cloudflareaccess.com` |
| `SERVERDASH_ACCESS_AUD` 📦 | The Access application's Audience (AUD) tag |

## Rarely needed

ServerDash or the installer works these out.

| Setting | Default | What it does |
| --- | --- | --- |
| `SERVERDASH_INSTALL_DIR` 📦 | Found by itself | ServerDash's own git checkout, for **Admin → Updates** |
| `SERVERDASH_LISTEN_ADDR` | All addresses, on the port above | Address and port to listen on. On a native install, `127.0.0.1:9900` allows only a proxy on the same server. In the container, leave it alone |
| `SERVERDASH_DB_PATH` | Set by the installer or image | The database file |
| `SERVERDASH_DATA_DIR` | The database's folder | Uploaded logos, your own plugins and the encryption key |
| `SERVERDASH_WEB_DIR` | Set by the installer | The built dashboard, on native installs |
| `SERVERDASH_PLUGINS_DIR` | Found by itself | The plugins that come with ServerDash |
| `SERVERDASH_UPDATE_CMD` | Set by the installer | What **Update now** runs on native installs |
| `SERVERDASH_HOST_ROOT` | `/rootfs` in the container | Where the server's own files are mounted |
| `SERVERDASH_API_URL` | Set by the image | Where the container's web server, or the development server, finds the API |

The [remote browser](browser.md) has three of its own: `SERVERDASH_CHROMIUM_RUNTIME`, `SERVERDASH_PLAYWRIGHT_MODULE` and `PLAYWRIGHT_BROWSERS_PATH`.

## What's stored where

| | Container install | Native install |
| --- | --- | --- |
| Settings on this page | `.env` in the install folder | The same |
| Everything else: users, roles, workflows, scripts, history, look | `/data/serverdash.db` in the `serverdash-data` volume | `/var/lib/serverdash/serverdash.db` |
| Logos and other pictures you upload | `/data` | `/var/lib/serverdash` |
| Your own plugins, and files plugins save | `/data/plugins`, `/data/plugin-data` | The same, under `/var/lib/serverdash` |
| The key for saved passwords and API keys | `/data/secret.key` | `/var/lib/serverdash/secret.key` |

Updating, rebuilding or restarting doesn't touch any of it. `docker compose down -v` does: `-v` deletes the volume. See [Updates and backups](maintenance.md).

### Metrics history

ServerDash saves CPU, memory, load, network, disk activity and disk space every 30 seconds, plus an average for each hour. The dashboard shows the last hour, 24 hours or 7 days. For 30 or 90 days, use the [API](api.md#examples).


---

[← All guides](README.md)
