# HTTP API

The dashboard is built on this API, and your scripts can use it too.

It isn't versioned: a new version of ServerDash can change it. To start something from outside, a [webhook](workflows.md#webhooks) is simpler and safer, because it needs no account.

## Signing in

There are no API keys. A script signs in like a person and keeps the cookie, which works for 7 days:

```sh
URL=https://dash.example.com
curl -fsS -c cookies.txt "$URL/api/auth/login" \
  -H 'Content-Type: application/json' \
  -d '{"username":"reporter","password":"…"}'

curl -fsS -b cookies.txt "$URL/api/system"
```

Make a separate user for it, with a [role](access.md#roles) that only allows what the script needs. Leave [two-step sign-in](access.md#two-step-sign-in) off for that user: with it on, the answer is `{"twoStep": …}` and there's no session until someone enters a code. Keep `cookies.txt` private: it's as good as the password. When you're done, `POST /api/auth/logout` ends the session.

Behind Cloudflare Access, a script also has to get past Access. It's easiest to run it on the server and use `http://localhost:9900`.

## How it answers

Everything is JSON. When something fails, the body says why:

```json
{ "error": "authentication required" }
```

| Status | Meaning |
| --- | --- |
| `200`, `201`, `202`, `204` | It worked. `202` means it's still running in the background |
| `400` | Something in the request is wrong |
| `401` | Not signed in |
| `403` | Signed in, but not allowed |
| `404` | Doesn't exist |
| `429` | Too many wrong passwords. `Retry-After` says how many seconds to wait |
| `409` | Doesn't fit the current state, such as starting a workflow that's turned off |

## Examples

**Is it up?** This needs no sign-in, so it suits an uptime monitor:

```sh
curl -fsS "$URL/api/health"
```

**The last 30 days of CPU, memory, disk and network:**

```sh
curl -fsS -b cookies.txt "$URL/api/system/history?range=30d"
```

`range` can be `1h`, `24h`, `7d`, `30d` or `90d`.

**Restart a container:**

```sh
curl -fsS -b cookies.txt -X POST "$URL/api/containers/<id>/restart"
```

**Run a workflow:**

```sh
curl -fsS -b cookies.txt -X POST "$URL/api/workflows/<id>/run"
```

## Useful endpoints

| Request | What it does | Permission |
| --- | --- | --- |
| `GET /api/health` | Is it running | None, no sign-in |
| `GET /api/auth/me` | Who you are and what you may do | Any user |
| `GET /api/system` | Current CPU, memory, disks and load | Any user |
| `GET /api/system/history` | Saved metrics | Any user |
| `GET /api/system/processes` | Running processes | `server.processes` |
| `GET /api/services` | systemd services | `services.view` |
| `POST /api/services/{name}/{action}` | Start, stop or restart one | `services.control` |
| `GET /api/containers` | Containers | `containers.view` |
| `POST /api/containers/{id}/start` | Start one. Also `stop` and `restart` | `containers.control` |
| `GET /api/images` | Images | `containers.view` |
| `GET /api/k8s/pods` | Kubernetes pods | `kubernetes.view` |
| `GET /api/workflows` | Workflows and their IDs | `automation.workflows` |
| `POST /api/workflows/{id}/run` | Run one | `automation.workflows` |
| `GET /api/workflows/{id}/runs` | Its recent runs | `automation.workflows` |
| `POST /api/hooks/{token}` | Start a workflow by webhook | None, the token decides |
| `GET /api/audit/export` | Download the audit log | `audit.view` |

The full list, with the permission for each, is in [`server/internal/api/api.go`](../server/internal/api/api.go).


---

[← All guides](README.md)
