# Contributing templates

The Miabi marketplace hosts **official** (curated) and **community**
(contributed) templates in one repo, separated by folder. Trust = which folder a
template came from, surfaced as a badge in the storefront and the Miabi console.

## Add a community template

You can develop and test a template entirely in the Miabi console first —
**Marketplace → Import**, paste your `template.yaml`, and install it into a
workspace — before adding it here (see the tip under step 2).

1. Create the directory layout under `community/<name>/`:

   ```
   community/<name>/
     metadata.yaml          # optional storefront enrichment (featured, screenshots, sourceRepo)
     README.md              # optional long description, shown on the detail page
     <version>/template.yaml  # the install manifest (apiVersion: miabi.io/v1)
     <version>/release.yaml   # optional release notes, upgrade rules and image digests
   ```

   - `<name>` is the template **handle**: lowercase `^[a-z0-9][a-z0-9-]*$`,
     **unique across both `official/` and `community/`** (CI enforces this), and it
     must equal the manifest's `metadata.name`.
   - One `template.yaml` per version directory; a version is immutable once merged.
   - The manifest schema is documented in [`schema/template.schema.json`](schema/template.schema.json).
     Point your editor's YAML language server at it for inline validation.

   The manifest's `metadata` block identifies the template:

   ```yaml
   apiVersion: miabi.io/v1
   kind: Template
   metadata:
     name: my-app          # the handle — lowercase [a-z0-9-], equals the directory name
     displayName: My App   # free-text label shown in the storefront and Miabi console
     version: 1.0.0        # immutable per version directory
   ```

   A template may also declare **`configs`** — configuration files created and
   mounted into its applications read-only, for software that is configured by a
   file rather than by environment variables:

   ```yaml
   configs:
     - name: provisioning          # lowercase [a-z0-9-], unique in the template
       mode: "0644"                # default octal mode (0644 when omitted)
       sensitive: true             # content carries credentials
       delimiters: ["<<", ">>"]    # render on these, so the file's own {{ }} survives
       files:
         datasources/ds.yml: |     # keys are relative paths — no leading /, no ..
           apiVersion: 1
           datasources:
             - name: Metrics
               url: << .databases.db.host >>:<< .databases.db.port >>

   applications:
     - name: grafana
       image: grafana/grafana
       mounts:
         - config: provisioning    # every file, under a directory
           path: /etc/grafana/provisioning
         - config: provisioning    # or one file at an exact path
           key: datasources/ds.yml
           path: /etc/grafana/provisioning/datasources/ds.yml
           mode: "0444"
   ```

   File contents interpolate with the same context as `env` (`{{ .inputs.* }}`,
   `{{ .databases.* }}`), so a config can carry a rendered password instead of
   shipping one in the repo. A mount sets **exactly one** of `volume` or
   `config`; `key` and `mode` are valid only with a `config`. Limits are 256 KB
   per file and 512 KB per config — the per-file cap is what matters, since
   Docker caps a config object at 500 KB.

2. Validate locally before opening a PR:

   ```sh
   make lint                                            # parse + validate every template, verify digests
   make generate                                        # regenerate export.json + registry/index.json
   git diff --exit-code export.json registry/index.json # must be clean (CI runs this)
   ```

   > **Tip — try it in Miabi first.** Beyond the linter, you can test the
   > template end to end: in the Miabi console open **Marketplace → Import**,
   > paste your `template.yaml`, then install it into a workspace. Installing it
   > for real is the surest way to confirm it deploys and runs as intended before
   > you open a PR.

3. Open a PR. CI re-runs the validator and the index drift check. A maintainer
   reviews and merges; merging to `main` redeploys the service, so your template
   is live immediately and Miabi installs pick it up on the next sync.

## Official templates

Changes under `official/` require core-maintainer review (enforced by
`CODEOWNERS` + branch protection). Official is the source of truth that Miabi
vendors into its binary as the offline floor. Promoting a community template to
official is a maintainer-reviewed folder move within this repo.

## Releasing a new version

A version directory is immutable once merged, so an update is always a new
directory. `make bump` creates it for you:

```sh
make outdated                                           # what has newer upstream tags
make bump T=grafana                                     # newest tag within the pinned major
make bump T=grafana ARGS=--major                        # cross a major (marked breaking)
make bump T=posta ARGS="--set server=0.19.0,worker=0.19.0"
make generate
```

It copies the latest version, retags the images (keeping comments and layout),
and writes a `release.yaml` with the date, the image changes as notes, and the
digest each tag resolves to. A weekly workflow opens one pull request per
template that has an update; major upgrades come as draft PRs, opened from a
manual run of that workflow.

### release.yaml

```yaml
released: "2026-11-08"
notes: |                # Markdown, shown in Miabi's upgrade preview and the storefront changelog
  Moves to Nextcloud 35. Back up the data volume first.
breaking: true          # the upgrade needs the operator's attention
requiresFrom: 1.4.0     # installs older than this must upgrade to 1.4.0 first
deprecated: false       # hide this version from new installs
images:                 # app name -> digest the tag resolved to when published
  nextcloud: sha256:…
```

Before merging a major bump, read the upstream upgrade notes and replace the
placeholder in `notes` with the steps an operator needs. Set `requiresFrom` when
installs can't skip versions (Nextcloud majors, GitLab upgrade stops).

`release.yaml` sits beside `template.yaml`, not inside it, because Miabi parses
manifests with unknown fields rejected: a new manifest field would break every
older Miabi's sync, while the bundle's extra JSON is simply ignored by it.

Miabi installs the pinned digest, so an install gets exactly the published
image even if upstream later moves the tag. `make lock T=<name>` backfills dates
and digests for a template's latest version.

### Holding an image back

When an update is deliberately skipped, record why in `metadata.yaml` so the
weekly job stops proposing it:

```yaml
updates:
  meilisearch:
    hold: Pinned to the version Linkwarden's upstream compose ships.
  wordpress:
    match: '^\d+\.\d+-php8\.3-apache$'   # only tags on this PHP line
```

### Deprecating a template

```yaml
# metadata.yaml
deprecated: true
deprecationNote: Upstream no longer publishes public images.
replacedBy: other-template   # optional
```

A deprecated template leaves the storefront and Miabi's browse tabs, and Miabi
refuses new installs; existing installs keep running and can still upgrade.

## Checks

| Command | What it checks |
|---|---|
| `make lint` / `make lint-strict` | Every manifest and `release.yaml` parses and cross-references hold; warns about a missing README or release info (`--strict` fails on warnings). |
| `make check-images [ARGS=--strict]` | Every installable image still resolves in its registry; reports tags that moved off their pinned digest. |
| `make e2e T="<names>" ARGS=--upgrade` | Imports the templates into a live Miabi, installs (and upgrades from the previous version), waits for every app to run, then cleans up. |

CI runs all three on pull requests. The e2e job needs the `MIABI_E2E_URL`,
`MIABI_E2E_TOKEN` (an account API token), `MIABI_E2E_WORKSPACE` (a dedicated
workspace ID) and `MIABI_E2E_DOMAIN` secrets, and is skipped without them.
Set `DOCKERHUB_USERNAME`/`DOCKERHUB_TOKEN` to lift Docker Hub's anonymous rate
limit, and `BUMP_TOKEN` (a PAT or app token) so bump PRs trigger CI.

## Safety

Community manifests are untrusted input. The validator rejects host binds,
privileged flags, unknown fields, and malformed values. Keep templates minimal
and pin image tags.
