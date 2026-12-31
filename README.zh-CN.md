# MoleSignal 的 Grafana 数据源

在 Grafana 中查询 [MoleSignal](https://github.com/molesignal/molesignal)：用 PromQL 查指标，用 MoleSignal 的字段查询查日志和链路，用 SQL 查任意数据流。仪表盘、Explore 和 Grafana 告警都能用，MoleSignal 在信号之间的跳转也一并带进来：日志行可以打开它的链路，exemplar 可以打开它的链路，每个结果都带 **Open in MoleSignal** 链接。

[English](https://github.com/molesignal/molesignal-grafana-plugin/blob/main/README.md)

## 前提

- Grafana 12.3 或更高版本，包括 13.x。
- 能接收 PromQL `step` 和字段查询 `expression` 参数的 MoleSignal（2026-10-28 及以后的构建）。更早的 MoleSignal 会忽略字段查询、不加过滤地返回日志和链路，**Save & test** 会拒绝这样的实例。
- 一个 **Viewer** 角色的 MoleSignal 服务账号的 Token。数据源用到 `streams.read`、`streams.query`、`logs.read`、`traces.read` 和 `metrics.read`，注解和变量用到 `dashboards.read` 和 `dashboards.annotations.read`，发布注解用到 `apm.deployments.read`，事件注解用到 `alerts.incidents.read`。

## 安装

从 [Releases](https://github.com/molesignal/molesignal-grafana-plugin/releases) 下载 `molesignal-datasource-<版本>.zip`，解压到 Grafana 的插件目录，或者用命令行安装：

```bash
grafana cli --pluginUrl https://github.com/molesignal/molesignal-grafana-plugin/releases/download/v0.1.0/molesignal-datasource-0.1.0.zip plugins install molesignal-datasource
```

插件签名之前，需要在 `grafana.ini` 中允许 Grafana 加载它，然后重启 Grafana：

```ini
[plugins]
allow_loading_unsigned_plugins = molesignal-datasource
```

## 配置

1. 在 MoleSignal 打开 **身份与访问 → 服务账号**，点击 **创建服务账号**。名称填 `grafana`，角色选 **Viewer**，点击 **创建账号和 Token**，复制 Token；它 365 天后过期。若要让 Grafana 只能读取，在 **身份与访问 → API tokens** 点击 **为服务账号签发 Token**，权限范围选 **只读观察者** 策略。
2. 在 Grafana 添加 **MoleSignal** 数据源，填写 MoleSignal 的地址（例如 `https://molesignal.example.com`），粘贴 Token。
3. 点击 **Save & test**。检查会读取 MoleSignal 的版本，确认 Token 能读取和查询数据流，统计数据流数量，并确认 MoleSignal 能读懂字段查询。

Token 加密保存在 Grafana 服务端：插件的后端调用 MoleSignal，浏览器从不直接访问。一个数据源读取一个 MoleSignal 组织，也就是 Token 所属的组织。使用这个数据源的每个 Grafana 用户看到的都是 Token 能看到的数据；可以用 Grafana 的数据源权限限制谁能使用它，或者为每个团队配置各自的数据源和 Token。

| 设置 | 默认值 | 说明 |
|---|---|---|
| URL | | MoleSignal 的对外地址，不含 `/api/v1`。 |
| API Token | | 保存在 Grafana 的加密设置中。 |
| TLS | | 跳过证书校验，或信任一个 PEM 格式的 CA 证书。 |
| 日志数据流 | | 新建日志查询默认使用的数据流，临时过滤也从它读取字段。 |
| 日志字段 | `message`、`level`、`trace_id` | 保存日志正文、级别和链路 ID 的字段。 |
| 采集间隔 | `15s` | `$__rate_interval` 至少是它的 4 倍。 |
| 联邦集群 | 本集群 | 每个 SQL 和 PromQL 查询都会查询的集群。 |
| MoleSignal 网页地址 | URL | **Open in MoleSignal** 链接指向的地址。 |
| 超时 | 60 秒 | 一次请求 MoleSignal 的超时。 |
| 同时执行的查询数 | 10 | 一次请求中的查询并发执行。 |

Grafana Cloud 可以通过 [Private data source connect](https://grafana.com/docs/grafana-cloud/connect-externally-hosted/private-data-source-connect/) 访问内网中的 MoleSignal。

## 查询

| 查询类型 | 读取 | 展示 |
|---|---|---|
| PromQL | 指标：按面板的间隔做 range 查询，或做 instant 查询 | 时间序列、表格、exemplar |
| SQL | 任意数据流，按 `FROM` 后面的数据流规划 | 表格、时间序列或日志行 |
| 日志 | 日志数据流中字段查询匹配的最新记录 | 日志行 |
| 链路 | 按 ID 读取一条链路 | 链路视图 |
| 链路搜索 | 字段查询匹配的链路 | 可以打开每条链路的表格 |
| RED | 字段查询匹配的请求的速率、错误或耗时，可以按某个字段的取值拆分 | 时间序列 |
| 服务拓扑 | 服务之间的调用 | 节点图 |

字段查询就是 MoleSignal 日志页和链路页的查询：

```text
level = 'error' AND (service.name = 'checkout' OR timeout)
```

`AND` 优先于 `OR`，括号用于分组，比较运算有 `=`、`!=`、`>`、`>=`、`<`、`<=`、`contains`，链路还支持 `field in ('a', 'b')`。日志另外支持 `MATCH(field, 'text')` 和 `MATCH_TEXT(field, 'words')`。单独的词或引号中的短语表示要查找的文本。文本由 MoleSignal 解析，因此同一个查询在 Grafana 里和在 MoleSignal 页面上含义相同。

SQL 支持以下宏，按面板的时间窗口展开：

| 宏 | 展开为 |
|---|---|
| `$__timeFilter(_timestamp)` | `_timestamp >= <from> AND _timestamp < <to>` |
| `$__timeGroup(_timestamp, $__interval)` | `date_bin(INTERVAL '<interval>', _timestamp)` |
| `$__timeFrom()`、`$__timeTo()` | 时间窗口两端的时间戳 |

`$__interval`、`$__rate_interval` 和 `$__range` 在 PromQL 和 SQL 中都可以使用，告警规则中也可以。

### Explore

- 日志查询会画出日志量，可以打开某行的上下文，也可以在日志详情中只看或排除某个值。
- 日志行中的 trace ID 会在旁边打开对应的链路。
- PromQL 的 exemplar 可以打开对应的链路。
- 每个结果都有 **Open in MoleSignal** 链接，带着同样的查询和时间窗口。

### 变量、过滤、注解

- 模板变量可以列出数据流、数据流的字段、字段最常见的取值、指标、指标某个标签的取值，或 SQL 语句结果的第一列。
- 临时过滤（ad hoc filter）在 PromQL 中作为标签匹配条件，在字段查询中作为 `AND` 条件。
- 注解可以标出 MoleSignal 的注解、部署或事件。

### 告警

Grafana 告警规则通过插件后端执行 PromQL 和 SQL 查询。MoleSignal 自带的告警（实时规则、事件、值班排班和升级）功能更完整；Grafana 中触发的告警仍可以作为外部告警源推送到 MoleSignal。

### 仪表盘

在数据源的 **Dashboards** 标签页可以导入 **MoleSignal · Services**（每个服务的请求数、错误和耗时，服务拓扑，最慢的链路）和 **MoleSignal · Logs**（某个日志数据流的日志量和最新的错误）。

## 限制

- 日志查询每次最多返回 5,000 条记录；链路搜索最多 5,000 条链路；PromQL 每条序列最多 11,000 步。
- MoleSignal 实现的是 PromQL 的子集，不支持的函数会被拒绝并给出函数名。
- Grafana 的 Logs、Traces、Metrics Drilldown 应用只支持 Loki、Tempo 和 Prometheus。
- 日志量和日志上下文用到的 Explore 接口，Grafana 不保证对外部插件稳定；每个支持的 Grafana 版本都会测试它们。

## 开发

需要 Node.js 24（见 `.nvmrc`）、`go.mod` 中的 Go 版本，以及运行开发用 Grafana 的 Docker。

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

随后 Grafana 运行在 <http://localhost:3000>，数据源按上面的变量自动配置。

| 检查 | 命令 |
|---|---|
| 前端类型 | `npm run typecheck` |
| Lint | `npm run lint` |
| 前端测试 | `npm run test:ci` |
| 后端测试 | `go test ./pkg/...` |
| 端到端 | `npm run e2e`（需要 MoleSignal 的用例在设置了 `MOLESIGNAL_TOKEN` 时运行） |
| 翻译 | `npm run i18n-extract`，然后翻译 `src/locales/zh-Hans/` |

推送 `v*` 标签会构建、签名并发布版本。签名需要 `GRAFANA_ACCESS_POLICY_TOKEN` secret：一个由 Grafana Cloud 组织 `molesignal` 签发、带 `plugins:write` 权限的 access policy token。

## 许可证

Apache License 2.0。
