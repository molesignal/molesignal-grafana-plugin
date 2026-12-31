## Project knowledge

This repository contains a **Grafana plugin**: the MoleSignal datasource. You must read @./.config/AGENTS/instructions.md before doing changes.

## How the plugin is built

- `pkg/` is the Go backend: `models` (settings and the stored query model), `molesignal` (the client of MoleSignal's HTTP API), `frames` (answers to data frames) and `plugin` (queries, health check, editor lookups).
- `src/` is the frontend: `datasource.ts` (variables, ad hoc filters, Explore hooks), `components/` (editors), `queryText.ts` (edits of query text), `locales/` (en-US and zh-Hans).
- Every call to MoleSignal leaves from the backend with the datasource's token. The editor lookups in `pkg/plugin/resources.go` each read one thing: never add a route that forwards a request to MoleSignal as it came.
- The query model (`pkg/models/query.go`, `src/types.ts`) is stored in dashboards and alert rules: add fields, never rename or remove one.

## Rules

- A production file holds at most 500 lines, not counting blank lines and tests. Split by responsibility, not by line count.
- Names follow MoleSignal: fields as the stream names them (`service.name`), "intake" for receiving data, no "ensure" in names.
- Every string a person reads goes through `t()` or `<Trans>`; run `npm run i18n-extract` and translate `src/locales/zh-Hans/` in the same change.
- Run `npm run typecheck`, `npm run lint`, `npm run test:ci` and `go test ./pkg/...` before handing a change over.
