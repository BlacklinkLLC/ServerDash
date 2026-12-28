<div align="center">

<picture>
  <source media="(prefers-color-scheme: light)" srcset="docs/images/logo-light.svg">
  <img src="docs/images/logo-dark.svg" width="84" alt="">
</picture>

# ServerDash

**One dashboard for your servers, containers and pods.**<br>
Watch them, fix them and automate them, from any browser, phones included.

<kbd>Docker</kbd> <kbd>Podman</kbd> <kbd>Kubernetes</kbd> <kbd>systemd</kbd>

[**Install**](#install) · [**What it does**](#what-it-does) · [**Docs**](#documentation) · [**Develop**](#development)

<br>

<picture>
  <source media="(prefers-color-scheme: light)" srcset="docs/images/dashboard-light.webp">
  <img src="docs/images/dashboard-dark.webp" width="100%" alt="The dashboard, with server health, gauges for CPU, memory, swap and disk, and history charts">
</picture>

<sub>Screenshots use made-up data.</sub>

</div>

## Install

One command on a Linux server:

```sh
curl -fsSL https://raw.githubusercontent.com/BlacklinkLLC/ServerDash/main/install.sh | sudo bash
```

It sets everything up and runs ServerDash as a service. Run it in a terminal and it asks how you'd like to install. Then open `http://<your server>:9900` and create your admin account.

<details>
<summary><b>Other ways to install</b></summary>

<br>

**Without Docker**, as a single program that can also manage systemd services:

```sh
curl -fsSL https://raw.githubusercontent.com/BlacklinkLLC/ServerDash/main/install.sh | sudo bash -s -- --runtime native
```

**Finish in the browser**, protected by a one-time setup code:

```sh
curl -fsSL https://raw.githubusercontent.com/BlacklinkLLC/ServerDash/main/install.sh | sudo bash -s -- --web-setup
```

**With Docker Compose**, from a clone of this repository:

```sh
cp .env.example .env
docker compose up -d --build
```

</details>

To update, press **Update now** under **Admin → Updates**, or run `sudo serverdash update`. The [install guide](docs/install.md) covers every option, plus Podman, Kubernetes and SELinux.

> [!IMPORTANT]
> ServerDash can control your whole server. Put it behind HTTPS, and don't open it to the internet without a reverse proxy or tunnel in front.

## What it does

<table>
<tr>
<td width="50%" valign="top">

### 📈 Monitor
Live CPU, memory, disk and network, with up to 90 days of saved history. [Email alerts](docs/alerts.md) tell you when a disk fills up or a container crashes, and again when it's fixed.

</td>
<td width="50%" valign="top">

### 📦 Run containers
Start, stop, deploy and remove containers on Docker or Podman, and manage pods and deployments on Kubernetes. Stream logs or [open a shell](docs/containers.md#web-terminal) in the browser.

</td>
</tr>
<tr>
<td valign="top">

### ⚡ Automate
Build [workflows](docs/workflows.md) from blocks: pull, rebuild, check, notify. Start them on a schedule, from a webhook, or when something breaks.

</td>
<td valign="top">

### 🛠️ Look after the server
Processes, open ports, files, a terminal and a [remote browser](docs/browser.md). Native installs add systemd services and system logs.

</td>
</tr>
<tr>
<td valign="top">

### 🔐 Control who gets in
[Roles](docs/access.md#roles-and-first-run) down to single permissions, [single sign-on](docs/access.md#single-sign-on) through OpenID Connect or Cloudflare Access, and an [audit log](docs/access.md#audit-log) that can't be edited in the dashboard.

</td>
<td valign="top">

### 🌐 Manage many servers
Link servers into a [cluster](docs/clusters.md) and switch between them from one dashboard. Replicas share the same users and look.

</td>
</tr>
<tr>
<td valign="top">

### 🎨 Make it yours
20 built-in themes, or [make your own](docs/customization.md#custom-themes). Everyone picks their own look and dashboard, and admins set the name, logo and sign-in page.

</td>
<td valign="top">

### 🧩 Add more
148 [plugins](docs/plugins.md) come with it, all off until you turn them on. Each one shows what it needs before it runs, and you can write your own in shell.

</td>
</tr>
</table>

## A closer look

<table>
<tr>
<td width="50%"><img src="docs/images/containers.webp" alt="The containers page, with buttons to stop, restart, read logs and open a terminal"><br><div align="center"><sub><b>Containers</b> on Docker or Podman</sub></div></td>
<td width="50%"><img src="docs/images/automations.webp" alt="The automations page, with a list of workflows and when each one last ran"><br><div align="center"><sub><b>Workflows</b> that run by themselves</sub></div></td>
</tr>
<tr>
<td><img src="docs/images/themes.webp" alt="The theme picker, with the Tokyo Night theme selected"><br><div align="center"><sub><b>Themes</b> for each person</sub></div></td>
<td><img src="docs/images/processes.webp" alt="The process manager, sorted by CPU use"><br><div align="center"><sub><b>Processes</b> and other server tools</sub></div></td>
</tr>
</table>

## Documentation

| Guide | What's in it |
| :--- | :--- |
| 🚀 [Install and configure](docs/install.md) | Install options, settings, where data is stored, updating |
| ✨ [All features](docs/features.md) | The complete list |
| 👥 [Users, roles and sign-in](docs/access.md) | Permissions, single sign-on, profile pictures, audit log |
| 🎨 [Customization](docs/customization.md) | Branding, themes, dashboard widgets |
| 📦 [Managed containers and terminals](docs/containers.md) | Deploy, adopt and roll back containers, web terminal |
| ⚡ [Workflows](docs/workflows.md) | Triggers, blocks, variables, file access |
| 🔔 [Email alerts](docs/alerts.md) | What's watched, Resend and SMTP |
| 🌐 [Clusters](docs/clusters.md) | Primaries, nodes and replicas |
| 🧩 [Plugins](docs/plugins.md) | Turning them on, permissions, [writing your own](plugins/README.md) |
| 🖥️ [Remote browser](docs/browser.md) | Setting up Chromium on the server |
| 🏗️ [Architecture and development](docs/development.md) | How it's built |
| 🗺️ [Roadmap](docs/roadmap.md) | What might come next |

## Development

You need Go and Node. Run each part in its own terminal:

```sh
cd server && go run ./cmd/serverdash          # API on :8080
cd web && npm install && npm run dev          # dashboard on :5173
```

Run the tests with `go test ./...` in `server/` and `npm test` in `web/`.

## License

ServerDash is free to use, change and share under the [MIT License](LICENSE).

<br>

<div align="center">

<picture>
  <source media="(prefers-color-scheme: light)" srcset="docs/images/logo-light.svg">
  <img src="docs/images/logo-dark.svg" width="28" alt="">
</picture>

**ServerDash** by [Blacklink](https://blacklink.net)

</div>
