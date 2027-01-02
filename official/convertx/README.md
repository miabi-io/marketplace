# ConvertX

Convert files in the browser between more than a thousand formats: images, video,
audio, documents, e-books, 3D models and more. Files stay on your server.

## What gets created

- One application (`convertx`, image `ghcr.io/c4illin/convertx:v0.20.0`) on port 3000
- One volume, `data` → `/app/data`, with accounts, uploads and converted files
- A route for the **Public URL** when it's set and its domain belongs to this
  workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional. The address ConvertX is served on, e.g. `https://convert.example.com`. |
| **Session key** | Signs login sessions. Changing it signs everyone out. |
| **Open sign-up** | Lets visitors create accounts. Off by default. |

## After install

1. Open ConvertX over **HTTPS**. You can't sign in over plain HTTP.
2. Create your account **straight away**: the first visitor can always register. After
   that, sign-up is closed unless you turned it on.

To add people later, set `ACCOUNT_REGISTRATION` to `true`, redeploy, let them sign up,
then set it back. Only give accounts to people you trust.

## Notes

- The image is about 1.5 GB to download, since it includes every converter.
- Files are deleted after 24 hours. Set `AUTO_DELETE_EVERY_N_HOURS` to change this, or
  `0` to keep them.
- Converting video needs a lot of CPU. Set `MAX_CONVERT_PROCESS` to limit how many files
  are converted at once, and raise the memory limit for large files.

## Data and backups

Accounts and history are in the `data` volume. Converted files are temporary, so a
backup is optional.
