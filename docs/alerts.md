# Email alerts

Get an email when something goes wrong, and another when it's fixed. Alerts are off until you set them up under **Admin → Alerts**.

## Set it up

1. Choose a provider:

   | Provider | You need |
   | --- | --- |
   | **Resend** | An API key from [resend.com](https://resend.com), and a domain you verified there |
   | **SMTP** | The server, port, username and password from your mail provider |

2. Enter the **from** address, and who gets the emails. Up to 20 people, one per line.
3. Choose what to watch.
4. Turn on **Send email alerts** and save.
5. Press **Send test email**. If it fails, you see the provider's own error.

For SMTP, use **STARTTLS** with port 587 or **TLS** with port 465. **None** is only for a mail server on the same machine or a trusted network, and ServerDash never sends a password that way. Many providers, such as Gmail, want an app password instead of your normal one.

## What it watches

| Problem | Default | Good to know |
| --- | --- | --- |
| **Full disks** | 90% used | Every disk |
| **Unhealthy or crashed containers** | On | Failed health checks, crashes, running out of memory, and restarting over and over. Stopping one yourself doesn't count |
| **High CPU** | 90% on average for 10 minutes | Short spikes don't count |
| **High memory** | 90% on average for 10 minutes | The same |

You can turn each one off and change the numbers. ServerDash looks every 30 seconds.

## When emails are sent

- **One when a problem starts, one when it's over.** Nothing in between.
- **If it comes back quickly,** you don't get another email within the cooldown, 60 minutes unless you change it. If the problem is still there when the cooldown ends, you do.
- **If sending fails,** ServerDash keeps trying for up to 23 hours, also after a restart.

## What it can't tell you

- **That the server is down.** ServerDash runs on it, so it goes down too. Use an uptime service that checks `/api/health` from outside, or a second server in a [cluster](clusters.md), which shows it as offline.
- **That a container crashed while ServerDash was stopped.**
- **Other things,** such as a website or a systemd service. A [workflow](workflows.md) can do that, and can post to Discord, Slack or ntfy as well.

## Your key and password

They're encrypted in the database and never shown again. The key that opens them is a separate file, `secret.key`, in the [data folder](configuration.md#whats-stored-where). If you restore the database without it, enter them again.

If you change the SMTP server, port or username, you also have to enter the password again. That way nobody can send the saved password to a server of their own.


---

[← All guides](README.md)
