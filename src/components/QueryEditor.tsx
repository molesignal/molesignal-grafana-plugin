import React from 'react';
import { QueryEditorProps } from '@grafana/data';
import { t } from '@grafana/i18n';
import { RadioButtonGroup, Stack } from '@grafana/ui';

import type { DataSource } from '../datasource';
import { MoleSignalOptions, MoleSignalQuery, QueryType } from '../types';
import { PromqlEditor } from './PromqlEditor';
import { LogsEditor, RedEditor, ServiceGraphEditor, TraceEditor, TraceSearchEditor } from './SignalEditors';
import { SqlEditor } from './SqlEditor';

type Props = QueryEditorProps<DataSource, MoleSignalQuery, MoleSignalOptions>;

// The names of the query languages, the same in every language.
const LANGUAGES = { promql: 'PromQL', sql: 'SQL', red: 'RED' };

/** The query types a panel or Explore chooses between. */
function queryTypes(): Array<{ label: string; value: QueryType; description: string }> {
  return [
    { label: LANGUAGES.promql, value: 'promql', description: t('editor.type.promql', 'Metrics with PromQL') },
    { label: LANGUAGES.sql, value: 'sql', description: t('editor.type.sql', 'SQL over any stream') },
    { label: t('editor.type.logs-label', 'Logs'), value: 'logs', description: t('editor.type.logs', 'Records of a logs stream') },
    { label: t('editor.type.trace-label', 'Trace'), value: 'trace', description: t('editor.type.trace', 'One trace by its ID') },
    {
      label: t('editor.type.search-label', 'Trace search'),
      value: 'trace_search',
      description: t('editor.type.search', 'The traces a query matches'),
    },
    { label: LANGUAGES.red, value: 'red', description: t('editor.type.red', 'Rate, errors and duration of requests') },
    {
      label: t('editor.type.graph-label', 'Service graph'),
      value: 'service_graph',
      description: t('editor.type.graph', 'The calls between services'),
    },
  ];
}

export function QueryEditor({ datasource, query, onChange, onRunQuery, range }: Props) {
  const type = query.queryType ?? 'promql';
  const shared = { datasource, query, onChange, onRun: onRunQuery, range };

  return (
    <Stack direction="column" gap={1}>
      <RadioButtonGroup<QueryType>
        options={queryTypes()}
        value={type}
        onChange={(next) => onChange({ ...query, queryType: next })}
      />
      {type === 'promql' && <PromqlEditor {...shared} />}
      {type === 'sql' && <SqlEditor {...shared} />}
      {type === 'logs' && <LogsEditor {...shared} />}
      {type === 'trace' && <TraceEditor {...shared} />}
      {type === 'trace_search' && <TraceSearchEditor {...shared} />}
      {type === 'red' && <RedEditor {...shared} />}
      {type === 'service_graph' && <ServiceGraphEditor {...shared} />}
    </Stack>
  );
}
