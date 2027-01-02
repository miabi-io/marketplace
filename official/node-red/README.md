# Node-RED

A browser-based editor for connecting devices, APIs and online services. Build flows
by wiring nodes together, and add more from thousands of community packages.

## What gets created

- One application (`node-red`, image `nodered/node-red:5.0.12`) on port 1880
- One volume, `data` → `/data`, with flows, credentials and installed nodes
- One config, `settings`, mounted at `/config/settings.js`
- A route for the **Public URL** when it's set and its domain belongs to this
  workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional. The address Node-RED is served on, e.g. `https://flows.example.com`. |
| **Editor username / password** | Sign-in for the editor and its API. |
| **Credential key** | Encrypts the credentials saved in flows. Keep a copy: without it they can't be read. |

## After install

Open Node-RED and sign in. A generated password is in the application's
`NODERED_ADMIN_PASSWORD` variable. To change it, edit the variable and redeploy.

Install more nodes from **Manage palette** in the editor. They are kept in the
`data` volume.

To change other settings, edit `settings.js` in the template's `settings` config in
Miabi and redeploy. See the
[settings reference](https://nodered.org/docs/user-guide/runtime/configuration).

## Notes

- **Pages and APIs made with "http in" nodes are public.** The login covers only the
  editor. Check credentials in the flow, set `httpNodeAuth` in `settings.js`, or put
  a middleware on the route.
- Anyone who can sign in can run code in the container, so use a strong password.
- Nodes that need hardware, such as GPIO or USB serial, don't work here.

## Data and backups

Back up the `data` volume and the credential key together.
