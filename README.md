# MoleSignal datasource for Grafana

Query [MoleSignal](https://github.com/molesignal/molesignal) from Grafana: metrics with PromQL, logs and traces with MoleSignal's field query, and any stream with SQL. Dashboards, Explore and Grafana alerting all work, and the jumps MoleSignal makes between signals come along: a log line opens its trace, an exemplar opens its trace, and every result opens in MoleSignal.

[简体中文](https://github.com/molesignal/molesignal-grafana-plugin/blob/main/README.zh-CN.md)

## Requirements

- Grafana 12.3 or later, including 13.x.
- A MoleSignal build that takes the PromQL `step` and the field query `expression` parameters (from 2026-10-28 on). **Save & test** refuses an older MoleSignal, which would ignore field queries and answer logs and traces unfiltered.
- A token of a MoleSignal service account with the **Viewer** role. The datasource uses `streams.read`, `streams.query`, `logs.read`, `traces.read`, and `metrics.read`; `dashboards.read` and `dashboards.annotations.read` for annotations and variables; `apm.deployments.read` for deployment annotations; and `alerts.incidents.read` for incident annotations.

## Install

Download `molesignal-datasource-<version>.zip` from the [releases](https://github.com/molesignal/molesignal-grafana-plugin/releases) and unpack it into Grafana's plugin directory, or install it with the CLI:

```bash
grafana cli --pluginUrl https://github.com/molesignal/molesignal-grafana-plugin/releases/download/v0.1.0/molesignal-datasource-0.1.0.zip plugins install molesignal-datasource
```

Until the plugin is signed, allow Grafana to load it in `grafana.ini` and restart Grafana:

```ini
[plugins]
allow_loading_unsigned_plugins = molesignal-datasource
```

## Configure

1. In MoleSignal, open **Identity & Access → Service accounts** and select **Create service account**. Name it `grafana`, give it the **Viewer** role, select **Create account and token**, and copy the token, which expires in 365 days. To keep Grafana to reading, issue the account a token under **Identity & Access → API tokens → Issue service account token** with the **Read-only observer** policy as its scope.
2. In Grafana, add a **MoleSignal** datasource. Enter the address of MoleSignal, such as `https://molesignal.example.com`, and paste the token.
3. Click **Save & test**. The check reads MoleSignal's version, confirms the token may read and query streams, counts the streams, and checks that MoleSignal reads field queries.

The token stays encrypted on the Grafana server: the plugin's backend calls MoleSignal, browsers never do. One datasource reads one MoleSignal organization, the one the token belongs to. Every Grafana user of the datasource sees what the token sees; restrict who may use it with Grafana's datasource permissions, or give each team its own datasource and token.

| Setting | Default | Notes |
|---|---|---|
| URL | | MoleSignal's external address, without `/api/v1`. |
| API token | | Kept in Grafana's secure settings. |
| TLS | | Skip verification, or trust a CA certificate in PEM. |
| Logs stream | | The stream a new logs query starts on, and ad hoc filters read. |
| Log fields | `message`, `level`, `trace_id` | The fields holding the line, its level and its trace. |
| Scrape interval | `15s` | `$__rate_interval` is at least four of them. |
| Federated clusters | this cluster | Clusters every SQL and PromQL query reaches. |
| MoleSignal web address | the URL | Where "Open in MoleSignal" links lead. |
| Timeout | 60 s | One request to MoleSignal. |
| Queries at once | 10 | The queries of one request run together. |

Grafana Cloud reaches a MoleSignal in a private network through [Private data source connect](https://grafana.com/docs/grafana-cloud/connect-externally-hosted/private-data-source-connect/).

## Query

| Query type | Reads | Draws |
|---|---|---|
| PromQL | Metrics, as a range query at the panel's interval or an instant query | Time series, a table, exemplars |
| SQL | Any stream, planned against the stream after `FROM` | A table, time series or log lines |
| Logs | The newest records of a logs stream a field query matches | Log lines |
| Trace | One trace by its ID | The trace view |
| Trace search | The traces a field query matches | A table that opens each trace |
| RED | Rate, errors or duration of the requests a field query matches, per value of a field when asked | Time series |
| Service graph | The calls between services | A node graph |

The field query is the one of MoleSignal's Logs and Traces pages:

```text
level = 'error' AND (service.name = 'checkout' OR timeout)
```

`AND` binds tighter than `OR`, brackets group, and the comparisons are `=`, `!=`, `>`, `>=`, `<`, `<=`, `contains`, and for traces `field in ('a', 'b')`. Logs also take `MATCH(field, 'text')` and `MATCH_TEXT(field, 'words')`. A bare word or a quoted phrase is text to find. MoleSignal reads the text, so a query means in Grafana what it means on MoleSignal's pages.

SQL takes these macros, written from the panel's window:

| Macro | Becomes |
|---|---|
| `$__timeFilter(_timestamp)` | `_timestamp >= <from> AND _timestamp < <to>` |
| `$__timeGroup(_timestamp, $__interval)` | `date_bin(INTERVAL '<interval>', _timestamp)` |
| `$__timeFrom()`, `$__timeTo()` | The window's ends as timestamps |

`$__interval`, `$__rate_interval` and `$__range` work in PromQL and SQL, alert rules included.

### Explore

- A logs query draws the log volume, opens a line's context, and filters for or out a value from a line's details.
- A log line's trace ID opens the trace beside it.
- PromQL exemplars open their traces.
- Every result has an **Open in MoleSignal** link with the same query and window.

### Variables, filters, annotations

- Template variables list streams, the fields of a stream, the commonest values of a field, metrics, the values of a metric's label, or the first column of a SQL statement.
- Ad hoc filters narrow PromQL as label matchers and field queries as `AND` conditions.
- Annotations mark MoleSignal's annotations, deployments or incidents.

### Alerting

Grafana alert rules run PromQL and SQL queries through the plugin's backend. MoleSignal's own alerting (real-time rules, incidents, on-call and escalation) goes further; an alert raised in Grafana can still reach MoleSignal as an external alert source.

### Dashboards

The datasource's **Dashboards** tab imports **MoleSignal · Services** (requests, errors and duration of every service, the service graph, the slowest traces) and **MoleSignal · Logs** (the volume and the newest errors of a logs stream).

## Limits

- Logs answer up to 5,000 records per query; a trace search up to 5,000 traces; a PromQL series up to 11,000 steps.
- MoleSignal implements a subset of PromQL; an unsupported function is refused with its name.
- Grafana's Logs, Traces and Metrics Drilldown apps read Loki, Tempo and Prometheus only.
- Log volume and log context use Explore APIs Grafana does not promise to external plugins; they are tested on each supported Grafana version.

## Develop

Requirements: Node.js 24 (`.nvmrc`), Go as in `go.mod`, and Docker for the development Grafana.

```bash
npm install
```

```bash
npm run dev
```

```bash
go run github.com/magefile/mage@v1.15.0 -v buildAll
```

```bash
MOLESIGNAL_URL=http://host.docker.internal:5080 MOLESIGNAL_TOKEN=mspat-... docker compose up --build
```

Grafana then runs on <http://localhost:3000> with the datasource provisioned from those variables.

| Check | Command |
|---|---|
| Frontend types | `npm run typecheck` |
| Lint | `npm run lint` |
| Frontend tests | `npm run test:ci` |
| Backend tests | `go test ./pkg/...` |
| End-to-end | `npm run e2e` (the specs that need MoleSignal run when `MOLESIGNAL_TOKEN` is set) |
| Translations | `npm run i18n-extract`, then translate `src/locales/zh-Hans/` |

A `v*` tag builds, signs and publishes a release. Signing needs the `GRAFANA_ACCESS_POLICY_TOKEN` secret, an access policy token with the `plugins:write` scope from the Grafana Cloud organization `molesignal`.

## License

Apache License 2.0.
