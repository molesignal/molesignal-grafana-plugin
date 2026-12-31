import { CustomVariableSupport, DataQueryRequest, DataQueryResponse, MetricFindValue } from '@grafana/data';
import { getTemplateSrv } from '@grafana/runtime';
import { from, map, Observable } from 'rxjs';

import { VariableEditor } from './components/VariableEditor';
import type { DataSource } from './datasource';
import { MoleSignalVariableQuery } from './types';

/**
 * Template variables: streams, fields, field values, metrics, the values of
 * a metric's label, or the first column of a SQL statement.
 */
export class MoleSignalVariableSupport extends CustomVariableSupport<DataSource, MoleSignalVariableQuery> {
  editor = VariableEditor;

  constructor(private readonly datasource: DataSource) {
    super();
  }

  query(request: DataQueryRequest<MoleSignalVariableQuery>): Observable<DataQueryResponse> {
    const query = request.targets[0];
    const fromMs = request.range?.from.valueOf();
    const toMs = request.range?.to.valueOf();

    return from(this.values(query, fromMs, toMs)).pipe(map((values) => ({ data: values })));
  }

  private async values(query: MoleSignalVariableQuery, fromMs?: number, toMs?: number): Promise<MetricFindValue[]> {
    const templates = getTemplateSrv();
    const replace = (value?: string) => (value ? templates.replace(value) : '');
    const lookups = this.datasource.lookups;
    const stream = replace(query.stream);
    const texts = (values: string[]) => values.map((text) => ({ text }));

    switch (query.kind) {
      case 'streams':
        return texts((await lookups.streamsOf(query.streamType)).map((info) => info.name));
      case 'fields':
        return stream ? texts(await lookups.fieldsOf(stream, query.streamType)) : [];
      case 'field_values': {
        const field = replace(query.field);

        if (!stream || !field) {
          return [];
        }

        return texts((await lookups.fieldValues(stream, field, fromMs, toMs)).map((item) => item.value));
      }
      case 'metrics':
        return texts((await lookups.metrics(replace(query.metric))).map((metric) => metric.name));
      case 'label_values': {
        const metric = replace(query.metric);
        const label = replace(query.label);

        if (!metric || !label) {
          return [];
        }

        return texts(await lookups.labelValues(metric, label, fromMs, toMs));
      }
      case 'sql': {
        const sql = replace(query.sql);
        return sql ? texts(await lookups.sqlValues(sql, stream || undefined, query.streamType, fromMs, toMs)) : [];
      }
      default:
        return [];
    }
  }
}
