import {
  AdHocVariableFilter,
  CoreApp,
  DataQueryRequest,
  DataQueryResponse,
  DataSourceGetTagKeysOptions,
  DataSourceGetTagValuesOptions,
  DataSourceInstanceSettings,
  DataSourceWithLogsContextSupport,
  DataSourceWithQueryModificationSupport,
  DataSourceWithSupplementaryQueriesSupport,
  LogRowContextOptions,
  LogRowContextQueryDirection,
  LogRowModel,
  MetricFindValue,
  QueryFixAction,
  ScopedVars,
  SupplementaryQueryOptions,
  SupplementaryQueryType,
  dateTime,
} from '@grafana/data';
import { DataSourceWithBackend, getTemplateSrv } from '@grafana/runtime';
import { lastValueFrom } from 'rxjs';

import { AnnotationEditor } from './components/AnnotationEditor';
import { Lookups } from './lookups';
import {
  addPromqlMatchers,
  andFieldClause,
  Comparison,
  fieldClause,
  formatFieldVariable,
  formatPromqlVariable,
  formatSqlVariable,
} from './queryText';
import { DEFAULT_QUERY, MoleSignalOptions, MoleSignalQuery } from './types';
import { MoleSignalVariableSupport } from './variables';

/** The query types whose text is a field query. */
const FIELD_QUERY_TYPES = new Set(['logs', 'logs_volume', 'trace_search', 'red']);
const CONTEXT_LINES = 50;

