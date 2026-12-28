# Scripts and built-in rules

Two simpler ways to automate, next to [workflows](workflows.md). Both are under **Automations**.

| Use | For |
| --- | --- |
| [Built-in rules](#built-in-rules) | Restarting unhealthy containers, cleaning up Docker and backing up folders. Switch them on and you're done |
| [Scripts](#scripts) | Your own shell script, by hand or on a schedule |
| [Workflows](workflows.md) | Several steps, events, webhooks, checks and messages |

## Built-in rules

All are off until you turn them on.

### Auto-restart unhealthy containers

Looks every 30 seconds and restarts containers that fail their health check. A container without a health check is never unhealthy, so this does nothing for it.

If a container never gets healthy, it's restarted again and again. To be told instead, use [email alerts](alerts.md).

### Prune unused resources

Deletes what Docker or Podman no longer uses, on a cron schedule or with **Run now**.

> [!WARNING]
> This deletes:
> - **every stopped container,** also ones you stopped on purpose
> - images without a tag
> - **unused volumes.** Docker 23 and newer only deletes ones without a name. Older versions, and Podman, delete every volume that no container uses, with the data in it
>
> If you keep stopped containers, or volumes for later, leave this off.

### Scheduled backups

Packs folders into `.tar.gz` files on a cron schedule, and keeps the newest ones (7 unless you change it).

- **Source paths:** one folder per line. Give them different last names. `/srv/a/data` and `/srv/b/data` would both be saved as `data-….tar.gz` and get in each other's way.
- **Destination:** where the files go. Don't put it inside a source folder.
- **Container installs:** both have to be [mounted](install.md#folders-for-workflows) in ServerDash's container.
- **Databases:** don't copy the files of a running database, because the copy can be broken. [Export it](workflows.md#back-up-a-database-every-night) instead.
- **ServerDash itself** has [its own backup](maintenance.md#back-up-automatically).

The audit log shows whether each backup worked. Restore one with `tar -xzf <file> -C <folder>`, and try that once before you need it.

## Scripts

Write a shell script, and run it with a button or on a cron schedule. Leave the schedule empty to only run it by hand.

- It runs with `sh`, not `bash`, whatever the first line says. For `bash`, call it: `bash -c '…'`, or run a file.
- It has 10 minutes.
- It runs as ServerDash does: as root on the server for a native install, or inside the container otherwise.
- Its output and exit code are saved, and shown under the script. Don't print secrets. Exit code 0 means it worked.
- Put `set -e` at the top to stop at the first error.

A workflow can run a script with **Run saved script**, for example to get a message when it fails.

### Cron in one minute

Five fields: minute, hour, day of the month, month, day of the week.

| Expression | Runs |
| --- | --- |
| `0 3 * * *` | Every day at 03:00 |
| `*/15 * * * *` | Every 15 minutes |
| `0 */6 * * *` | Every 6 hours |
| `30 8 * * 1-5` | Monday to Friday at 08:30 |
| `0 0 1 * *` | On the first of each month, at midnight |

Times use the server's time zone, or the container's, which is normally UTC. Put `CRON_TZ=Europe/Paris` in front to choose one.


---

[← All guides](README.md)
