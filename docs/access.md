# Users, roles and sign-in

Who can get in, what they can do, and the record of what they did.

**On this page:** [Accounts](#accounts) · [Two-step sign-in](#two-step-sign-in) · [Signed-in devices](#signed-in-devices) · [Roles](#roles) · [Permissions](#permissions) · [Single sign-on](#single-sign-on) · [Profile pictures](#profile-pictures) · [Audit log](#audit-log)

## Accounts

Everyone signs in, and nothing but the sign-in page works before that. The first account is an admin. The installer creates it, or you do [in the browser](install.md#setting-up-in-the-browser).

Add people under **Admin → Users → Add user** with a username (at least 3 characters), a password (at least 8) and a role. There's no invitation email, so tell them the password yourself.

- **Forgotten password:** press **Reset password** next to their name. That also signs them out everywhere. If no admin can sign in, see [Troubleshooting](troubleshooting.md#signing-in).
- **Staying signed in:** a session lasts 7 days. See [signed-in devices](#signed-in-devices).
- **Someone left:** delete their account. They're signed out at once.

## Two-step sign-in

With this on, a stolen password isn't enough to get in. It's off until someone turns it on for themselves, under **Preferences → Security**. Everyone with powerful permissions should.

| Way | What you do when you sign in | Good to know |
| --- | --- | --- |
| **Authenticator app** | Type the 6-digit code from your phone | Works at every address. Any app that scans a QR code will do |
| **Passkey** | Use your fingerprint, face, screen lock or a security key | Can't be tricked by a fake sign-in page. Needs [HTTPS](https.md) and only works at the address where you added it, not at an IP address |

One is enough, but having both is safer. You need your password to add or remove one.

**Recovery codes.** When you turn on your first way, you get 8 codes. Save them: each one lets you in once if you lose your phone or passkey. You can make new ones at any time, which cancels the old ones.

**Someone lost everything?** Whoever manages users can press **Turn off two-step** next to their name under **Admin → Users**. Make sure it's really them asking. If it's the only admin, see [Troubleshooting](troubleshooting.md#signing-in).

**Good to know:**

- It's only for signing in with a password. [Single sign-on](#single-sign-on) relies on the provider, so turn it on there.
- **Admin → Users** shows who has it on. There's no way yet to make everyone use it.
- After 10 wrong codes, that account has to wait up to 15 minutes.
- In a [cluster](clusters.md), replicas ask for it too. Update them first: one on a version from before this feature only asks for the password.

## Signed-in devices

**Preferences → Security** lists the browsers you're signed in on, with when and from which address each was last used. That's accurate to about 5 minutes. **Sign out** ends one, and closes the terminals and logs it has open within seconds.

People who manage users can press **Sign out** next to someone's name to end all of that person's sessions.

With Cloudflare Access, requests are signed in without a session here, so those devices aren't listed. End them in Cloudflare.

## Roles

Everyone has one role, and a role is a set of [permissions](#permissions).

| Role | Can do |
| --- | --- |
| **Admin** | Everything |
| **Operator** | Create and control containers and pods, run operator plugin actions, and see processes, services and system logs |
| **Viewer** | See the dashboard, containers, pods and their logs |
| **Auditor** | See what a viewer sees, plus processes, services, system logs and the audit log. Changes nothing |
| **Deployer** | Create, deploy, restart and read logs for containers. Can't delete them or open a terminal |
| **Automation manager** | See what a viewer sees, and edit and run scripts and workflows |

If none of these fit, make your own under **Admin → Roles**: start a new one or copy one, then tick its permissions.

**Which one to give?** Someone who only wants to know if things are up: viewer. Someone who releases your apps: deployer. Someone who fixes things at night: operator. Keep admin for one or two people.

**The rules:**

- Changes work right away, also for people who are signed in. An open terminal closes when someone loses access to it.
- Nobody can give out a permission they don't have, change their own role, or change the account of someone who has permissions they don't.
- The last admin can't be deleted or given another role.
- Permissions apply to all containers, not to one at a time.
- **In a cluster,** they also apply to the other servers someone opens from this one. A server on an older version treats people with a newer role as viewers.

**After an update:** admins, operators and viewers keep the access they had. If you go back to an older version, people with any other role become viewers there.

## Permissions

⚠️ marks the ones that can lead to control of the whole server. Give those only to people you trust with it. The dashboard's numbers need no permission: everyone who can sign in sees them.

| Permission | ID | |
| :--- | :--- | :--- |
| **Containers** | | |
| See containers and images | `containers.view` |  |
| Read container logs, which can contain secrets | `containers.logs` |  |
| Start, stop, restart and nickname containers | `containers.control` |  |
| Create, deploy and update containers, and pull images | `containers.deploy` | ⚠️ A new container can be given access to every file on the server. |
| Delete containers and images | `containers.delete` |  |
| Open a terminal in a container | `containers.terminal` | ⚠️ Some containers can control the server. |
| **Kubernetes** | | |
| See pods, deployments and services | `kubernetes.view` |  |
| Read pod logs, which can contain secrets | `kubernetes.logs` |  |
| Scale, restart and delete | `kubernetes.manage` |  |
| **Server** | | |
| See processes and open ports | `server.processes` |  |
| Stop processes | `server.signal` |  |
| See system services | `services.view` |  |
| Start, stop, enable and disable system services | `services.control` |  |
| Read the system log | `server.logs` |  |
| Read files anywhere on the server | `server.files` | ⚠️ This includes passwords and keys. |
| Open a terminal on the server | `server.terminal` | ⚠️ This is full control of the server. |
| Use the browser that runs on the server | `server.browser` | ⚠️ It can open files and pages only the server can reach. |
| **Automation** | | |
| Edit and run scripts and tests | `automation.scripts` | ⚠️ A script can do anything on the server. |
| Edit and run workflows | `automation.workflows` | ⚠️ A workflow can run any command. |
| Change the built-in rules, and clean up unused containers and images | `automation.rules` | ⚠️ Backups can copy any folder on the server. |
| **Plugins** | | |
| Run plugin actions meant for operators | `plugins.run` |  |
| Turn plugins on, change them and run all their actions | `plugins.manage` | ⚠️ Plugins run commands on the server. |
| **Administration** | | |
| Manage users, sign-in requests and roles, up to their own permissions | `users.manage` |  |
| Set up single sign-on | `sso.manage` | ⚠️ Whoever chooses the sign-in provider can decide who gets in as whom. |
| Change the appearance settings | `settings.manage` |  |
| Change email alerts | `alerts.manage` |  |
| Manage the cluster | `cluster.manage` | ⚠️ Another server can be given a copy of every account, or control of this one. |
| Update ServerDash | `updates.manage` |  |
| Read and export the audit log | `audit.view` |  |

## Single sign-on

ServerDash can sign people in through an OpenID Connect provider (Authentik, Keycloak, Google, Entra ID and others), through Cloudflare Access, or both. Both are off by default. Set them up under **Admin → Single sign-on**; changes work right away, without a restart. Signing in with a local username and password always keeps working.

**Nobody new gets in automatically.** The first time someone signs in through SSO, they appear under **Admin → Single sign-on**. Meanwhile they see a page that says they're waiting, and it lets them in by itself once they're approved. An admin approves them with a role, or links them to an existing account. People are recognized by the provider's permanent ID for them (issuer and subject), never by email or username, so nobody can take over an account by having a matching email.

### OpenID Connect

1. Create a web application with your provider and give it this redirect URL: `https://<your ServerDash host>/api/auth/oidc/callback`
2. Under **Admin → Single sign-on → OpenID Connect**, enter the issuer URL, client ID and client secret, tick **Let people sign in this way** and save. ServerDash checks that the provider answers before it turns this on.

The client secret is stored encrypted and never shown again. If you change the issuer or client ID, you have to enter it again.

ServerDash uses the authorization code flow with PKCE (S256) and asks only for `openid profile email`.

### Cloudflare Access

If Access already protects your dashboard, ServerDash can use its sign-in instead of asking again:

1. Open the dashboard at its Cloudflare address and go to **Admin → Single sign-on**.
2. Press **Fill in from my connection**, or enter your team domain (`your-team.cloudflareaccess.com`) and the application's Audience (AUD) tag yourself, then save.
3. Press **Link to my account**, so Access signs you in as yourself.

ServerDash checks the signature, issuer, audience and expiry of the token Access adds to each request, so sending the header yourself from inside your network does nothing. Signing out also signs you out of Access.

### Profile pictures

If the provider has a picture of someone, ServerDash uses it for their account. With OpenID Connect that works by itself when the provider sends the standard `picture` claim, as Google does. Cloudflare Access leaves it out unless you ask for it: in the Zero Trust dashboard, edit your identity provider and add `picture` under **OIDC Claims**.

Anyone can upload a different picture or remove theirs under **Preferences → Profile**, and signing in never overrides that choice. Someone's picture is only visible to them and to people who can manage users.

ServerDash downloads the picture itself, so browsers never contact the provider for it. It accepts PNG, JPEG, GIF and WebP up to 1 MB, and it won't open addresses on your private network unless they belong to the provider. Pictures are stored in the database and aren't copied to replicas.

### Good to know

- Changing these settings needs the **Set up single sign-on** permission, which only admins have at first. Give it only to people you trust with the server: whoever chooses the provider can decide who gets in as whom.
- ServerDash refuses to turn off or replace a provider while no admin has a password, so you can't lock everyone out.
- You can set providers up in `.env` instead, with the `SERVERDASH_OIDC_*` and `SERVERDASH_ACCESS_*` settings in `.env.example`. Those always win, and the page shows them as read-only. To manage a provider in the app, remove its lines from `.env`, restart, and enter it there.
- In a cluster, each server has its own single sign-on settings.

## Audit log

**Admin → Audit log** shows who did what, to what, when, from which address, and whether it worked. It covers sign-ins, container and image actions, shell and browser sessions (opened and closed), scripts, workflows and other automations (including ones that run by themselves), users, plugins, the cluster, and settings changes. You can filter it and export the result as CSV or JSON.

- **It can't be edited.** There's no way to change or delete entries in the dashboard, and the database refuses to change them or delete recent ones. Someone with root on the server can still alter the database file, so export or back it up elsewhere if you need proof against that.
- **It never holds secrets.** Passwords, keys, tokens, script contents and environment variables aren't recorded. Neither is what's typed in a shell. A failed sign-in only shows the username if that account exists, in case someone typed a password there.
- **Entries are kept for a year.** Change that with `SERVERDASH_AUDIT_DAYS` (at least 30).
- **Behind a reverse proxy or tunnel,** set `SERVERDASH_TRUSTED_PROXIES` to its address, or the log shows the proxy instead of the visitor. Only list proxies you control: anyone else could fake the address.

Actions on another server in a cluster are recorded on both: here with your name, and there as `primary/<your name>`.

---

[← All guides](README.md)
