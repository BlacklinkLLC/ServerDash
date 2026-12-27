# Architecture and development

How ServerDash is built, and how to run it from source.

## Architecture

| Component | Stack | Role |
| --- | --- | --- |
| `server/` | Go | Backend and API |
| `web/` | Svelte + Vite, served by Express or the native Go binary | Dashboard UI; proxies `/api` (including WebSocket log and terminal streams) to the backend, so the browser talks to a single origin |
| `install.sh` | Shell | Installs the runtime if needed, fetches ServerDash, and runs it as a systemd service |

Both processes run in one container under `supervisord` (see `Dockerfile` and `docker/supervisord.conf`).

**What the backend does:**
- **Host metrics** (CPU, memory, load, disk) via gopsutil.
- **Container control** through the Docker Engine API. Podman's socket is API-compatible, so the same client handles both. This also powers container creation/removal, image management, and the web terminal.
- **ServerDash Containers** on native installs: managed definitions, deploy history, and rollback stored alongside the rest of ServerDash's data.
- **Kubernetes** pods, deployments, services, scaling, restarts, and logs by shelling out to `kubectl`. This reuses whatever kubeconfig, contexts, and auth plugins you already have instead of reimplementing cluster auth.
- **Storage** of auth (session cookies, bcrypt), users and roles, nicknames, automation rules, scripts, workflows, settings, user preferences, and managed container definitions in an embedded SQLite database (`internal/store`).
- **Scheduling** of automation rules, scripts, and workflows through a cron runner (`internal/automation`), including per-workflow time zones.
- **Workflows** via `internal/workflow`, the block-based deployment language. See [Workflows](workflows.md).
- **Self-update** via `internal/selfupdate`. See [Self-update](install.md#self-update).
- An authenticated HTTP and WebSocket API that exposes all of it.

## Local development

```sh
# Terminal 1: Go API on :8080
cd server && go run ./cmd/serverdash

# Terminal 2: Svelte dev server on :5173, proxying /api to :8080
cd web && npm install && npm run dev
```

---

[← Back to the README](../README.md)
