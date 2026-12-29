# Miabi Marketplace

One-click app and database templates for [Miabi](https://github.com/miabi-io/miabi).
Browse them at **[marketplace.miabi.io](https://marketplace.miabi.io)**.

<p align="center">
  <img src="docs/images/storefront.png" alt="Miabi Marketplace storefront with search, categories and template cards" width="100%">
</p>

## Use it

In Miabi, open **Marketplace**, pick a template and click **Install**. Miabi syncs
the catalog from `https://marketplace.miabi.io` by default, so there is nothing to
configure.

<p align="center">
  <img src="docs/images/miabi-marketplace.png" alt="Marketplace page in the Miabi console" width="100%">
</p>

To use a fork or an internal mirror, set `MIABI_MARKETPLACE_URL` on your Miabi
server. For an air-gapped install, set `MIABI_MARKETPLACE_ENABLED=false`: Miabi then
offers only its built-in templates.

## Contribute a template

1. Test it: import your `template.yaml` in Miabi (**Marketplace → Import**) and install it.
2. Open a [**Submit a template**](https://github.com/miabi-io/marketplace/issues/new?template=submit-template.yml)
   issue and paste the manifest. A bot validates it and prepares the pull request.

To move a template to a newer image, open an
[**Update a template**](https://github.com/miabi-io/marketplace/issues/new?template=update-template.yml)
issue. [CONTRIBUTING.md](CONTRIBUTING.md) covers the manifest format, versioning and
review rules.

## Develop

Git is the catalog: templates live in this repository and are embedded in the
service, a Go API with a Vue storefront.

| Path | Contents |
|------|----------|
| `official/`, `community/` | Templates, as `<name>/<version>/template.yaml` |
| `schema/` | JSON Schema for the manifest |
| `cmd/`, `internal/`, `manifest/` | API server and catalog tools |
| `web/` | Storefront |
| `export.json`, `registry/` | Generated files; don't edit them by hand |

```sh
make build-ui   # build the storefront
make run        # serve on http://localhost:8088
make generate   # refresh the generated files after changing a template
make check      # vet, test and lint
make help       # every other target
```

The API reference is at [`/docs`](https://marketplace.miabi.io/docs). For
configuration, install counts and how syncing works, see
[docs/service.md](docs/service.md).

## License

[Apache 2.0](LICENSE)
