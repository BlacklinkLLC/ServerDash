# Architecture and development

How ServerDash is built, and how to change it.

## Run it from source

You need Go 1.21 or newer (it downloads the exact version by itself) and Node 20.19, 22.12 or newer.

```sh
# Terminal 1: the API, on port 8080
cd server && go run ./cmd/serverdash

# Terminal 2: the dashboard, on port 5173
cd web && npm install && npm run dev
```

Open `http://localhost:5173`. The database is `server/serverdash.db`. Delete it to start over.

> [!WARNING]
> This controls your real Docker, services and files. The buttons do what they say.

## Tests

```sh
cd server && gofmt -l . && go vet ./... && go test ./...
cd web && npm test && npm run build
```

`gofmt` should print nothing. The web tests also check the guides in this folder: that links work, and that every setting, permission, workflow block and API path they mention exists.

## How it fits together

```mermaid
flowchart LR
    B[Browser] --> W[Web server]
    W -- /api --> A[Go API]
    A --> D[(SQLite)]
    A --> C[Docker or Podman]
    A --> K[kubectl]
    A --> S[systemd and the host]
```

On a native install, the web server and the API are one Go program. In the container, a small Node server serves the page and passes `/api` on, so the browser only ever talks to one address. `supervisord` runs both.

| Folder | What's in it |
| --- | --- |
| `server/cmd/serverdash` | Where the program starts |
| `server/internal/api` | Every HTTP route, with the permission it needs |
| `server/internal/store` | The SQLite database, users, roles and permissions |
| `server/internal/workflow` | Workflow triggers and blocks |
| `server/internal/automation` | The scheduler, built-in rules, and what event triggers watch |
| `server/internal/containers`, `kubernetes`, `systemd`, `system` | Talking to Docker, `kubectl`, systemd and the host |
| `server/internal/alerts`, `mail` | Email alerts |
| `server/internal/sso`, `auth` | Signing in |
| `server/internal/cluster` | Several servers together |
| `server/internal/plugins` | Loading and running plugins |
| `server/internal/selfupdate` | Admin → Updates |
| `web/src/lib` | The dashboard, in Svelte 5 |
| `plugins` | The plugins that come with it |
| `install.sh`, `fix.sh` | The installer, with the `serverdash` command inside it, and the repair tool |

A few choices that explain the rest:

- **Kubernetes goes through `kubectl`,** so contexts and sign-in plugins you already have keep working.
- **Podman needs no code of its own,** because its socket speaks Docker's language.
- **One SQLite file** holds everything, so there's no database to run.

## Automatic tests

GitHub runs all of this on every push to `main` and every pull request: formatting, `go vet` and the tests for the API, the tests and build of the dashboard, the checks that keep these guides correct, and a build of the container that has to start and answer. It's in `.github/workflows/test.yml`.

It tells you when something broke, but doesn't stop anyone from installing it. Run the tests before you push.

## Adding things

- **A route:** register it in `api.go` with the permission it needs, and describe it for the audit log in `audit.go` if it changes something.
- **A permission:** add it in `store/permissions.go` and to the table in [Permissions](access.md#permissions).
- **A setting:** add it in `config.go`, `.env.example`, `docker-compose.yml` and the [settings reference](configuration.md). New features should be off, or safe, by default.
- **A workflow block:** add it in `workflow.go`, in `web/src/lib/automations/catalog.js` and to [Blocks](workflows.md#blocks).
- **A plugin:** needs no change to ServerDash. See [Writing a plugin](../plugins/README.md).

Existing installs have to keep working after an update, with their data. Never commit secrets.


---

[← All guides](README.md)
