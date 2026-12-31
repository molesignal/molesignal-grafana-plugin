import { DataSourceJsonData } from '@grafana/data';
import { DataQuery } from '@grafana/schema';

/** What a query reads. Stored in dashboards and alert rules: values are only ever added. */
export type QueryType =
  | 'promql'
  | 'sql'
  | 'logs'
  | 'logs_volume'
  | 'logs_context'
  | 'trace'
  | 'trace_search'
  | 'red'
  | 'service_graph'
  | 'annotations';

export type StreamType = 'logs' | 'metrics' | 'traces';
export type SqlFormat = 'table' | 'time_series' | 'logs';
export type RedMeasure = 'rate' | 'errors' | 'error_ratio' | 'p50' | 'p95' | 'p99';
export type TraceSort = 'latest' | 'earliest' | 'duration_desc' | 'duration_asc' | 'span_count_desc' | 'errors_desc';
export type AnnotationSource = 'annotations' | 'deployments' | 'incidents';

/**
 * The query model a panel, an Explore pane or an alert rule stores. The Go
 * backend reads the same JSON (`pkg/models/query.go`); fields are only added.
 */
export interface MoleSignalQuery extends DataQuery {
  queryType?: QueryType;
  /** PromQL, SQL, or the field query of logs and traces. */
  expr?: string;
  /** The logs stream of a logs query, or the stream a SQL statement is planned against. */
  stream?: string;
  streamType?: StreamType;
  format?: SqlFormat;
  instant?: boolean;
  legendFormat?: string;
  minStep?: string;
  exemplars?: boolean;
  traceId?: string;
  measure?: RedMeasure;
  breakdown?: string;
  scope?: 'entry' | 'all';
  sort?: TraceSort;
  limit?: number;
  clusters?: string[];
  /** Set by Explore's log context: the moment of a line in microseconds. */
  contextTimestamp?: number;
  contextDirection?: 'backward' | 'forward';
  source?: AnnotationSource;
  service?: string;
  tag?: string;
}

/** The settings of a datasource instance; the token is in the secure settings. */
export interface MoleSignalOptions extends DataSourceJsonData {
  webUrl?: string;
  timeoutSeconds?: number;
  maxConcurrent?: number;
  clusters?: string;
  scrapeInterval?: string;
  logsStream?: string;
  logMessageField?: string;
  logLevelField?: string;
  traceIdField?: string;
}

export interface MoleSignalSecureOptions {
  apiToken?: string;
}

export interface StreamField {
  name: string;
  dataType: string;
  indexed: boolean;
}

export interface StreamInfo {
  name: string;
  type: StreamType | string;
  fields: StreamField[];
}

export interface MetricInfo {
  name: string;
  metricType: string;
  labels: string[];
}

export interface FieldValue {
  value: string;
  count: number;
}

export type VariableKind = 'streams' | 'fields' | 'field_values' | 'metrics' | 'label_values' | 'sql';

/** A template variable's query. */
export interface MoleSignalVariableQuery extends DataQuery {
  kind: VariableKind;
  streamType?: StreamType;
  stream?: string;
  field?: string;
  metric?: string;
  label?: string;
  sql?: string;
}

export const DEFAULT_QUERY: Partial<MoleSignalQuery> = {
  queryType: 'promql',
  expr: '',
};
