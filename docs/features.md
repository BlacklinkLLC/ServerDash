# All features

Everything ServerDash does today.

## Monitoring

- Server overview: health banner, resource gauges, and saved CPU, memory, disk, and network [history](install.md#metrics-history) over 1 hour, 24 hours, or 7 days
- Per-core CPU, swap, storage volumes, container summary, and top processes

## Server tools

- Process manager: search, sort, and stop or kill processes (admin)
- Listening ports and network interfaces
- systemd services and the system journal (native installs)
- Admin-only filesystem browser, host PTY terminal, saved-test runner, and a Chromium-powered remote browser with live screencast

## Containers and pods

- One **Containers** page that switches between Docker/Podman and Kubernetes, with the choice remembered in the browser
- Docker and Podman: create and remove containers, pull/remove images, start/stop/restart, live log streaming, and an admin-only [web terminal](containers.md#web-terminal)
- Adopt an already-running container into [ServerDash Containers](containers.md#serverdash-containers), preserving its image, env vars, ports, volumes, command, and restart policy (native installs only)
- [ServerDash Containers](containers.md#serverdash-containers): persist container definitions, deploy them from images, and restart or roll them back (native installs only)
- Kubernetes: list pods, deployments, and services across contexts and namespaces; scale or restart deployments, delete pods, and stream logs
- Nicknames: give any container or pod a friendlier display name

## Automation

- Built-in rules: auto-restart unhealthy containers, scheduled prune, and scheduled tar+gzip backups with retention
- Scripts: admin-written shell scripts that run on demand or on a cron schedule, with run history and captured output
- [Workflows](workflows.md): scheduled, block-based deployment automation (git pull, compose up, restart, run a command, wait)

## Administration

- Session-cookie login, forced first-run admin setup, and roles with permissions, including your own
- An admin area with an overview of what needs attention, and server-wide branding, default look and dashboard layout
- Per-user preferences: everyone picks their own theme (or makes one), accent color, font, spacing, corners, background, refresh speed and widget order, saved to their account
- [Profile pictures](access.md#profile-pictures), taken from the single sign-on account or uploaded
- The ServerDash/Blacklink Enterprise footer is intentional and cannot be hidden or edited from settings
- [Self-update](install.md#self-update): check for upstream changes and redeploy from the Admin panel

---

[← Back to the README](../README.md)
