# HTTPS and remote access

How to reach ServerDash from outside without putting your server at risk.

ServerDash speaks plain HTTP. Something in front of it has to add HTTPS. Pick one:

| Option | Good when |
| --- | --- |
| [Cloudflare Tunnel](#cloudflare-tunnel) | You don't want to open any ports, or you're behind a home router |
| [Caddy](#caddy) | You have a domain that points to the server, and want the least work |
| [nginx](#nginx) | You already run nginx |
| A VPN such as WireGuard or Tailscale | Only you and a few others need it |

> [!WARNING]
> Don't open port 9900 to the internet. ServerDash doesn't limit how often someone can guess a password, and a guessed admin password gives them the whole server.

The examples use `dash.example.com`. Replace it with your own name.

## First, tell ServerDash its name

```sh
sudo serverdash config set public-host dash.example.com
```

## Caddy

Caddy gets and renews the certificate by itself. In `/etc/caddy/Caddyfile`:

```
dash.example.com {
	reverse_proxy 127.0.0.1:9900
}
```

Then run `sudo systemctl reload caddy`.

## nginx

You need a certificate, for example from [Certbot](https://certbot.eff.org).

```nginx
map $http_upgrade $connection_upgrade {
    default upgrade;
    ''      close;
}

server {
    listen 443 ssl;
    server_name dash.example.com;

    ssl_certificate     /etc/letsencrypt/live/dash.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/dash.example.com/privkey.pem;

    # Background pictures can be up to 8 MB.
    client_max_body_size 10m;

    location / {
        proxy_pass http://127.0.0.1:9900;
        proxy_http_version 1.1;

        # Live logs and terminals use WebSockets.
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $connection_upgrade;
        proxy_read_timeout 1h;

        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

Put it in a file under `/etc/nginx/conf.d/`, check it with `sudo nginx -t`, then run `sudo systemctl reload nginx`.

If you use another proxy, it needs the same three things: pass WebSockets through, keep the `Host` header, and set `X-Forwarded-Proto` to `https`. That last one makes the browser send the sign-in cookie over HTTPS only.

## Cloudflare Tunnel

A tunnel connects out from your server, so no port has to be open.

1. In the Cloudflare Zero Trust dashboard, create a tunnel and install `cloudflared` on the server with the command it shows.
2. Add a public hostname, `dash.example.com`, with the service `http://localhost:9900`.

### Add Cloudflare Access

Access asks people to sign in before anything reaches your server. That's worth having in front of a dashboard like this one. Create a self-hosted Access application for `dash.example.com` and a policy with the people you want to let in.

ServerDash can then use that sign-in, so nobody has to sign in twice. See [Cloudflare Access](access.md#cloudflare-access).

Programs can't get through a sign-in page. If you use these features, add an Access application for the path with a **Bypass** policy:

| Path | Needed for | What protects it instead |
| --- | --- | --- |
| `/api/hooks/*` | [Webhooks](workflows.md#webhooks) from GitHub or CI | The secret token in the address |
| `/api/cluster/register` and `/api/cluster/heartbeat` | Other servers [joining and reporting to](clusters.md) this one | The join token, then a secret for each server |

Don't bypass anything else under `/api/`.

## Close the direct way in

With a proxy on the same server, only the proxy should reach port 9900.

**Native install:**

```sh
sudo serverdash config set LISTEN_ADDR 127.0.0.1:9900
```

**Container install:** add this to [`docker-compose.override.yml`](install.md#change-the-compose-file-safely), then run `sudo serverdash restart`. It needs Docker Compose 2.24.4 or newer.

```yaml
services:
  serverdash:
    ports: !override
      - "127.0.0.1:9900:9900"
```

A firewall alone may not be enough for a container: Docker opens published ports past `ufw` and `firewalld`.

To check, open `http://<your server>:9900` from another device. It shouldn't load.

## Show the right address in the audit log

Behind a proxy, the audit log shows the proxy's address until you say which proxies are yours.

**Native install,** with the proxy or tunnel on the same server:

```sh
sudo serverdash config set TRUSTED_PROXIES 127.0.0.1,::1
```

**Container install:** a proxy on the same server reaches the container through Docker's network, so use that network's address. Find it with:

```sh
docker network inspect serverdash_default -f '{{(index .IPAM.Config 0).Gateway}}'
```

The network is named after the install folder, so yours may differ. `docker network ls` lists them.

Only list proxies you control. Anyone else on the list could fake the address in the log.

## If it doesn't work

| What you see | What to do |
| --- | --- |
| "request blocked: it came from another website" | [Set the public host](#first-tell-serverdash-its-name) to the name in your address bar, and have the proxy keep the `Host` header |
| Pages load, but live logs and terminals don't | Pass WebSockets through. See the `Upgrade` lines in the [nginx](#nginx) example |
| Terminals close after a minute | Raise the proxy's read timeout |
| You sign in and land on the sign-in page again | The proxy says `https`, but you opened the page over `http`. Use the `https://` address |
| 502 or "bad gateway" | ServerDash isn't running, or the port is wrong. Check `serverdash status` |


---

[← All guides](README.md)
