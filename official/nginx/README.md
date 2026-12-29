# Nginx

A lightweight, high-performance web server for serving static sites and assets.

This official template deploys a single Nginx container exposing port 80 over
HTTP. Attach a domain in Miabi to get automatic TLS via Goma Gateway.

## What gets created

- One application (`nginx`, image `nginx:1.30-alpine`)
- One volume, `html` → `/usr/share/nginx/html`, holding the site's files

## After install

The `html` volume starts with the default Nginx welcome page. Replace
`index.html` and add your own files to publish your site; Nginx serves changes
without a restart.

## Notes

- To ship the site inside your own image instead, detach the `html` volume.
  Otherwise the volume hides the files of every later image.
- The `1.30-alpine` tag follows Nginx's stable 1.30 releases. Each template
  version pins the image digest it was published with.

## Data and backups

The site lives in the `html` volume. Back it up unless you can publish it again
from source.
