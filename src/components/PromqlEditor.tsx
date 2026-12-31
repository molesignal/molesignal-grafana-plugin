import React, { useEffect, useState } from 'react';
import { t } from '@grafana/i18n';
import {
  CodeEditorSuggestionItem,
  CodeEditorSuggestionItemKind,
  InlineField,
  InlineSwitch,
  Input,
  RadioButtonGroup,
  Stack,
} from '@grafana/ui';

import type { DataSource } from '../datasource';
import type { Capability } from '../lookups';
import { MetricInfo, MoleSignalQuery, SqlFormat } from '../types';
import { CodeField } from './CodeField';

// What the minimum step shows before it holds one: a duration, not prose.
const STEP_EXAMPLE = '15s';

interface Props {
  datasource: DataSource;
  query: MoleSignalQuery;
  onChange: (query: MoleSignalQuery) => void;
  onRun: () => void;
}

/** PromQL with the engine's functions and the catalog's metrics completed. */
export function PromqlEditor({ datasource, query, onChange, onRun }: Props) {
  const [functions, setFunctions] = useState<Capability[]>([]);
  const [metrics, setMetrics] = useState<MetricInfo[]>([]);

  useEffect(() => {
    datasource.lookups.capabilitiesOf('promql').then(setFunctions);
    datasource.lookups
      .metrics()
      .then(setMetrics)
      .catch(() => setMetrics([]));
  }, [datasource]);

  const suggestions = (): CodeEditorSuggestionItem[] => {
    const labels = new Set(metrics.flatMap((metric) => metric.labels));

    return [
      ...functions.map((item) => ({
        label: item.label,
        kind: CodeEditorSuggestionItemKind.Method,
        detail: item.detail,
        documentation: item.documentation,
        insertText: item.insert_text,
      })),
      ...metrics.map((metric) => ({ label: metric.name, kind: CodeEditorSuggestionItemKind.Field, detail: metric.metricType })),
      ...[...labels].map((label) => ({ label, kind: CodeEditorSuggestionItemKind.Property })),
    ];
  };

  const set = (patch: Partial<MoleSignalQuery>, run = true) => {
    onChange({ ...query, ...patch });

    if (run) {
      onRun();
    }
  };

  return (
    <Stack direction="column" gap={1}>
      <CodeField
        value={query.expr ?? ''}
        language="promql"
        onChange={(expr) => set({ expr }, false)}
        onRun={onRun}
        suggestions={suggestions}
      />
      <Stack gap={0.5} wrap="wrap">
        <InlineField
          label={t('editor.promql.legend', 'Legend')}
          tooltip={t('editor.promql.legend-tooltip', 'Name each series: {{template}} stands for the value of a label.', {
            template: '{{label}}',
          })}
          labelWidth={10}
        >
          <Input
            width={24}
            placeholder={t('editor.promql.legend-placeholder', 'Auto')}
            defaultValue={query.legendFormat}
            onBlur={(event) => set({ legendFormat: event.currentTarget.value })}
          />
        </InlineField>
        <InlineField
          label={t('editor.promql.min-step', 'Min step')}
          tooltip={t('editor.promql.min-step-tooltip', 'The finest step the query is read at, such as 30s.')}
          labelWidth={10}
        >
          <Input
            width={10}
            placeholder={STEP_EXAMPLE}
            defaultValue={query.minStep}
            onBlur={(event) => set({ minStep: event.currentTarget.value })}
          />
        </InlineField>
        <InlineField label={t('editor.promql.type', 'Type')} labelWidth={8}>
          <RadioButtonGroup<boolean>
            options={[
              { label: t('editor.promql.range', 'Range'), value: false },
              { label: t('editor.promql.instant', 'Instant'), value: true },
            ]}
            value={Boolean(query.instant)}
            onChange={(instant) => set({ instant })}
          />
        </InlineField>
        <InlineField label={t('editor.promql.format', 'Format')} labelWidth={8}>
          <RadioButtonGroup<SqlFormat>
            options={[
              { label: t('editor.promql.time-series', 'Time series'), value: 'time_series' },
              { label: t('editor.promql.table', 'Table'), value: 'table' },
            ]}
            value={query.format === 'table' ? 'table' : 'time_series'}
            onChange={(format) => set({ format })}
          />
        </InlineField>
        <InlineField label={t('editor.promql.exemplars', 'Exemplars')} labelWidth={11}>
          <InlineSwitch value={Boolean(query.exemplars)} onChange={() => set({ exemplars: !query.exemplars })} />
        </InlineField>
      </Stack>
    </Stack>
  );
}
