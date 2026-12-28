# Customization

Change the name, look and dashboard: for everyone as an admin, or only for yourself.

| Where | Changes it for |
| --- | --- |
| **Preferences** | Only you, on all your devices |
| **Admin → Branding**, **Default look** and **Dashboard** | Everyone, unless they chose something themselves |

What someone sets under Preferences wins. Every setting there has a **Use server default** button to go back.

## Your own look

Under **Preferences → Look**:

- **Theme:** 20 built-in ones, dark and light. **Match device** switches between Dark and Light along with your phone or computer
- **Accent color:** for buttons, links and charts. Some themes bring their own, until you pick one
- **Font, spacing, corners and background**

Under **Preferences → Profile** you can [change your picture](access.md#profile-pictures).

## Custom themes

**Make your own** starts from the theme that's selected. Four colors are enough: page, cards, text and accent. ServerDash works out the rest, and **More colors** lets you set those too. It warns you when text would be hard to read.

- Themes you make under **Preferences** are only for you.
- Themes an admin makes under **Admin → Default look** are offered to everyone, and one can be the default.
- Each place holds up to 30. If a shared theme is deleted, whoever used it goes back to the default.

**To give one to somebody,** open it and choose **Copy to share** or **Download**. They use **Import**. A theme is a small JSON file with a name and colors, and nothing else in it is read.

## The dashboard

Under **Preferences → Dashboard** for you, or **Admin → Dashboard** for everyone.

**Widgets:** choose which ones to show, drag them into order, and make each one full, half or a third of the page wide. On very wide screens, half-width ones shrink to a third so more fits.

| Widget | Shows |
| --- | --- |
| **Health banner** | Whether everything is fine, and what isn't |
| **Resource gauges** | CPU, memory, swap and disk right now |
| **CPU history chart**, **Memory history chart** | The last hour, 24 hours or 7 days |
| **Network throughput chart** | Downloads and uploads |
| **Disk activity chart**, **Disk space history chart** | Reading and writing, and how full disks get |
| **Per-core CPU bars** | Each core |
| **Storage volumes** | Each disk, and how full it is |
| **Container summary** | How many run, and which don't |
| **Top processes** | What uses the most |

[Plugins](plugins.md) add more. If a widget you expect is missing, look for it here: with your own layout, new ones start hidden.

**Refresh:** how often open pages ask for new numbers. 5 seconds is enough for most. Below 2 seconds, every open dashboard keeps the server's CPU busy.

**Warning colors:** gauges are green, then yellow and red at the levels you choose, whatever the accent color.

## Branding

Under **Admin → Branding**:

- the name, and a line above it
- a logo, another one for light themes if you like, and the browser tab icon
- the sign-in page: message, background picture and help link
- an **announcement** at the top of every page, such as "Restarting tonight at 22:00". People can close it, unless it's a critical one

| Picture | Up to |
| --- | --- |
| Logo | 2 MB |
| Browser tab icon | 1 MB |
| Sign-in background | 8 MB |

> [!NOTE]
> Everyone who opens the page can see all of this before signing in, the announcement included. Keep it free of secrets.

**In a cluster,** replicas copy the look and the texts from the primary, but not the pictures.

**The footer** always shows ServerDash by Blacklink Enterprise, with its links and copyright line. It can't be changed in the settings.

---

[← All guides](README.md)
