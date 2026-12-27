# Customization

Branding, themes, dashboards and personal preferences.

Admins set what everyone gets, on three pages under **Admin**:

- **Branding**: app name and the text above it, logo (with another one for light themes if you like), browser tab icon, the sign-in page's message, background picture and help link, and an announcement for the top of every page
- **Default look**: theme, accent color, font, spacing, corners and background
- **Dashboard**: refresh interval, warning levels, and which widgets appear, in what order and width

The dashboard uses a sticky, grouped navigation bar that stays usable on narrow screens.

Every signed-in user can pick their own look and dashboard under **Preferences** (or by clicking their name). It's saved to their account, so it's the same on every device, and it changes nobody else's view. No special permission is needed. Whatever someone hasn't changed keeps following the server's defaults, and each setting has a **Use server default** button to go back.

There are 20 built-in themes, dark and light. Some come with an accent color, which is used until you pick your own. **Match device** switches between Dark and Light along with each person's phone or computer.

## Custom themes

**Make your own** (under **Preferences → Look**) starts a new theme from the one that's selected. Four colors are enough: page, cards, text and accent. ServerDash works out the rest, and **More colors** lets you set those too. It warns you when text would be hard to read.

Themes you make under Preferences are only for you. Themes an admin makes under **Admin → Default look** are offered to everyone, and one of them can be the default. Each place holds up to 30. If a shared theme is deleted, whoever used it goes back to the server's default.

To pass a theme on, open it and choose **Copy to share** or **Download**; the other person uses **Import**. A theme is a small JSON file with a name and hex colors, and nothing else in it is read.

Everything under **Branding** is visible before signing in, the announcement included, so keep it free of secrets. In a cluster, replicas copy the text but not the pictures.

The refresh interval accepts fractions as small as `0.1` seconds, but below 2 seconds every open dashboard keeps the server's CPU busy. Unknown plugin widget IDs left in an old layout are ignored instead of breaking the dashboard, so a removed or renamed plugin doesn't lock you out.

The footer is deliberately excluded from customization. It always shows ServerDash by Blacklink Enterprise, the Blacklink wordmark, the Enterprise badge, the default support links, and the current-year copyright line. Settings that try to change or hide it are ignored.

Each dashboard widget is full, half, or a third of the page wide. On screens 1600 pixels or wider, half-width widgets shrink to a third, so the dashboard gets a third column. Gauges and bars are green while healthy, amber past the warning threshold, and red past the critical one, whatever your accent color is.

When a container fails its health check, click it in the health banner to open its logs.

---

[← Back to the README](../README.md)
