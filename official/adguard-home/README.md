# AdGuard Home

A DNS server that blocks ads, trackers and malicious domains for every device that
uses it, with per-client rules, parental controls and query statistics.

## What gets created

- One application (`adguard-home`, image `adguard/adguardhome:v1.0.3`) with its
  admin page on port 3000
- Two volumes: `conf` (settings, filters and the admin account) and `work`
  (query log and statistics)
- A route for the **Public URL** when it's set and its domain belongs to this
  workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional. The address of the admin page, e.g. `https://dns.example.com`. |
| **Admin username / password** | The account is created on the first start, so there is no open setup page. Changing these variables later has no effect. |
| **DNS over HTTPS on the public URL** | Answers encrypted DNS at `<Public URL>/dns-query`. Used on the first start only. |

## After install

Sign in with the admin account. A generated password is in the application's
`ADGUARD_PASSWORD` variable. Then choose how devices reach the DNS server.

### DNS over HTTPS

With the option on, set `https://dns.example.com/dns-query` as the DNS server in
your browser, Windows, or an Apple configuration profile. There is no port to open.

Anyone who knows the address can use it. To restrict it, add your networks or
client IDs under **Settings → DNS settings → Access settings**. A client ID goes at
the end of the address: `https://dns.example.com/dns-query/my-laptop`.

### Plain DNS on port 53

Routers and most devices need port 53 on the node. A template can't open it, so add
it yourself:

1. In the application, request two host port bindings: container port `53` to host
   port `53`, once for UDP and once for TCP.
2. Miabi allows host ports from 1024 by default. For port 53, the workspace must be
   privileged, or a platform admin lowers `MIABI_HOST_PORT_MIN`.
3. Unless the workspace is privileged, a platform admin approves the requests under
   **Security Center → Host ports**. Redeploy afterwards.

Two things to check on the node:

- **Port 53 may be taken.** On Ubuntu, `systemd-resolved` listens on it. Set
  `DNSStubListener=no` in `/etc/systemd/resolved.conf` and restart the service.
- **Keep it private.** Allow port 53 in the firewall only from your own networks. An
  open DNS server on the internet is quickly abused for attacks.

## Notes

- Keep the admin page on port 3000. Changing it in AdGuard Home breaks the route and
  the health check.
- The DHCP server needs direct access to the local network, so it doesn't work here.

## Data and backups

Back up `conf`. `work` holds only the query log and statistics.
