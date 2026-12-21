# Excalidraw

A virtual whiteboard for sketching hand-drawn style diagrams, wireframes and
flowcharts, with shape libraries and export to PNG, SVG and `.excalidraw` files.

## What gets created

- One application (`excalidraw`, image `excalidraw/excalidraw`) on port 80. It
  serves the static web app with nginx and needs almost no memory.

## After install

Attach a domain and open it. No account is needed.

## Notes

- Drawings are saved in each visitor's browser (local storage), not on the
  server. Export a file to keep or share a drawing.
- Live collaboration and shareable links use excalidraw.com's own collaboration
  and storage servers, which this template does not run.
- Upstream publishes only a `latest` tag. Each template version pins the image
  digest it was published with, so installs don't change under you.

## Data and backups

Nothing is stored on the server, so there is nothing to back up.
