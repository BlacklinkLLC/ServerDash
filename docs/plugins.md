# Plugins

Plugins add widgets to the dashboard, and buttons that do something. ServerDash comes with 148, all turned off.

## Turn one on

1. Open **Plugins → Manage** and find it.
2. Look at [what it needs](#permissions), and approve it.
3. Fill in its settings, if it has any.
4. Choose whether its widgets appear on the dashboard.

Then move or resize the widgets under **Preferences → Dashboard** for yourself, or **Admin → Dashboard** for everyone.

## Good ones to start with

| Plugin | What it does |
| --- | --- |
| **ServerDash backup** | Saves copies of ServerDash's database. [Run it every night](maintenance.md#back-up-automatically) |
| **SSL certificates** | Shows how many days your certificates are still valid |
| **Uptime monitor** | Shows whether your websites answer, and how fast |
| **Docker disk usage** | Shows what takes up space, with buttons to free it |
| **Folder sizes** | Shows how big the folders you choose are |

The rest are mostly small widgets with one number or list each. Their names start with what they're about:

| Starts with | About |
| --- | --- |
| `sys-` | Hardware and system: temperature, battery, uptime, users |
| `net-` | Network: DNS, ports, connections, websites |
| `store-` | Disks, folders and logs |
| `svc-` | Services such as nginx, PostgreSQL and cron, and available updates |
| `sec-` | Security checks: SSH settings, failed sign-ins, open ports |
| `docker-`, `podman-`, `k8s-` | Containers and pods |
| `dev-` | Versions of installed programming tools |

If a program a plugin needs is missing, its page says which.

## Permissions

Each plugin says what it needs, such as the network, Docker or the server's files. An admin approves that before it runs, and again if an update asks for more. ServerDash doesn't hand a plugin anything that wasn't approved.

> [!WARNING]
> That isn't a sandbox. A plugin's scripts run as the same user as ServerDash, usually root, so a bad one could take more than it says. Only add plugins you trust, and read their scripts first. They're short.

## Buttons

Some plugins have actions. Each one says who may use it: admins, or operators too. A [workflow](workflows.md#blocks) can press them with **Run plugin action**.

## When one breaks

The problem stays in its own box, and the rest of the dashboard goes on. Plugins have a time limit: 20 seconds for a widget and 5 minutes for a button.

Removed plugins disappear from everyone's dashboard by themselves.

## Add your own

Put its folder in `plugins` inside the [data folder](configuration.md#whats-stored-where), and press **Rescan folders**. **Plugins → Manage** shows the exact path.

A plugin is a `plugin.json` file and a few shell scripts. See [Writing a plugin](../plugins/README.md), and copy the [example](../examples/plugins/url-check) to start.


---

[← All guides](README.md)
