# All features

Everything ServerDash does today.

## Monitoring

- Server overview: health banner, resource gauges, and saved CPU, memory, disk, and network [history](configuration.md#metrics-history) over 1 hour, 24 hours, or 7 days
- Per-core CPU, swap, storage volumes, container summary, and top processes

## Server tools

- [Process manager](tools.md#processes): search, sort, and stop or kill processes
- Listening ports and network interfaces
- systemd services and the system journal (native installs)
- [File browser](tools.md#files), [host shell](tools.md#host-shell), [test runner](tools.md#tests), and a [remote browser](browser.md) that runs Chromium on the server

## Containers and pods

- One **Containers** page that switches between Docker/Podman and Kubernetes, with the choice remembered in the browser
- Docker and Podman: create and remove containers, pull/remove images, start/stop/restart, live log streaming, and an admin-only [web terminal](containers.md#web-terminal)
- Adopt an already-running container into [ServerDash Containers](containers.md#serverdash-containers), preserving its image, env vars, ports, volumes, command, and restart policy (native installs only)
- [ServerDash Containers](containers.md#serverdash-containers): persist container definitions, deploy them from images, and restart or roll them back (native installs only)
- Kubernetes: list pods, deployments, and services across contexts and namespaces; scale or restart deployments, delete pods, and stream logs
- Nicknames: give any container or pod a friendlier display name

## Automation

- [Built-in rules](scripts-and-rules.md#built-in-rules): auto-restart unhealthy containers, scheduled prune, and scheduled tar+gzip backups with retention
- [Scripts](scripts-and-rules.md#scripts): shell scripts that run on demand or on a cron schedule, with run history and captured output
- [Workflows](workflows.md): block-based automation (git pull, compose up, restart, run a command, check, notify), started by a schedule, a webhook, or something going wrong
- [Email alerts](alerts.md) for full disks, crashed containers and high CPU or memory, through Resend or SMTP
- [Plugins](plugins.md): 148 extra widgets and buttons, all off until you turn them on

## Administration

- [Roles](access.md#roles) with permissions, including your own, and an [audit log](access.md#audit-log)
- [Single sign-on](access.md#single-sign-on) through OpenID Connect or Cloudflare Access
- [Two-step sign-in](access.md#two-step-sign-in) with an authenticator app or a passkey, and a list of [signed-in devices](access.md#signed-in-devices) you can sign out
- [Clusters](clusters.md): manage several servers from one dashboard
- An admin area with an overview of what needs attention, and server-wide branding, default look and dashboard layout
- [Per-user preferences](customization.md): everyone picks their own theme (or makes one), accent color, font, spacing, corners, background, refresh speed and widget order, saved to their account
- [Profile pictures](access.md#profile-pictures), taken from the single sign-on account or uploaded
- The ServerDash/Blacklink Enterprise footer is intentional and cannot be hidden or edited from settings
- [Self-update](maintenance.md#update): check for upstream changes and redeploy from the Admin panel

---

[← All guides](README.md)
