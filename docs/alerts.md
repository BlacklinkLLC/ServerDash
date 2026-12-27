# Email alerts

Get an email when something goes wrong, and another when it's fixed.

ServerDash can email you when something goes wrong, and again when it's fixed. Alerts are off until an admin sets them up under **Admin → Alerts**.

**What it watches** (each can be turned off):

- Disks that are nearly full (90% by default).
- Containers that fail their health check, crash, run out of memory, or keep restarting. Stopping a container yourself doesn't count.
- CPU or memory that averages above a limit (90% over 10 minutes by default). Short spikes don't count.

Checks run every 30 seconds. A problem sends one email when it starts and one when it's resolved. If the same problem comes back within the cooldown (60 minutes by default), ServerDash stays quiet unless it's still there when the cooldown ends.

**Providers:**

- **Resend**: enter an API key and a from address on a domain you've verified with Resend.
- **SMTP**: any server, using STARTTLS (usually port 587) or TLS (usually port 465). Unencrypted connections are only for a trusted local relay, and ServerDash won't send a password over one.

**Send test email** uses the saved settings and shows the provider's own error if it fails. Alerts that can't be sent are kept and retried for up to 23 hours, including across restarts.

The API key and SMTP password are encrypted in the database and never shown again after you save them. The encryption key is a separate file, `secret.key`, in `SERVERDASH_DATA_DIR`. Back it up separately: if you restore the database without it, enter the key and password again.

A container that exits with an error while ServerDash itself is stopped isn't reported.

---

[← Back to the README](../README.md)
