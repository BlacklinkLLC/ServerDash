# Updates and backups

How to update, back up, restore, move and remove ServerDash.

## Update

From the dashboard: **Admin → Updates → Update now**. The page says when there's something new, and reconnects by itself when the update is done.

From a terminal:

```sh
sudo serverdash update
```

Both download the latest code, rebuild, and restart ServerDash. Your data and `.env` aren't touched. Your own containers and services keep running, but the dashboard is away for a moment.

- **Native installs** need no setup for the button.
- **Container installs** need [one mount](install.md#update-from-the-dashboard) for the button. The terminal command works either way.

**If it stops with a git error,** you probably changed a file that came with ServerDash. See which with `git -C /opt/serverdash status`, move your change to [`docker-compose.override.yml`](install.md#change-the-compose-file-safely) or `.env`, and try again.

**Clusters:** update every server. The primary is a good one to start with.

## Back up automatically

The **ServerDash backup** plugin saves a copy of the database while ServerDash runs.

1. Under **Plugins → Manage**, turn on **ServerDash backup** and choose how many copies to keep. The default is 7.
2. Under **Automations → Workflows**, create a workflow that starts **Every day**, with one **Run plugin action** block: ServerDash backup, **Back up now**.
3. Press **Run now** once and check that it worked.

The copies are in `plugin-data/serverdash-backup` inside the [data folder](configuration.md#whats-stored-where).

> [!NOTE]
> Those copies are on the same disk as the original. Copy them to another machine too, for example with `rsync` in a [script](scripts-and-rules.md#scripts).

## Back up by hand

This saves everything: the database, pictures, plugins and the encryption key.

**Native install:**

```sh
sudo serverdash stop
sudo tar -czf serverdash-backup.tar.gz -C /var/lib/serverdash .
sudo serverdash start
sudo cp /opt/serverdash/.env serverdash.env
```

**Container install,** from the install folder:

```sh
sudo docker compose stop
sudo docker compose cp serverdash:/data ./serverdash-backup
sudo docker compose start
```

Use `docker compose stop` here, not `serverdash stop`. The second one removes the container, and then there's nothing to copy from.

Also keep a copy of `.env`, and of `docker-compose.override.yml` if you have one.

> [!IMPORTANT]
> A backup holds password hashes and, in `secret.key`, the key that opens saved API keys and passwords. Keep it private. The plugin's copies don't include `secret.key`, so after restoring one on a new server you'll have to enter those keys and passwords again, and set up authenticator apps again. Until then, use a passkey or a recovery code.

## Restore

Restoring replaces what's there now. Make a backup first if you might want it back.

**Native install,** from a full backup:

```sh
sudo serverdash stop
sudo tar -xzf serverdash-backup.tar.gz -C /var/lib/serverdash
sudo serverdash start
```

**Native install,** from one of the plugin's copies:

```sh
sudo serverdash stop
gunzip -c serverdash-20260131-030000.db.gz | sudo tee /var/lib/serverdash/serverdash.db > /dev/null
sudo serverdash start
```

**Container install,** from a full backup, in the install folder:

```sh
sudo docker compose stop
sudo docker compose cp ./serverdash-backup/. serverdash:/data
sudo docker compose start
```

For one of the plugin's copies, unpack it with `gunzip` and copy it to `serverdash:/data/serverdash.db` the same way.

You can restore into the same or a newer version of ServerDash. An older one might not understand the data.

## Move to another server

1. [Back up by hand](#back-up-by-hand) on the old server, and copy the backup and `.env` to the new one.
2. Install ServerDash there the same way, native or container.
3. [Restore](#restore), and put `.env` in the install folder.
4. Run `sudo serverdash restart` and sign in with your old account.

Before you start the new one, stop the old one if it's part of a cluster. Two servers with the same identity confuse the primary.

## Move from a container to a native install

1. Make a [container backup](#back-up-by-hand).
2. [Install natively](install.md#native). This stops the container.
3. Copy the backup over the new data:

   ```sh
   sudo serverdash stop
   sudo cp -a ./serverdash-backup/. /var/lib/serverdash/
   sudo serverdash start
   ```

4. Look through your workflows and scripts. They now run on the server itself, so paths such as `/rootfs/etc` become `/etc`.

The old volume stays until you delete it.

## Uninstall

```sh
sudo serverdash uninstall               # removes everything, data included
sudo serverdash uninstall --keep-data   # keeps users, settings and workflows
```

It asks you to type `uninstall` first. Your other containers and services aren't touched. The [remote browser](browser.md) and the build tools in `/usr/local/lib/serverdash-toolchain` are left behind, and you can delete them.


---

[← All guides](README.md)
