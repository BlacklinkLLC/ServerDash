# Users, roles and sign-in

Who can get in, what they can do, and the record of what they did.

## Roles and first run

On first start, with an empty database, every page redirects to a setup screen that requires you to create an administrator account. Until that account exists, nothing else works: the dashboard, the container and Kubernetes views, and every API route except health, setup, and login are blocked. After setup, everyone must sign in.

Everyone has a role, and a role is a set of permissions. Set them under **Admin → Users** and **Admin → Roles**.

| Role | Can do |
| --- | --- |
| Admin | Everything |
| Operator | Create and control containers and pods, run operator plugin actions, and see processes, services and system logs |
| Viewer | See the dashboard, containers, pods and their logs |
| Auditor | See what a viewer sees, plus processes, services, system logs and the audit log. Changes nothing |
| Deployer | Create, deploy, restart and read logs for containers. Can't delete them or open a terminal |
| Automation manager | See what a viewer sees, and edit and run scripts and workflows |

If none of these fit, make your own role under **Admin → Roles**: start a new one or copy one, then tick its permissions. For example, a role can see containers without their logs, which can contain secrets.

- Changes apply right away, also to people who are signed in: an open terminal closes when someone loses access to it. They're recorded in the audit log.
- Nobody can give out a permission they don't have, change their own role, or change the account of someone who has permissions they don't.
- The last admin can't be deleted or given another role.
- Some permissions can lead to control of the whole server, for example terminals, files, scripts, workflows, creating containers and managing plugins. The Roles page says which and why. Give those only to people you trust with the server.
- Permissions apply to every container, not to one at a time.

**Upgrading:** admins, operators and viewers keep exactly the access they had. If you go back to an older version, people with any other role become viewers there.

**Clusters:** what someone may do also applies to the other servers they open from this one. Update every server to use the newer roles everywhere: a replica on an older version treats people with one as viewers.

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

[← Back to the README](../README.md)
