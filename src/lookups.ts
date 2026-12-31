import type { DataSource } from './datasource';
import { FieldValue, MetricInfo, StreamInfo, StreamType } from './types';

/** A function MoleSignal's PromQL or SQL engine knows, for completion. */
export interface Capability {
  label: string;
  insert_text?: string;
  detail?: string;
  documentation?: string;
}

const STREAMS_TTL_MS = 60_000;

interface Cached<T> {
  at: number;
  value: Promise<T>;
}

/**
 * The lookups of the editors, read through the backend's routes (never
 * straight from MoleSignal: the browser has no token). Streams are kept a
 * minute; values are read each time, for the window at hand.
 */
export class Lookups {
  private streams: Cached<StreamInfo[]> | null = null;
  private capabilities = new Map<string, Promise<Capability[]>>();

  constructor(private readonly datasource: DataSource) {}

  /** The streams of the organization, of one type when given. */
  async streamsOf(type?: StreamType): Promise<StreamInfo[]> {
    if (!this.streams || Date.now() - this.streams.at > STREAMS_TTL_MS) {
      const value = this.datasource.getResource<StreamInfo[]>('streams');
      this.streams = { at: Date.now(), value };
      value.catch(() => {
        this.streams = null;
      });
    }

    const streams = await this.streams.value;

    return type ? streams.filter((stream) => stream.type === type) : streams;
  }

  /** The fields of one stream. */
  async fieldsOf(stream: string, type?: StreamType): Promise<string[]> {
    const streams = await this.streamsOf(type);
    const found = streams.find((candidate) => candidate.name === stream);

    return (found?.fields ?? []).filter((field) => field.dataType !== 'json').map((field) => field.name);
  }

  /** Metrics whose names contain `filter`. */
  metrics(filter = ''): Promise<MetricInfo[]> {
    return this.datasource.getResource<MetricInfo[]>('metrics', { q: filter });
  }

  /** The functions an editor of `language` completes. */
  capabilitiesOf(language: 'promql' | 'sql'): Promise<Capability[]> {
    let cached = this.capabilities.get(language);

    if (!cached) {
      cached = this.datasource
        .getResource<Record<string, unknown>>(`capabilities/${language}`)
        .then(flattenCapabilities)
        .catch(() => []);
      this.capabilities.set(language, cached);
    }

    return cached;
  }

  /** The values a metric's label takes in the window, epoch milliseconds. */
  labelValues(metric: string, label: string, from?: number, to?: number): Promise<string[]> {
    return this.datasource.getResource<string[]>('label-values', { metric, label, ...window(from, to) });
  }

  /** The commonest values of a field of a logs stream. */
  fieldValues(stream: string, field: string, from?: number, to?: number, expression?: string): Promise<FieldValue[]> {
    return this.datasource.getResource<FieldValue[]>('field-values', {
      stream,
      field,
      ...(expression ? { expression } : {}),
      ...window(from, to),
    });
  }

  /** The values of the first column of a SQL statement. */
  sqlValues(sql: string, stream: string | undefined, streamType: StreamType | undefined, from?: number, to?: number) {
    return this.datasource.getResource<string[]>('sql-values', {
      sql,
      ...(stream ? { stream } : {}),
      ...(streamType ? { streamType } : {}),
      ...window(from, to),
    });
  }
}

function window(from?: number, to?: number): Record<string, number> {
  return from !== undefined && to !== undefined ? { from, to } : {};
}

/** The function lists of a capabilities answer, in one list. */
function flattenCapabilities(answer: Record<string, unknown>): Capability[] {
  const lists = Object.values(answer).filter(Array.isArray) as unknown[][];

  return lists
    .flat()
    .filter((item): item is Capability => typeof item === 'object' && item !== null && 'label' in item);
}
