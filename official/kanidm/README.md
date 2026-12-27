# Kanidm

A simple, secure identity management platform: one place for accounts and
groups, with passkeys (WebAuthn) as a first-class credential, OAuth2/OIDC single
sign-on for your web apps, RADIUS, and a read-only LDAP view for software that
only speaks LDAP. It has its own embedded database, so nothing else runs next to
it.

It is opinionated: HTTPS only, and no external SQL server. If you need SAML or a
fully customisable login flow, Keycloak or authentik are the better fit.

Source: **[github.com/kanidm/kanidm](https://github.com/kanidm/kanidm)**.

## What gets created

- One application (image `kanidm/server:1.12.4`), listening with HTTPS on 8443
- A `certs` job that runs before each release. It writes a self-signed
  certificate into the volume the first time, and does nothing once one exists
- One volume, `data` → `/data`: the database (`kanidm.db`), the certificate and
  its key
- A route for the **Domain** when it belongs to this workspace

## Before you install

Choose the **Domain** first, and attach it to the workspace. It is the WebAuthn
relying-party ID and the suffix of every account name (`alice@idm.example.com`).
**Changing it later invalidates passkeys and tokens.**

Use a dedicated subdomain such as `idm.example.com`, not a bare domain that other
applications share: an app on a sibling hostname could then set cookies for it.

The image is published for `amd64` only, so it does not run on ARM nodes.

## After install

Kanidm has two built-in accounts and sets no password for either:

| Account | Manages |
|---|---|
| `idm_admin` | People and groups |
| `admin` | Kanidm itself: OAuth2 clients, domain settings |

### 1. Get a password

The image has no shell, so the console terminal cannot open. Apply this Job to
the workspace instead, with `app` set to your application's name:

```yaml
apiVersion: miabi.io/v1
kind: Job
metadata:
  name: kanidm-recover-idm-admin
spec:
  app: kanidm
  command: ["/sbin/kanidmd", "recover-account", "idm_admin"]
  runPolicy: once
  timeoutSeconds: 120
```

The run's log ends with `new_password`. For the other account, use `admin` in the
command and another job name. Every run replaces the password, and the log keeps
it in clear text, so delete the job once you have signed in.

### 2. Create your own account

People are created with the `kanidm` command-line client, from any machine with
Docker:

```sh
docker run --rm -it -e KANIDM_URL=https://idm.example.com kanidm/tools:1.12.4 sh

kanidm login -D idm_admin
kanidm person create alice "Alice Doe" -D idm_admin
kanidm group add-members idm_admins alice -D idm_admin
kanidm person credential create-reset-token alice -D idm_admin
```

The last command prints a link where Alice enrols a passkey, or a password with a
second factor. She then signs in at `https://<domain>`. Keep the two built-in
accounts for emergencies.

## Data and backups

Everything is in the `data` volume; back it up. To have Kanidm write its own
scheduled backups there too, set `KANIDM_ONLINE_BACKUP_PATH` to an existing
directory in the volume, such as `/data`.

## Notes and limitations

- **The certificate behind the gateway is self-signed.** Browsers get your real
  certificate from the Miabi gateway, which does not verify the one behind it.
  The generated one is valid for five days, and Kanidm keeps working after it
  expires. To use your own, replace `/data/chain.pem` and `/data/key.pem` and
  redeploy; the job leaves existing files alone.
- **One replica, with a few seconds of downtime on each deploy.** The database
  takes an exclusive lock, so the old container stops before the new one starts.
- **LDAP is off**, as it is upstream. To enable the read-only LDAPS listener for
  apps in the workspace, set `KANIDM_LDAPBINDADDRESS=0.0.0.0:3636`. Clients check
  its certificate, so install your own first.
- **Client addresses.** Kanidm sees the gateway's address, not the visitor's.
  Trusting `X-Forwarded-For` needs a `server.toml` that lists the gateway's
  addresses.
- **Upgrade one minor version at a time** (1.12 to 1.13, not 1.12 to 1.14).
