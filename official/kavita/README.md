# Kavita

A fast reading server for books, manga and comics. Read in the browser on any
device, keep your place, and give family or friends their own accounts. Reads EPUB,
PDF, CBZ, CBR, CB7 and more.

## What gets created

- One application (`kavita`, image `jvmilazz0/kavita:0.9.2`) on port 5000
- Two volumes: `config` → `/kavita/config` (database, covers and settings) and
  `library` → `/library` (your files)
- A route for the **Public URL** when it's set and its domain belongs to this
  workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional. The address Kavita is served on, e.g. `https://read.example.com`. |

## After install

1. Open Kavita and create the admin account **straight away**, since whoever reaches
   the page first claims it.
2. Add your files to the `library` volume, which **starts empty**. Use one folder per
   kind and one per series, such as `Manga/Series name/Volume 1.cbz`. Upload them from
   the volume's page in Miabi, or with the CLI:

   ```bash
   miabi volumes cp "./Volume 1.cbz" "<library volume>:/Manga/Series name/Volume 1.cbz"
   ```

3. In Kavita's settings, add a library that points to a folder in `/library`.

Files should follow Kavita's
[naming guide](https://wiki.kavitareader.com/guides/scanner/), or series may be
grouped wrongly.

## Data and backups

Back up `config`. Back up `library` too, unless you keep the files elsewhere.
