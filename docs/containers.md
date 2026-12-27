# Managed containers and terminals

Containers that ServerDash keeps and deploys itself, and shells inside running ones.

## ServerDash Containers

On native installs with Docker or Podman reachable locally, the **Containers** page adds a **Managed** tab. Managed containers are defined and stored in ServerDash's own SQLite database, so they survive ServerDash restarts and can be edited from the UI.

A managed container records the image, environment variables, ports, volumes, command, and restart policy. From the UI, people whose [role](access.md#roles-and-first-run) allows it can deploy, start, stop, restart, edit, delete, and roll back to a previous definition. Each deploy is recorded in the container's history.

Existing Docker/Podman containers can be adopted from the **Containers** tab with **Manage**. ServerDash reads the live container config, keeps its current name, and records an "adopted" entry in the history; the next deploy recreates it from the saved definition instead of renaming it. Adopted containers are marked **Existing** in the Managed tab.

Managed containers are hidden on containerized ServerDash installs and when no Docker/Podman socket is available; ordinary Docker/Podman controls remain available.

## Web terminal

Admins see a **Terminal** button on every running container in the Containers page. It opens an interactive shell in the browser: xterm.js talking to the Engine API's exec/attach endpoints over WebSocket, with full PTY resize support. It tries `bash` first and falls back to `sh` for minimal images. It works with Podman containers unmodified, because it uses the same Engine API client as every other container control.

---

[← Back to the README](../README.md)
