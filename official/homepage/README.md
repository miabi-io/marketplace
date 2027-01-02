# Homepage

A start page for your services, with live widgets for more than a hundred apps and a
login. Give it a read-only Miabi API key and it shows your workspace at a glance: app
status, recent deployments, traffic, usage against the plan, databases and volumes.

## What gets created

- One application (`homepage`, image `ghcr.io/gethomepage/homepage:v2.11.1`) on
  port 3000
- One config, `dashboard`, with the page's YAML files, styles and background
- One volume, `config` → `/app/config`, for logs and Homepage's other default files
- A route for the **Domain** when it belongs to this workspace

## Inputs

| Input | Notes |
|---|---|
| **Domain** | The hostname Homepage is served on, over HTTPS. It refuses requests for any other name. |
| **Password** | Sign-in for the dashboard. There is no username. |
| **Session key** | Signs login sessions. Changing it signs everyone out. |
| **Miabi API key** | Optional. A secret holding a read-only key. Adds the workspace dashboard. |
| **Miabi console URL** | Needed with the API key, e.g. `https://miabi.example.com`. |

## Show your Miabi workspace

Before you install:

1. Open **Developers → API Keys** and create a key with **Workspace access** set to
   this workspace and only the **Read** scope.
2. Save it as a secret in the same workspace, then choose that secret as the **Miabi
   API key**.

The dashboard always shows the workspace it's installed in. The key can't change
anything. When you replace the secret's value, Miabi redeploys Homepage with it.

Leave the key blank for a small starter page with an example tile.

More looks, including a light and a high-contrast one, are in
[miabi-homepage](https://github.com/miabi-io/miabi-homepage#looks), where this
dashboard comes from.

## After install

Open the domain and sign in. A generated password is in the application's
`HOMEPAGE_AUTH_PASSWORD` variable.

To add services, widgets or bookmarks, edit the files in the template's `dashboard`
config in Miabi and redeploy. See the
[Homepage documentation](https://gethomepage.dev/configs/). Put tokens in secret
variables named `HOMEPAGE_VAR_…` and refer to them as `{{HOMEPAGE_VAR_…}}`.

## Notes

- Homepage doesn't limit password attempts. Keep the generated password, or add a
  rate limit middleware to the route.
- To sign in with your identity provider, set the `HOMEPAGE_OIDC_*` variables. They
  replace the password.
- To change the domain later, update both `HOMEPAGE_ALLOWED_HOSTS` and
  `HOMEPAGE_EXTERNAL_URL`.
- The Docker integration needs the Docker socket, which isn't available here.

## Data and backups

The page itself is in the `dashboard` config. The volume holds only logs and default
files.
