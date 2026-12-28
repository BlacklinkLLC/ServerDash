# Workflows

A workflow does a list of steps by itself: on a schedule, when something breaks, or when another program asks.

**On this page:** [Your first workflow](#your-first-workflow) · [Triggers](#triggers) · [Blocks](#blocks) · [Variables](#variables) · [Webhooks](#webhooks) · [Examples](#examples) · [Good to know](#good-to-know)

## Your first workflow

This one tells you when a website is down.

1. Open **Automations → Workflows** and pick the template **Uptime check**.
2. Change `https://example.com` to your site.
3. Under the failure alert, choose Discord, Slack, ntfy or JSON, and paste your webhook address.
4. Save, then press **Run now** to try it.

**Automations → Activity** shows every run, step by step.

### Templates

| Template | What it does |
| --- | --- |
| **Alert when CPU stays high** | Sends a message after 5 minutes above 90% |
| **Auto-heal crashed containers** | Sends a message, waits, and restarts the container |
| **Deploy on push (webhook)** | Pulls and rebuilds a project when GitHub or CI calls |
| **Uptime check** | Tries a website every 5 minutes |
| **Disk space janitor** | Cleans up Docker at night, if a disk is getting full |
| **Restart failed services** | Restarts nginx when it fails, and says so |
| **Weekly server report** | Sends uptime and disk use on Monday morning |

They're starting points: fill in your own names, folders and addresses.

## Triggers

| Trigger | Starts when | You choose |
| --- | --- | --- |
| **Every day** | At a set time | Time and time zone |
| **Weekly** | At a set time on some days | Days, time and time zone |
| **Every N minutes** | Again and again | 1 minute to 7 days |
| **Cron** | A [cron expression](https://crontab.guru) matches | Five fields, such as `*/30 * * * *`. Put `CRON_TZ=Europe/Paris` in front to set a time zone |
| **Resource alert** | CPU, memory, any disk or load stays above a limit | The limit, and for how many minutes |
| **Container event** | A container stops or turns unhealthy | A name, or a pattern such as `web-*` |
| **Service failure** | A systemd service fails. Native installs only | A name or pattern |
| **Webhook** | [Something calls its address](#webhooks) | |
| **Manual only** | You press **Run now** | |

**About the three event triggers:**

- ServerDash looks every 20 seconds.
- Only a change counts. A container that was already stopped when ServerDash started doesn't start the workflow, and a resource alert goes off once each time the limit is passed.
- After starting a workflow, an event trigger rests for its **cooldown**, 15 minutes unless you change it.
- **Container event** also goes off when *you* stop a container.

## Blocks

Blocks run from top to bottom. A workflow can have up to 50.

| Block | What it does |
| --- | --- |
| **Only continue if…** | [Checks something](#checks), and stops if it isn't so |
| **Wait** | Pauses for up to an hour |
| **Send notification** | Posts a message to Discord, Slack, ntfy, or any address that takes JSON |
| **HTTP request** | Calls an address. It fails unless the answer is 2xx, or the status you expect |
| **Restart container**, **Start container**, **Stop container** | Does that to one container |
| **Rebuild & run (compose up)** | Runs `docker compose up -d` in a folder, with `--build` if you like |
| **Prune unused Docker data** | Deletes stopped containers, untagged images and unused volumes. [Read this first](scripts-and-rules.md#prune-unused-resources) |
| **Git pull** | Gets the latest code in a folder |
| **Run command** | Runs a shell command, in a folder of your choice |
| **Run saved script** | Runs one of your [scripts](scripts-and-rules.md#scripts) |
| **Run plugin action** | Presses a [plugin's](plugins.md) button |
| **Control a service** | Starts, stops, restarts or reloads a systemd service. Native installs only |

**When a block fails,** the workflow stops there and counts as failed. Turn on **Keep going if this step fails** for a block whose failure shouldn't stop the rest. The run still shows as failed at the end.

**When a workflow fails,** it can send a message with the end of its log. Set that up under the failure alert, so you don't need a block for it.

### Checks

| Check | True when |
| --- | --- |
| **CPU is above**, **CPU is below** | CPU use is over or under the limit right now |
| **Memory is above**, **Any disk is above** | The same for memory, and for the fullest disk |
| **Container is running**, **Container is stopped** | One that doesn't exist counts as stopped |
| **URL responds OK** | The address answers with a 2xx or 3xx status |
| **Command succeeds** | It ends with exit code 0 |
| **Previous output contains** | The last block printed this text |

If it isn't true, the run either stops quietly, which counts as a success, or fails. You choose.

## Variables

Text fields can use these:

| Variable | Becomes |
| --- | --- |
| `{{workflow}}` | The workflow's name |
| `{{trigger}}` | `schedule`, `event`, `webhook` or `manual` |
| `{{event}}` | What happened, such as `CPU at 93.0% (threshold 90%) for 5m` |
| `{{payload}}` | What the webhook sent |
| `{{output}}` | What the previous block printed |
| `{{host}}` | The server's name |
| `{{cpu}}`, `{{mem}}`, `{{disk}}`, `{{load}}` | Current readings |
| `{{date}}`, `{{time}}` | Today's date, and the date and time |

In **Run command**, values are quoted for you, so text from outside can't turn into a command. Don't put your own quotes around a variable. The same values are also in `$SERVERDASH_WORKFLOW`, `$SERVERDASH_TRIGGER`, `$SERVERDASH_EVENT`, `$SERVERDASH_PAYLOAD` and `$SERVERDASH_OUTPUT`, which suits scripts and longer commands. Those you do quote: `"$SERVERDASH_PAYLOAD"`.

## Webhooks

Choose the **Webhook** trigger and save. The workflow then shows its own address:

```
https://dash.example.com/api/hooks/<token>
```

Anything that sends a `POST` there starts it:

```sh
curl -X POST https://dash.example.com/api/hooks/<token> -d '{"version":"1.4.2"}'
```

- It answers `202` right away and runs in the background.
- What you send, up to 64 KB, is in `{{payload}}`.
- **The address is a password.** Whoever has it can start the workflow. If it leaks, make a new workflow with **Duplicate**, which gets its own address, and delete the old one.
- ServerDash doesn't check GitHub's signature. Don't trust what's in `{{payload}}`: anyone with the address could have written it.
- Behind Cloudflare Access, [let `/api/hooks/*` through](https.md#add-cloudflare-access).

## Examples

### Deploy when you push to GitHub

**Trigger:** Webhook

| # | Block | Settings |
| --- | --- | --- |
| 1 | Git pull | Folder `/opt/app` |
| 2 | Rebuild & run | Folder `/opt/app`, with rebuild on |
| 3 | Wait | 15 seconds |
| 4 | Only continue if… | **URL responds OK**, `https://app.example.com/health`, otherwise fail |
| 5 | Send notification | `Deployed {{workflow}} on {{host}}` |

Add a failure alert too. Then, in the GitHub repository, open **Settings → Webhooks → Add webhook** and paste the address. GitHub calls it for a push to *any* branch. That's harmless here, because the server only pulls the branch it's on.

### Back up a database every night

**Trigger:** Every day at 03:00

| # | Block | Settings |
| --- | --- | --- |
| 1 | Run command | `mkdir -p /srv/backups && docker exec db pg_dump -U postgres -Fc app > /srv/backups/app-$(date +%F).dump` |
| 2 | Run command | `find /srv/backups -name 'app-*.dump' -mtime +14 -delete` |

Block 2 only runs if the backup worked, so a broken backup never deletes the old ones. In a container install, [mount](install.md#folders-for-workflows) `/srv/backups` first.

### Clean up only when it's needed

**Trigger:** Every day at 04:00

| # | Block | Settings |
| --- | --- | --- |
| 1 | Only continue if… | **Any disk is above** 85, otherwise stop |
| 2 | Run command | `docker image prune -af --filter until=168h` |
| 3 | Send notification | `Cleaned up {{host}}. The fullest disk is now at {{disk}}.` |

## Good to know

- **Time limits:** 10 minutes for one command, 30 minutes for the whole workflow.
- **No overlap:** if a workflow is still running, the next start is skipped.
- **Container installs** run commands inside ServerDash's container. Folders have to be [mounted](install.md#folders-for-workflows), and on Fedora or RHEL, Git pull and Rebuild & run need [one more setting](install.md#selinux).
- **Everything runs with ServerDash's rights,** which usually means root. Only let people you trust edit workflows.
- **The log of a run is saved,** including what commands print. Don't print secrets.


---

[← All guides](README.md)
