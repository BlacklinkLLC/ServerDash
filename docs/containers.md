# Containers and Kubernetes

Everything on the **Containers** page: Docker or Podman containers, images, containers ServerDash manages itself, and Kubernetes.

If you have both Docker or Podman and Kubernetes, the switch at the top of the page changes between them. Your browser remembers the choice.

## Containers

Each container has these buttons, as far as your [role](access.md#permissions) allows:

| Button | What it does |
| --- | --- |
| **Start**, **Stop**, **Restart** | What they say |
| **Logs** | The last 200 lines, then new ones as they come |
| **Terminal** | [A shell inside the container](#web-terminal), if it's running |
| **Manage** | [Let ServerDash manage it](#adopt-a-container-you-already-have) |
| **Remove** | Stops and deletes the container. Named volumes and mounted folders stay |

The pencil next to a name gives the container a **nickname**. Only the dashboard shows it; the real name stays the same.

**New container** creates and starts one right away: image, ports, environment variables, volumes, command and restart policy. If you'll want to change or redeploy it later, make a [managed container](#serverdash-containers) instead.

**Images** lists what's downloaded, and can pull or remove images.

When a container fails its health check, click it in the banner on the dashboard to open its logs.

## ServerDash Containers

The **Managed** tab keeps a container's definition in ServerDash, so you can edit it and deploy it again. It needs a [native install](install.md#native) with Docker or Podman.

1. Press **New managed container**, fill it in, and save. Nothing runs yet.
2. Press **Deploy**. ServerDash pulls the image, removes the old container if there is one, and starts a new one called `sd-<name>`.
3. To change something, press **Edit**, save, and **Deploy** again.

> [!IMPORTANT]
> Each deploy replaces the container. Anything it saved outside a volume or mounted folder is lost, as with any container.

**Rollback** deploys again with the last image that worked and differs from the current one. It only changes the image: environment variables, ports and volumes stay as they are now. It needs different tags to tell versions apart, so use `myapp:1.4.2` rather than `myapp:latest`.

**Delete** removes the definition and the running container, without asking first.

### Adopt a container you already have

Press **Manage** next to a container on the **Containers** tab. ServerDash reads its image, environment variables, ports, volumes, command, labels and restart policy, and shows it on the **Managed** tab, marked **Existing**. The container keeps running, untouched.

The first **Deploy** recreates it under the same name. Before you do that, press **Edit** and check the definition. Things it doesn't keep, such as extra networks and memory limits, are gone after the deploy. For a container that belongs to a Compose project, a [workflow](workflows.md#deploy-when-you-push-to-github) with **Rebuild & run** is a better fit.

## Web terminal

**Terminal** opens a shell in the container, in your browser. It uses `bash` if the container has it, and `sh` otherwise. Images without any shell can't open one.

Closing the window ends the session. The audit log records who opened it and when, but not what was typed.

Admins have this permission at first. Think before you give it to others: from some containers, one can reach the whole server.

## Kubernetes

ServerDash uses `kubectl` with your kubeconfig, so every cluster and sign-in method that works there works here. [Set it up](install.md#kubernetes) first.

Pick a **context** at the top to choose the cluster. The page shows all namespaces.

| Tab | What you can do |
| --- | --- |
| **Pods** | Read logs, restart, delete, give a nickname |
| **Deployments** | Change the number of replicas, or restart with a rolling update |
| **Services** | See addresses and ports |

Restarting a pod deletes it, and its deployment starts a new one. A pod that nothing manages doesn't come back.


---

[← All guides](README.md)
