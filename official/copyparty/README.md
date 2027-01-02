# copyparty

A file server you use from the browser. Uploads resume after a lost connection, files of
any size work, and it has media playback, thumbnails, search and WebDAV.

## What gets created

- One application (`copyparty`, image `copyparty/ac:1.20.29`) on port 3923
- Two volumes: `files` → `/w` (your files) and `state` → `/cfg` (search index,
  thumbnails and sessions)
- One config, `config`, mounted at `/cfg/copyparty.conf`
- A route for the **Public URL** when it's set and its domain belongs to this
  workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional. The address copyparty is served on, e.g. `https://files.example.com`. |
| **Admin username / password** | The only account at first, with full access. |

## After install

Open copyparty and sign in. A generated password is in the application's
`COPYPARTY_ADMIN_PASSWORD` variable. To change it, edit the variable and redeploy.

Nothing is public. To add people or share a folder, edit `copyparty.conf` in the
template's `config` config in Miabi and redeploy. For example, this makes everything in
the `public` folder readable by anyone:

```yaml
[/public]
  /w/public
  accs:
    r: *
    rwmda: admin
```

The [copyparty documentation](https://github.com/9001/copyparty#accounts-and-volumes)
covers accounts and permissions.

### Connect as a network drive

Use `https://files.example.com/` as a WebDAV address, with your username and password.

## Notes

- After nine wrong passwords in an hour, that address is banned for a day.
- FTP, SFTP and SMB are off. They need extra ports on the node.

## Data and backups

Back up `files`. `state` can be rebuilt.
