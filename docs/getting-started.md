# Getting started

From an empty server to a dashboard that's safe to use, in about ten minutes.

## Before you start

You need:

- a Linux server with **systemd**, and root access to it. ServerDash doesn't install on macOS or Windows, but you can open the dashboard from any device
- port **9900** free, or another one of your choice

You don't need Docker first. The installer adds it if it's missing.

## 1. Install

```sh
curl -fsSL https://raw.githubusercontent.com/BlacklinkLLC/ServerDash/main/install.sh | sudo bash
```

In a terminal, the installer asks how ServerDash should run:

| Choice | Pick it when |
| --- | --- |
| **Docker** | You already use Docker, or aren't sure |
| **Podman** | You use [Podman](install.md#podman) instead of Docker |
| **Native** | You want to manage systemd services and system logs too, or don't want containers |

You can switch later. See [Install](install.md) for what each one does.

## 2. Sign in

When it's done, the installer prints the address, the username (`admin`) and a password.

> [!IMPORTANT]
> Save that password now. It's shown once and isn't stored anywhere you can read it.

Open the address, usually `http://<your server>:9900`, and sign in. You can change the password under **Admin → Users → Reset password**, and should turn on [two-step sign-in](access.md#two-step-sign-in) under **Preferences → Security**.

If you chose to finish in your browser, the installer prints a **setup code** instead. Enter it on the first page and create your account there.

## 3. Put it behind HTTPS

Over plain HTTP, others on the network can read your password. Before you use ServerDash from outside your own network, follow [HTTPS and remote access](https.md).

## 4. Make it useful

Each of these takes a minute or two:

- **Get told when something breaks.** Set up [email alerts](alerts.md) under **Admin → Alerts**.
- **Back it up.** Turn on the **ServerDash backup** plugin and [run it every night](maintenance.md#back-up-automatically).
- **Give other people their own account.** Add them under **Admin → Users** with a [role](access.md#roles) that fits, instead of sharing yours.
- **Arrange the dashboard.** Pick a theme and choose your widgets under **Preferences**. Only you see those changes.
- **Automate one chore.** Open **Automations → Workflows** and start from a [template](workflows.md#templates).

## Finding your way around

| Page | What's there |
| --- | --- |
| **Dashboard** | Health, CPU, memory, disk and network, with history |
| **Tools** | Processes, services, logs, ports, files, a host shell, and more |
| **Containers** | Docker or Podman containers and images, and Kubernetes |
| **Cluster** | Other servers you manage from this one |
| **Plugins** | Extra widgets and buttons |
| **Preferences** | Your own picture, look and dashboard |
| **Automations** | Workflows, scripts and built-in rules |
| **Admin** | Users, roles, sign-in, branding, alerts, audit log and updates |

People only see the pages and buttons their role allows.

## If something doesn't work

Look it up in [Troubleshooting](troubleshooting.md), or run `sudo serverdash logs` to see what ServerDash says.


---

[← All guides](README.md)
