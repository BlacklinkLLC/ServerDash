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

It sets everything up and runs ServerDash as a service. Run it in a terminal and it asks how you'd like to install. At the end it prints the address and your admin password, which is shown only once, so save it.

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
echo "SERVERDASH_SETUP_CODE=$(openssl rand -hex 8)" >> .env   # the first page asks for this
docker compose up -d --build
```

</details>

To update, press **Update now** under **Admin → Updates**, or run `sudo serverdash update`. The [install guide](docs/install.md) covers every option, plus Podman, Kubernetes and SELinux.

> [!IMPORTANT]
> ServerDash can control your whole server. Put it behind HTTPS, and don't open its port to the internet. [Here's how](docs/https.md).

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
[Processes, open ports, files and a terminal](docs/tools.md). Native installs add systemd services, system logs and a [remote browser](docs/browser.md).

</td>
</tr>
<tr>
<td valign="top">

### 🔐 Control who gets in
[Roles](docs/access.md#roles) down to single permissions, [single sign-on](docs/access.md#single-sign-on) through OpenID Connect or Cloudflare Access, [two-step sign-in](docs/access.md#two-step-sign-in), and an [audit log](docs/access.md#audit-log) that can't be edited in the dashboard.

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

**New here?** [Getting started](docs/getting-started.md) takes you from an empty server to a safe dashboard in about ten minutes.

| | |
| :--- | :--- |
| 🚀 **Set up** | [Install](docs/install.md) · [HTTPS and remote access](docs/https.md) · [Settings reference](docs/configuration.md) |
| 🧰 **Use it** | [Containers and Kubernetes](docs/containers.md) · [Server tools](docs/tools.md) · [Workflows](docs/workflows.md) · [Scripts and rules](docs/scripts-and-rules.md) · [Email alerts](docs/alerts.md) · [Plugins](docs/plugins.md) · [Remote browser](docs/browser.md) |
| 👥 **Share it** | [Users, roles and sign-in](docs/access.md) · [Customization](docs/customization.md) · [Clusters](docs/clusters.md) |
| 🩺 **Keep it healthy** | [Updates and backups](docs/maintenance.md) · [Troubleshooting](docs/troubleshooting.md) · [Security](docs/security.md) · [The `serverdash` command](docs/command-line.md) |
| 🏗️ **Build on it** | [HTTP API](docs/api.md) · [Writing a plugin](plugins/README.md) · [Architecture and development](docs/development.md) · [All features](docs/features.md) · [Roadmap](docs/roadmap.md) |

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
