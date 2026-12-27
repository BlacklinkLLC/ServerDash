# Roadmap

Ideas for later. None of this is built yet unless it says so.

## Core dashboard
- Temperature monitoring (where available), and storage health
- Server groups and tags

## Service management
- Container resource usage, uptime, exposed ports, mounted volumes, and image/version
- Environment variables with secrets hidden
- Toggle automatic restart and recreate containers from saved definitions
- Service dependencies and health checks

## Logs
- Search, plus filtering by severity and time
- Download, clear, and rotate logs
- Automatic detection of common errors

## Deployments
- Deploy new services and update existing ones from git repositories
- Deployment status and logs, plus scheduled deployments
- Health verification after each deploy and automatic rollback on failure (manual rollback is already supported)

## Server administration
- SSH terminal and file upload/download (local file browsing and host terminal are already supported)
- Service configuration editor and environment variable management
- Firewall status and DNS configuration (systemd service management and network interfaces are already supported)
- Reboot/shutdown controls and package update status

## Networking
- Port and service map, and internal service addresses
- Reverse proxy, Cloudflare Tunnel, and DNS status
- Connection monitoring

## Storage and backups
- Volume management, storage cleanup, large-file detection, disk health, and snapshot status
- Create, restore, and verify backups, with history and retention policies
- Remote backup destinations and backup encryption

## Security
- Blacklink Auth integration and 2FA
- API keys, session management, automatic session expiration, and login history
- IP allow/deny lists and secrets management
- Confirmation prompts for destructive actions

## Monitoring and alerts
- Alerts for service down, high temperature, SSL certificate expiry, and failed deployments
- Custom alerts, webhook notifications, and alert history
- Maintenance mode

## Blacklink-specific
- A Blacklink service registry with product logos and service ownership
- Production, staging, and development environments, with version tracking and deployment channels
- Internal domains
- Status for Blacklink Auth, Cloudflare, R2, and databases, plus API health checks
- Dependency visualization

## Planned: Service Details page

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

---

[← Back to the README](../README.md)
