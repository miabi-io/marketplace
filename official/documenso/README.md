# Documenso

Open-source document signing: upload a PDF, place signature and form fields,
send it to recipients, and get back a sealed PDF with an audit log. A
self-hosted alternative to DocuSign.

## What gets created

- One application (`documenso`, image `documenso/documenso:v2.23.1`) on port
  3000. It migrates its database on start.
- A PostgreSQL 17 database (`db`) for accounts, documents and uploaded PDFs
- One volume, `home`, holding the signing certificate
- A route for the **Public URL** when its domain belongs to this workspace

On first start the app creates a self-signed signing certificate in the `home`
volume. Signed PDFs are sealed with it, but PDF readers show the signer as
unverified. To use a certificate from a trusted authority, replace
`/home/nodejs/cert.p12` and set the **Signing certificate passphrase** to its
passphrase.

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | The address Documenso is served on, e.g. `https://sign.example.com`. Signing links in e-mails point here. |
| **Session secret, encryption keys** | Leave blank to auto-generate. Never change the encryption keys once set. |
| **Signing certificate passphrase** | Leave blank to auto-generate. Protects the generated certificate. |
| **Disable sign-ups** | Turn on once your own account exists. |
| **SMTP host, port, username, password, sender** | Required: signing requests and account verification are sent by e-mail. Turn on **Implicit TLS** for port 465. |

## After install

Open the Public URL, sign up and verify your e-mail address. Then upload a PDF,
add recipients and fields, and send it.

## Data and backups

Accounts, documents and the uploaded PDFs live in the PostgreSQL database. Back
it up from the database's page in Miabi, and keep a copy of the `home` volume so
the signing certificate survives a rebuild.
