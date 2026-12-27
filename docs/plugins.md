# Plugins

Add widgets and tools to the dashboard.

The **Plugins** page adds widgets and tools to ServerDash. Each plugin is a folder with a `plugin.json` and a few shell scripts; 148 plugin folders ship with ServerDash.

All plugins start turned off. Under Plugins → Manage, an admin can turn one on, change its settings, and show its widgets on the dashboard. Plugin actions can also run from a workflow with the **Run plugin action** block. Plugin widgets use the same width system as built-in widgets, and stale widget IDs are ignored if a plugin is later removed.

**Permissions.** Each plugin lists what it needs, such as the network, Docker or this server's files. An admin sees that list and approves it before the plugin runs, and again if an update asks for more. ServerDash doesn't pass a plugin anything it wasn't approved for. Plugins that were already on when you updated keep running and are marked for review.

This isn't a sandbox. A plugin's scripts run as the same user as ServerDash, so only add plugins you trust.

**When a plugin breaks,** the problem stays in its own panel. Plugins run as separate processes with time and output limits, and anything they leave running is stopped when they time out.

To write your own, see [plugins/README.md](../plugins/README.md) and the example in [examples/plugins/url-check](../examples/plugins/url-check).

---

[← Back to the README](../README.md)
