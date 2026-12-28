# Server tools

The **Tools** page: look at the server and fix things without SSH.

| Tool | What it's for | Needs |
| --- | --- | --- |
| [Processes](#processes) | What's running, and what it uses | |
| [Services](#services) | Start, stop and restart systemd services | Native install |
| [System logs](#system-logs) | Search the system journal | Native install |
| **Open ports** | Which programs accept connections, and on which port | |
| **Interfaces** | Network connections, their addresses and traffic | |
| [Files](#files) | Look through folders, preview and download | |
| [Host shell](#host-shell) | A terminal on the server | |
| [Browser](browser.md) | A web browser that runs on the server | Native install, extra setup |
| [Tests](#tests) | Run a command and see if it passes | |

Everyone sees **Interfaces**. The rest depend on your [role](access.md#permissions).

## Processes

Search by name, command, user or PID, and sort by CPU or memory. Open a process for its details.

- **Stop** asks the program to finish, so it can save its work. Try this first.
- **Kill** ends it at once. Use it when **Stop** doesn't help.

If a service or container started the process, it may come straight back. Stop the service or container instead.

## Services

Find a service, then start, stop or restart it, or read its logs. The switch under **Starts at boot** decides whether it starts with the server.

Stopping ServerDash's own service here ends the dashboard too. Start it again with `sudo serverdash start`.

## System logs

Pick a level and how many lines, and search the messages. Regular expressions work. **Follow** shows new messages as they come, and **Save** downloads what you see.

## Files

Browse the whole server, preview text, pictures and other common files, and download any file. It's for reading only: you can't upload, change or delete here.

> [!NOTE]
> Whoever has this permission can read every file, including passwords and keys.

## Host shell

A full terminal in your browser. On a **native install** it's a shell on the server, as root. On a **container install** it's a root shell on the server's own files too, but they're read-only, and it doesn't see the server's services.

Leaving the page ends the session and what runs in it. For something long, use `tmux` or `screen`, or a [script](scripts-and-rules.md#scripts).

## Tests

Run a command in a folder, such as `npm test` in your project, or one of your [saved scripts](scripts-and-rules.md#scripts). You see its output, how long it took, and whether it passed. A test passes when the command ends with exit code 0.


---

[← All guides](README.md)
