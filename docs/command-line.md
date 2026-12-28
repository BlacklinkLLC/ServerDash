# The `serverdash` command

The installer adds a `serverdash` command to the server. Most of it needs `sudo`.

## Day to day

| Command | What it does |
| --- | --- |
| `serverdash status` | Is it running, at which address, and which version |
| `sudo serverdash start` | Start it |
| `sudo serverdash stop` | Stop it |
| `sudo serverdash restart` | Restart it, which also applies changes to `.env` |
| `sudo serverdash logs` | Follow the log. Press <kbd>Ctrl</kbd>+<kbd>C</kbd> to stop |
| `sudo serverdash update` | Get the latest version, rebuild and restart |
| `serverdash version` | The installed version |
| `serverdash help` | This list, in the terminal |

What you add after `logs` goes to `journalctl` on a native install, and to `docker compose logs` on a container install:

```sh
sudo serverdash logs --since "1 hour ago"    # native
sudo serverdash logs --since 1h              # container
```

## Settings

| Command | What it does |
| --- | --- |
| `sudo serverdash config` | Change settings from a list |
| `serverdash config list` | Show every setting |
| `serverdash config get KEY` | Show one |
| `sudo serverdash config set KEY VALUE` | Change one and restart. Add `--no-restart` to wait |
| `sudo serverdash config edit` | Open `.env` in your editor |
| `sudo serverdash port 8080` | Change the port |

`KEY` can be short: `public-host` means `SERVERDASH_PUBLIC_HOST`. The [settings reference](configuration.md) lists them all.

## Setup and removal

| Command | What it does |
| --- | --- |
| `sudo serverdash setup-code` | Show the code for the [browser setup](install.md#setting-up-in-the-browser) |
| `sudo serverdash uninstall` | [Remove ServerDash](maintenance.md#uninstall) and its data. `--keep-data` keeps the data, `--yes` skips the question |

## ServerDash Doctor

If ServerDash won't start, the install folder has a repair tool:

```sh
cd /opt/serverdash
sudo ./fix.sh
```

It looks for missing build files, wrong permissions or SELinux labels, a service that keeps restarting, and settings that weren't picked up. It shows what it found, and asks before it changes anything. Without a terminal, it applies every fix without asking.

## Without the installer

If you started ServerDash with Docker Compose yourself, there's no `serverdash` command. In the folder with `docker-compose.yml`:

| Instead of | Run |
| --- | --- |
| `serverdash status` | `docker compose ps` |
| `serverdash restart` | `docker compose up -d` |
| `serverdash logs` | `docker compose logs -f --tail 100` |
| `serverdash update` | `git pull && docker compose up -d --build` |


---

[← All guides](README.md)
