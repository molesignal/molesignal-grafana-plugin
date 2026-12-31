import React from 'react';
import { QueryEditorProps } from '@grafana/data';
import { t } from '@grafana/i18n';
import { Combobox, InlineField, Input, RadioButtonGroup, Stack, TextArea } from '@grafana/ui';

import type { DataSource } from '../datasource';
import { MoleSignalOptions, MoleSignalQuery, MoleSignalVariableQuery, StreamType, VariableKind } from '../types';
import { StreamPicker } from './StreamPicker';

type Props = QueryEditorProps<DataSource, MoleSignalQuery, MoleSignalOptions, MoleSignalVariableQuery>;

// The name of the language and an example statement: the same in every language.
const SQL = 'SQL';
const SQL_EXAMPLE = 'SELECT DISTINCT "service.name" FROM app';

/** What a template variable lists. */
export function VariableEditor({ datasource, query, onChange }: Props) {
  const current: MoleSignalVariableQuery = { ...query, refId: query.refId ?? 'variable', kind: query.kind ?? 'streams' };
  const set = (patch: Partial<MoleSignalVariableQuery>) => onChange({ ...current, ...patch });
  const kinds: Array<{ label: string; value: VariableKind; description: string }> = [
    { label: t('variables.streams', 'Streams'), value: 'streams', description: t('variables.streams-description', 'The streams of a type') },
    { label: t('variables.fields', 'Fields'), value: 'fields', description: t('variables.fields-description', 'The fields of a stream') },
    {
      label: t('variables.field-values', 'Field values'),
      value: 'field_values',
      description: t('variables.field-values-description', 'The commonest values of a field of a logs stream'),
    },
    { label: t('variables.metrics', 'Metrics'), value: 'metrics', description: t('variables.metrics-description', 'Metric names') },
    {
      label: t('variables.label-values', 'Label values'),
      value: 'label_values',
      description: t('variables.label-values-description', 'The values of a label of a metric'),
    },
    { label: SQL, value: 'sql', description: t('variables.sql-description', 'The first column of a statement') },
  ];
  const streamType: StreamType = current.kind === 'field_values' ? 'logs' : current.streamType ?? 'logs';

  return (
    <Stack direction="column" gap={1}>
      <InlineField label={t('variables.kind', 'List')} labelWidth={14}>
        <Combobox<VariableKind> options={kinds} value={current.kind} width={30} onChange={(option) => set({ kind: option.value })} />
      </InlineField>
      {['streams', 'fields', 'sql'].includes(current.kind) && (
        <InlineField label={t('editor.sql.stream-type', 'Stream type')} labelWidth={14}>
          <RadioButtonGroup<StreamType>
            options={[
              { label: t('editor.stream-type.logs', 'Logs'), value: 'logs' },
              { label: t('editor.stream-type.metrics', 'Metrics'), value: 'metrics' },
              { label: t('editor.stream-type.traces', 'Traces'), value: 'traces' },
            ]}
            value={current.streamType ?? 'logs'}
            onChange={(next) => set({ streamType: next })}
          />
        </InlineField>
      )}
      {['fields', 'field_values', 'sql'].includes(current.kind) && (
        <InlineField label={t('editor.stream.label', 'Stream')} labelWidth={14}>
          <StreamPicker datasource={datasource} type={streamType} value={current.stream} onChange={(stream) => set({ stream })} />
        </InlineField>
      )}
      {current.kind === 'field_values' && (
        <InlineField label={t('editor.condition.field', 'Field')} labelWidth={14}>
          <Input width={30} defaultValue={current.field} onBlur={(event) => set({ field: event.currentTarget.value.trim() })} />
        </InlineField>
      )}
      {['metrics', 'label_values'].includes(current.kind) && (
        <InlineField
          label={t('variables.metric', 'Metric')}
          tooltip={current.kind === 'metrics' ? t('variables.metric-filter', 'Only metrics whose names contain this.') : undefined}
          labelWidth={14}
        >
          <Input width={30} defaultValue={current.metric} onBlur={(event) => set({ metric: event.currentTarget.value.trim() })} />
        </InlineField>
      )}
      {current.kind === 'label_values' && (
        <InlineField label={t('variables.label', 'Label')} labelWidth={14}>
          <Input width={30} defaultValue={current.label} onBlur={(event) => set({ label: event.currentTarget.value.trim() })} />
        </InlineField>
      )}
      {current.kind === 'sql' && (
        <InlineField label={SQL} labelWidth={14} grow>
          <TextArea
            rows={3}
            placeholder={SQL_EXAMPLE}
            defaultValue={current.sql}
            onBlur={(event) => set({ sql: event.currentTarget.value })}
          />
        </InlineField>
      )}
    </Stack>
  );
}
