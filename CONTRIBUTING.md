# Contributing templates

The Miabi marketplace hosts **official** (curated) and **community**
(contributed) templates in one repo, separated by folder. Trust = which folder a
template came from, surfaced as a badge in the storefront and the Miabi console.

## Submit a template

Templates are submitted through an issue, not a pull request. You don't need to
clone the repo, lay out folders or regenerate the index.

1. Test the template in Miabi: open **Marketplace → Import**, paste your
   `template.yaml` and install it into a workspace.
2. Open a [**Submit a template**](https://github.com/miabi-io/marketplace/issues/new?template=submit-template.yml)
   issue. Paste the manifest, describe the application and link its upstream
   repository.
3. A bot validates the manifest, checks that every image resolves, pins the
   image digests and pushes the result to a `submission/issue-<n>` branch. It
   posts the result on the issue. If something fails, edit the issue and the bot
   runs again. Every edit rebuilds the branch.
4. A maintainer opens the pull request from that branch, reviews and merges it.
   Merging closes the issue.

Pull requests from forks that change `official/` or `community/` fail CI and
point to the issue form.

### Official or community

| Tier | When | Folder |
|---|---|---|
| Official | Adopted upstream project: 500+ GitHub stars, first release more than a year ago, a release in the last 12 months, not archived | `official/` |
| Community | Anything else, including upstreams that are not on GitHub | `community/` |

The bot reads these signals from the GitHub API and gives its reasoning on the
issue. A maintainer can override it by labelling the issue `tier:official` or
`tier:community`, which reruns the bot. A new version of an existing template
keeps its tier. Moving a template between tiers is a maintainer change.

### Verified publisher

If you maintain the upstream project, submit from the GitHub account that owns
its repository, or from one that is a **public** member of the owning
organisation. The bot then marks the template `verified` and says so on the pull
request, and the storefront and Miabi show a **Verified** badge once it is
merged. Membership must be public for the bot to see it.

### Updating image tags

For a new upstream release, open an
[**Update a template**](https://github.com/miabi-io/marketplace/issues/new?template=update-template.yml)
issue instead of pasting the manifest: name the template, list the new tags as
`app=tag` (or leave them empty for the newest tag within each image's major),
and describe what changed. A bot runs `bump`, which pins the digests, writes the
release notes and keeps the newest 5 versions, then pushes an
`update/issue-<n>` branch and posts the result on the issue. A maintainer opens
the pull request. A tag that does not exist, or is older than the
current one, is rejected. Tick **Breaking change** when installs need manual
steps; it also allows a new major image version, and the bot asks for the pull
request to be opened as a draft.

Something wrong with a template? Open a
[**Report a broken template**](https://github.com/miabi-io/marketplace/issues/new?template=report-template-bug.yml)
issue.

### Publishing a new version

For any change other than image tags, submit the full manifest again with a
higher `metadata.version`. Versions are
immutable, so the bot rejects a version that is already published or older than
the latest. The **Release notes** field becomes the version's `release.yaml`
notes. If the template's `metadata.yaml` names a different `maintainer`, the
pull request says so.

### What the bot writes

```
<tier>/<name>/
  metadata.yaml            # sourceRepo (upstream URL), maintainer (your GitHub login)
  README.md                # from "What it is"
  <version>/template.yaml  # the manifest as submitted
  <version>/release.yaml   # release date, notes and pinned image digests
```

- `<name>` is the manifest's `metadata.name`: lowercase `^[a-z0-9][a-z0-9-]*$`,
  unique across `official/` and `community/`.
- `metadata.version` is `MAJOR.MINOR.PATCH`.
- The manifest schema is in [`schema/template.schema.json`](schema/template.schema.json).
  Point your editor's YAML language server at it for inline validation.

The manifest's `metadata` block identifies the template:

```yaml
apiVersion: miabi.io/v1
kind: Template
metadata:
  name: my-app          # the handle: lowercase [a-z0-9-]
  displayName: My App   # free-text label shown in the storefront and Miabi console
  version: 1.0.0
```

A template may also declare **`configs`**: configuration files created and
mounted into its applications read-only, for software configured by a file
rather than by environment variables:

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
shipping one in the repo. A mount sets **exactly one** of `volume` or `config`;
`key` and `mode` are valid only with a `config`. Limits are 256 KB per file and
512 KB per config. The per-file cap is what matters, since Docker caps a config
object at 500 KB. An issue body holds at most 65,536 characters, which bounds a
submitted manifest.

A template may also declare **`jobs`**: a migration before each release, a
follow-up after it, or a scheduled task. Use one instead of a one-shot app or a
container running `crond`:

```yaml
jobs:
  - name: migrate               # lowercase [a-z0-9-], unique in the template
    app: web                    # an application of this template
    runPolicy: beforeRelease    # or onRelease, or `schedule: "0 3 * * *"` (UTC)
    command: ["bin/migrate"]    # not interpolated; pass values through env
    timeoutSeconds: 600         # required with beforeRelease
    backoffLimit: 3
```

A job runs in its app's image and with its app's variables unless it sets
`image` + `tag`, `env` or `inheritEnv: false`. Set `minMiabi: "1.10.40"`: older
servers skip the version. Let a job inherit database variables from its app
rather than repeating them, because an upgrade can't resolve `{{ .databases.* }}`
again. The [authoring guide](https://docs.miabi.io/docs/marketplace/creating-a-template#jobs)
lists every field.

- Maintainers can still push template changes on a branch in this repo; the
  issue-form rule applies to forks.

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

A job with its own image is addressed as `job/<name>`, here and in the
**Update a template** form: `--set job/migrate=1.4.0`.

It copies the latest version, retags the images (keeping comments and layout),
and writes a `release.yaml` with the date, the image changes as notes, and the
digest each tag resolves to. A template keeps its **newest 5 versions**: the
bump deletes older ones, except a version a kept one names in `requiresFrom`.
Installs still on a removed version upgrade normally. A weekly workflow opens one pull request per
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
jobImages:              # job name -> digest, for jobs that set their own image
  migrate: sha256:…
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

### Search keywords

`keywords` in `metadata.yaml` makes a template findable by words its listing does not
use: synonyms, use cases and the products it replaces.

```yaml
keywords: [dropbox, google drive, file sync]
```

List up to 12, in lowercase. Leave out words already in the name, tags or category, and
only name a product the app can really stand in for. Keywords are
not shown on the page. They rank below tags, so a direct match still comes first.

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

A job's image uses its `job/<name>` key.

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
| `make lint` / `make lint-strict` | Every manifest and `release.yaml` parses and cross-references hold; warns about a missing README or release info, and about jobs without `minMiabi`, retries or an inherited database variable (`--strict` fails on warnings). |
| `make check-images [ARGS=--strict]` | Every installable image still resolves in its registry; reports tags that moved off their pinned digest. |
| `make e2e T="<names>" ARGS=--upgrade` | Imports the templates into a live Miabi, installs (and upgrades from the previous version), waits for every app to run, then cleans up. |

CI runs all three on pull requests. The e2e job runs in the `e2e` environment,
so it waits for a maintainer's approval. It needs the `MIABI_E2E_URL`,
`MIABI_E2E_TOKEN` (an API key limited to the test workspace),
`MIABI_E2E_WORKSPACE` (a dedicated workspace ID) and `MIABI_E2E_DOMAIN`
secrets, and is skipped without them.
Set `DOCKERHUB_USERNAME`/`DOCKERHUB_TOKEN` to lift Docker Hub's anonymous rate
limit, and `BUMP_TOKEN` (a PAT or app token) so the weekly bump PRs trigger CI.
The issue workflows only push branches, so they need no extra token.

## Safety

Community manifests are untrusted input. The validator rejects host binds,
privileged flags, unknown fields, and malformed values. Keep templates minimal
and pin image tags.
