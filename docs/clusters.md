# Clusters

Manage several servers from one dashboard. Each server runs its own ServerDash, and one of them is the **primary**.

## Node or replica

| | Node | Replica |
| --- | --- | --- |
| Shows its status on the primary | ✅ | ✅ |
| Can be managed from the primary | ✅ | ✅ |
| Users and roles | Its own | Copied from the primary |
| Name, look and dashboard | Its own | Copied from the primary, except pictures |

Pick **node** if in doubt. Pick **replica** if the same people should be able to sign in on both servers.

> [!WARNING]
> Becoming a replica **replaces** the server's own users with the primary's. After that, you sign in there with an account from the primary.

## Add a server

1. Install ServerDash on the new server.
2. On the primary, open **Cluster → Add a server**. Choose node or replica and how long the token works, and press **Create token**.
3. On the new server, open **Cluster → Join a cluster**. If you're still setting it up in the browser, choose to join there. Paste the token, and enter:
   - the primary's address
   - **this server's own address,** as the primary can reach it. Without it, the primary only shows the server's status
4. It shows up on the primary within seconds.

A token works once. Any server becomes a primary when you create its first token.

## Manage another server

Pick it in the list at the top of the page, or press **Open** on the Cluster page. A bar shows which server you're managing, and takes you back.

**From the primary you can use** the dashboard, containers, Kubernetes, processes, services, logs, files and tests.

**On the server itself, you still open** terminals, workflows, plugins, users and settings.

You keep your own role: a viewer on the primary is a viewer on every server they open. Both audit logs record what you do. The other server's shows `primary/<your name>`.

## What has to be reachable

| From → to | For |
| --- | --- |
| New server → primary | Joining, and its status every 15 seconds |
| Primary → other server | Managing it |

A server behind a home router can report its status without any setup. To manage it too, connect both with a VPN such as WireGuard or Tailscale, and use that address.

**Use HTTPS** unless both are on a network you trust. What they send includes the server's secret and, for replicas, password hashes and the keys of authenticator apps.

**Behind Cloudflare Access,** the servers can't get past the sign-in page. [Let the two paths for joining through](https.md#add-cloudflare-access), and give each server an address without Access, such as its VPN address.

## Keep versions together

Update all servers around the same time. One that's older may not know newer roles, and treats the people who have one as viewers.

## Remove a server

On the primary, remove it on the Cluster page. Or on the server itself, choose **Leave cluster**. Either way it goes on working by itself, and keeps the users and settings it has.

## If a server shows as offline

It hasn't reported for about a minute.

1. Is ServerDash running there? `serverdash status`
2. Can it reach the primary? `curl https://<primary>/api/health`
3. Did the primary's address change? Leave the cluster and join again with a new token.


---

[← All guides](README.md)
