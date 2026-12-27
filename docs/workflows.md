# Workflows

Automate deployments and fixes, one block at a time.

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

## Filesystem access

Because ServerDash itself runs in a container, the default `docker-compose.yml` can't reach your projects. A workflow's `dir` must exist inside ServerDash's container at the same path as on the host, so that the bundled `git` and `docker compose` can find it.

Uncomment the mount in `docker-compose.yml` and point it at the parent directory that holds your deployed projects (for example, `/opt:/opt`). Don't use `/tmp`. Under a systemd-managed Docker daemon with `PrivateTmp`, `/tmp` resolves to dockerd's own empty tmpfs rather than the host's, so the mount would silently bind the wrong directory.

## SELinux hosts

On SELinux-enforcing hosts (Fedora, RHEL, CentOS), two extra steps apply:

- Bind-mounted directories need `:Z` to be readable, the same as the kubeconfig mount.
- `:Z` is not enough for the `git_pull` and `compose_up` blocks. SELinux's container policy separately blocks a container's own nested `docker` and `git` CLI calls against the mounted socket. The dashboard's normal container controls (start, stop, restart) are unaffected because they call the Engine API directly instead of going through the CLI.

To use those two blocks, uncomment `security_opt: label=disable` in `docker-compose.yml`. This runs ServerDash unconfined, which is a real reduction in isolation, so only do it if you need them.

Git's "dubious ownership" check, which would otherwise trigger because the container runs as root over a host-user-owned directory, is handled for you. No `safe.directory` setup is needed.

---

[← Back to the README](../README.md)