export class DataSource
  extends DataSourceWithBackend<MoleSignalQuery, MoleSignalOptions>
  implements
    DataSourceWithSupplementaryQueriesSupport<MoleSignalQuery>,
    DataSourceWithLogsContextSupport<MoleSignalQuery>,
    DataSourceWithQueryModificationSupport<MoleSignalQuery>
{
  readonly lookups: Lookups;
  readonly logsStream: string;

  constructor(instanceSettings: DataSourceInstanceSettings<MoleSignalOptions>) {
    super(instanceSettings);
    this.lookups = new Lookups(this);
    this.logsStream = instanceSettings.jsonData.logsStream ?? '';
    this.variables = new MoleSignalVariableSupport(this);
    this.annotations = {
      QueryEditor: AnnotationEditor,
      prepareAnnotation: (json) => ({
        ...json,
        target: { refId: 'annotation', queryType: 'annotations', source: 'annotations', ...json.target },
      }),
      prepareQuery: (annotation) => ({ ...annotation.target!, refId: 'annotation', queryType: 'annotations' }),
    };
  }

  getDefaultQuery(app: CoreApp): Partial<MoleSignalQuery> {
    if (app === CoreApp.Explore && this.logsStream) {
      return { queryType: 'logs', expr: '', stream: this.logsStream };
    }

    return DEFAULT_QUERY;
  }

  /** Whether a query says enough to run. */
  filterQuery(query: MoleSignalQuery): boolean {
    if (query.hide) {
      return false;
    }

    switch (query.queryType) {
      case 'trace':
        return Boolean(query.traceId?.trim() || query.expr?.trim());
      case 'promql':
      case 'sql':
      case undefined:
        return Boolean(query.expr?.trim());
      default:
        return true;
    }
  }

  /** The query with the dashboard's variables and ad hoc filters written in. */
  applyTemplateVariables(
    query: MoleSignalQuery,
    scopedVars: ScopedVars,
    filters?: AdHocVariableFilter[]
  ): MoleSignalQuery {
    const templates = getTemplateSrv();
    const type = query.queryType ?? 'promql';
    const format =
      type === 'promql' ? formatPromqlVariable : type === 'sql' ? formatSqlVariable : formatFieldVariable;
    let expr = templates.replace(query.expr ?? '', scopedVars, format);

    if (filters?.length) {
      expr = withFilters(type, expr, filters);
    }

    const replace = (value?: string) => (value ? templates.replace(value, scopedVars) : value);

    return {
      ...query,
      expr,
      stream: replace(query.stream),
      traceId: replace(query.traceId),
      breakdown: replace(query.breakdown),
      service: replace(query.service),
      tag: replace(query.tag),
      legendFormat: replace(query.legendFormat),
    };
  }

  /** Ad hoc filter keys: the fields of the logs stream. */
  async getTagKeys(_options?: DataSourceGetTagKeysOptions<MoleSignalQuery>): Promise<MetricFindValue[]> {
    if (!this.logsStream) {
      return [];
    }

    const fields = await this.lookups.fieldsOf(this.logsStream, 'logs');

    return fields.map((field) => ({ text: field }));
  }

  /** Ad hoc filter values: the commonest values of a field of the logs stream. */
  async getTagValues(options: DataSourceGetTagValuesOptions<MoleSignalQuery>): Promise<MetricFindValue[]> {
    if (!this.logsStream) {
      return [];
    }

    const values = await this.lookups.fieldValues(
      this.logsStream,
      options.key,
      options.timeRange?.from.valueOf(),
      options.timeRange?.to.valueOf()
    );

    return values.map(({ value }) => ({ text: value }));
  }

  getSupportedSupplementaryQueryTypes(): SupplementaryQueryType[] {
    return [SupplementaryQueryType.LogsVolume];
  }

  /** Explore's log volume: the same field query counted in bars. */
  getSupplementaryQuery(options: SupplementaryQueryOptions, query: MoleSignalQuery): MoleSignalQuery | undefined {
    if (options.type !== SupplementaryQueryType.LogsVolume || query.queryType !== 'logs') {
      return undefined;
    }

    return { ...query, refId: `log-volume-${query.refId}`, queryType: 'logs_volume' };
  }

  /** The lines of the stream just before or after a log line. */
  async getLogRowContext(
    row: LogRowModel,
    options?: LogRowContextOptions,
    query?: MoleSignalQuery
  ): Promise<DataQueryResponse> {
    const forward = options?.direction === LogRowContextQueryDirection.Forward;
    const target: MoleSignalQuery = {
      refId: `log-context-${row.uid}`,
      queryType: 'logs_context',
      stream: query?.stream || this.logsStream,
      contextTimestamp: Math.floor(Number(BigInt(row.timeEpochNs) / BigInt(1000))),
      contextDirection: forward ? 'forward' : 'backward',
      limit: options?.limit ?? CONTEXT_LINES,
    };

    const at = dateTime(row.timeEpochMs);
    const request: DataQueryRequest<MoleSignalQuery> = {
      app: CoreApp.Explore,
      requestId: target.refId,
      targets: [target],
      range: { from: at, to: at, raw: { from: at, to: at } },
      interval: '1s',
      intervalMs: 1000,
      scopedVars: options?.scopedVars ?? {},
      timezone: 'browser',
      startTime: Date.now(),
    };

    return lastValueFrom(this.query(request));
  }

  /** The query a split view opens for a line's context: the whole stream. */
  async getLogRowContextQuery(
    _row: LogRowModel,
    _options?: LogRowContextOptions,
    query?: MoleSignalQuery
  ): Promise<MoleSignalQuery | null> {
    if (!query) {
      return null;
    }

    return { ...query, queryType: 'logs', expr: '' };
  }

  getSupportedQueryModifications(): string[] {
    return ['ADD_FILTER', 'ADD_FILTER_OUT'];
  }

  /** "Filter for value" and "Filter out value" from a log line's details. */
  modifyQuery(query: MoleSignalQuery, action: QueryFixAction): MoleSignalQuery {
    const key = action.options?.key;
    const value = action.options?.value;

    if (!key || value === undefined) {
      return query;
    }

    const operator = action.type === 'ADD_FILTER_OUT' ? '!=' : '=';
    const expr = withFilters(query.queryType ?? 'promql', query.expr ?? '', [{ key, operator, value }]);

    return { ...query, expr };
  }
}

/** A query's text narrowed by comparisons, as its language writes them. */
function withFilters(type: string, expr: string, comparisons: Comparison[]): string {
  if (type === 'promql') {
    return addPromqlMatchers(expr, comparisons);
  }

  if (!FIELD_QUERY_TYPES.has(type)) {
    return expr;
  }

  return comparisons.reduce((text, comparison) => {
    const clause = fieldClause(comparison);
    return clause ? andFieldClause(text, clause) : text;
  }, expr);
}
