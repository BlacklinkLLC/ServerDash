# Security

What ServerDash can do on your server, how it protects that, and what's up to you.

## What it can do

ServerDash can control the whole server. Installed natively, it runs as root. In a container, it holds Docker's socket, which is as powerful as root. That's what makes it useful, and why an admin's account deserves the same care as the root password.

## What you should do

1. **Use HTTPS,** and don't open the port to the internet. See [HTTPS and remote access](https.md).
2. **Put a second lock in front** if it's reachable from outside: a VPN, or Cloudflare Access. The fewer people can reach the sign-in page, the better.
3. **Use a long, unique password** for every admin, and turn on [two-step sign-in](access.md#two-step-sign-in).
4. **Give people their own account,** with the smallest [role](access.md#roles) that works.
5. **Look twice at powerful permissions.** The Roles page marks the ones that can lead to control of the server, such as terminals, scripts and creating containers.
6. **Read what a plugin needs** before you turn it on. [Plugins aren't sandboxed](plugins.md#permissions).
7. **Keep it updated,** and [back it up](maintenance.md#back-up-automatically).

## What ServerDash does

| | |
| --- | --- |
| **Passwords** | Stored as bcrypt hashes. At least 8 characters |
| **Password guesses** | After 10 wrong passwords for an account, the address they came from has to wait up to 15 minutes. People who are signed in, or who sign in from elsewhere, don't notice |
| **Two-step sign-in** | Optional for each person: an authenticator app or passkeys. Each code works once. The app's key is encrypted, and recovery codes are only stored as hashes |
| **Sessions** | Last 7 days, and can be ended [one by one](access.md#signed-in-devices). A new password ends them all. The cookie can't be read by scripts, and is sent over HTTPS only when you use HTTPS |
| **Permissions** | Checked on the server for every request, not only hidden in the page. A changed role works at once, also for people who are signed in |
| **Other websites** | Can't make changes through your browser: requests from other sites are blocked |
| **First start** | Can be protected with a [setup code](install.md#setting-up-in-the-browser) |
| **Saved secrets** | API keys, the mail password, the single sign-on secret and authenticator app keys are encrypted in the database. The key is in a separate file, `secret.key` |
| **Single sign-on** | Nobody new gets in without an admin's approval. The provider's signature is always checked |
| **Audit log** | Records who did what. It can't be edited in the dashboard, and [holds no secrets](access.md#audit-log) |
| **Clusters** | Each server has its own secret. Your session is never sent to another server |

## Good to know

- **Workflows, scripts and terminals run with ServerDash's own rights.** Whoever can edit a workflow can do anything ServerDash can.
- **Webhook addresses are passwords.** Whoever has one can start that workflow.
- **What's public before signing in:** the name, logo, sign-in message, help link and announcement. Keep them free of secrets.
- **Container logs can contain secrets** that your apps print. Reading them is a separate permission.
- **Someone with root on the server** can change anything, the audit log included. Export it elsewhere if you need proof against that.

## Found a problem?

If you think you found a security hole, please don't describe it in a public issue. Open an issue that only says you'd like to report one privately, without details.


---

[← All guides](README.md)
