# 2FAuth

A web app that stores your two-factor authentication accounts and generates their codes.
Add accounts by scanning or uploading a QR code, sort them into groups, and use them from
any browser.

## What gets created

- One application (`twofauth`, image `2fauth/2fauth:10.0.0`) on port 8000
- One volume, `data` → `/2fauth`, with the SQLite database, icons and keys
- A route for the **Public URL** when its domain belongs to this workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | The address 2FAuth is served on, e.g. `https://2fa.example.com`. Passkeys only work on this address. |
| **Encryption key** | Exactly 32 characters. Keep a copy: encrypted data can't be read without it. |

## After install

1. Open 2FAuth over **HTTPS** and register **straight away**: the first account is the
   administrator.
2. In the admin settings, turn on **Disable registration** unless other people need accounts.
3. In the same place, turn on **Protect sensitive data**. It's off by default, which
   leaves your 2FA secrets readable in the database.

## Notes

- **Keep another way into your accounts.** Save recovery codes somewhere else, so losing
  this app doesn't lock you out. Don't store the code that protects your Miabi login only
  here.
- Password resets by e-mail need a mail server. Set the `MAIL_*` variables from the
  [2FAuth documentation](https://docs.2fauth.app/getting-started/config/env-vars/).

## Data and backups

Back up the `data` volume **and** the encryption key, which is in the application's
`APP_KEY` variable. Store them in different places.
