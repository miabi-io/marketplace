# NetBird

A private network for your laptops, servers and phones, built on WireGuard.
Devices connect to each other directly when they can, and through a relay when
they can't. You decide who reaches what with access policies, from a web
dashboard with its own login.

Source: **[github.com/netbirdio/netbird](https://github.com/netbirdio/netbird)**.
The server and dashboard are licensed under AGPLv3, the clients under BSD-3-Clause.
This template is maintained by Miabi and is not affiliated with NetBird GmbH.

## What gets created

- **server** (image `netbirdio/netbird-server:0.86.1`): management, signal, relay,
  STUN and login in one process
- **dashboard** (image `netbirdio/dashboard:v2.104.0`)
- Three PostgreSQL databases: `main`, `events` and `idp` (login accounts)
- One volume, `data` → `/var/lib/netbird`: downloaded GeoIP files
- Eight routes on the **Domain** when it belongs to this workspace: seven paths go
  to the server, everything else to the dashboard

## Before you install

1. **Domain.** Add a dedicated hostname, such as `netbird.example.com`, to the
   workspace and point its DNS at your server. Devices store it when they
   connect, so changing it later means reconnecting each one.
2. **Gateway version.** Devices use gRPC, which needs Goma Gateway 1.2.8 or later.
   With an older one the dashboard works but devices can't connect.
3. **Gateway timeouts.** With the defaults, devices are disconnected about once a
   minute. A platform admin turns the timeouts off in `/etc/miabi/goma.yml`, then
   restarts the gateway:

   ```yaml
   gateway:
     timeouts:
       read: 0
       write: 0
   ```

   This applies to every site on the gateway.

## After install

### 1. Create the admin account

Open `https://<domain>/setup` **straight away**. Until the account exists, anyone
who can reach the page can create it.

### 2. Publish the STUN port

STUN helps devices find a direct path to each other. A template can't open a port
on the node, so add it yourself:

1. In the **server** application, add port `3478`, protocol UDP, published on host
   port `3478`.
2. Unless the workspace is privileged, a platform admin approves it under
   **Security Center → Host ports**.
3. Redeploy the server, and allow `3478/udp` in your firewall.

Without this step NetBird still works, but more traffic goes through the relay.

### 3. Connect a device

[Install NetBird](https://docs.netbird.io/get-started/install) on the device, then:

```sh
netbird up --management-url https://netbird.example.com
netbird status
```

## Data and backups

Back up the three databases. Keep a copy of the **Encryption key** input with
them: without it, a restored database can't be fully read. Never change it.

## Notes and limitations

- **One server at a time.** Each deploy takes NetBird offline for a few seconds.
  Direct connections between devices stay up; relayed ones reconnect.
- **The certificate behind the gateway is self-signed.** Clients get your real
  certificate from the Miabi gateway.
- **NetBird Proxy isn't included.** To publish services running on your devices,
  follow the [NetBird guide](https://docs.miabi.io/guides/netbird).
