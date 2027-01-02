# Actual Budget

A fast, private budgeting app built around envelope budgeting. It works offline in
the browser, syncs between devices, and can import transactions from files or
connected banks.

## What gets created

- One application (`actual-budget`, image `actualbudget/actual-server:27.1.0`) on
  port 5006
- One volume, `data` → `/data`, with the budgets and the server account
- A route for the **Public URL** when it's set and its domain belongs to this
  workspace

## Inputs

| Input | Notes |
|---|---|
| **Public URL** | Optional. The address Actual is served on, e.g. `https://budget.example.com`. |

## After install

1. Open Actual over **HTTPS**. Browsers block the features it needs on plain HTTP.
2. Choose the server password **straight away**: whoever opens the page first sets it.
3. Create a budget, or import one from YNAB or another Actual server.

For extra privacy, turn on end-to-end encryption in the budget's settings. The
server then can't read your data, and neither can anyone without the key.

## Data and backups

Everything is in the `data` volume. Actual can also export a budget as a zip file
from its settings.
