import React, { useEffect, useState } from 'react';
import { t } from '@grafana/i18n';
import {
  CodeEditorSuggestionItem,
  CodeEditorSuggestionItemKind,
  InlineField,
  Input,
  RadioButtonGroup,
  Stack,
} from '@grafana/ui';

import type { DataSource } from '../datasource';
import type { Capability } from '../lookups';
import { MoleSignalQuery, SqlFormat, StreamInfo, StreamType } from '../types';
import { CodeField } from './CodeField';
import { StreamPicker } from './StreamPicker';

// The row limit the backend applies when the query sets none.
const DEFAULT_ROWS = '10000';

interface Props {
  datasource: DataSource;
  query: MoleSignalQuery;
  onChange: (query: MoleSignalQuery) => void;
  onRun: () => void;
}

/**
 * SQL over the streams, planned against the stream it names. The macros
 * `$__timeFilter(column)`, `$__timeGroup(column, $__interval)`, `$__timeFrom()`
 * and `$__timeTo()` stand for the panel's window.
 */
export function SqlEditor({ datasource, query, onChange, onRun }: Props) {
  const [functions, setFunctions] = useState<Capability[]>([]);
  const [streams, setStreams] = useState<StreamInfo[]>([]);
  const streamType: StreamType = query.streamType ?? 'logs';

  useEffect(() => {
    datasource.lookups.capabilitiesOf('sql').then(setFunctions);
    datasource.lookups
      .streamsOf()
      .then(setStreams)
      .catch(() => setStreams([]));
  }, [datasource]);

  const suggestions = (): CodeEditorSuggestionItem[] => {
    const chosen = streams.find((stream) => stream.name === query.stream);

    return [
      ...functions.map((item) => ({
        label: item.label,
        kind: CodeEditorSuggestionItemKind.Method,
        detail: item.detail,
        documentation: item.documentation,
        insertText: item.insert_text,
      })),
      ...streams.map((stream) => ({ label: stream.name, kind: CodeEditorSuggestionItemKind.Constant, detail: stream.type })),
      ...(chosen?.fields ?? []).map((field) => ({
        label: field.name,
        kind: CodeEditorSuggestionItemKind.Field,
        detail: field.dataType,
      })),
      ...['$__timeFilter(_timestamp)', '$__timeGroup(_timestamp, $__interval)', '$__timeFrom()', '$__timeTo()'].map(
        (macro) => ({ label: macro, kind: CodeEditorSuggestionItemKind.Constant })
      ),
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
      <Stack gap={0.5} wrap="wrap">
        <InlineField label={t('editor.sql.stream-type', 'Stream type')} labelWidth={12}>
          <RadioButtonGroup<StreamType>
            options={[
              { label: t('editor.stream-type.logs', 'Logs'), value: 'logs' },
              { label: t('editor.stream-type.metrics', 'Metrics'), value: 'metrics' },
              { label: t('editor.stream-type.traces', 'Traces'), value: 'traces' },
            ]}
            value={streamType}
            onChange={(next) => set({ streamType: next, stream: undefined }, false)}
          />
        </InlineField>
        <InlineField
          label={t('editor.stream.label', 'Stream')}
          tooltip={t('editor.sql.stream-tooltip', 'The stream the statement is planned against; the table after FROM when empty.')}
          labelWidth={8}
        >
          <StreamPicker
            datasource={datasource}
            type={streamType}
            value={query.stream}
            onChange={(stream) => set({ stream }, false)}
          />
        </InlineField>
      </Stack>
      <CodeField
        value={query.expr ?? ''}
        language="sql"
        onChange={(expr) => set({ expr }, false)}
        onRun={onRun}
        suggestions={suggestions}
        height={120}
      />
      <Stack gap={0.5} wrap="wrap">
        <InlineField label={t('editor.sql.format', 'Format')} labelWidth={8}>
          <RadioButtonGroup<SqlFormat>
            options={[
              { label: t('editor.sql.table', 'Table'), value: 'table' },
              { label: t('editor.sql.time-series', 'Time series'), value: 'time_series' },
              { label: t('editor.sql.logs', 'Logs'), value: 'logs' },
            ]}
            value={query.format ?? 'table'}
            onChange={(format) => set({ format })}
          />
        </InlineField>
        <InlineField label={t('editor.limit', 'Row limit')} labelWidth={10}>
          <Input
            type="number"
            width={12}
            placeholder={DEFAULT_ROWS}
            defaultValue={query.limit}
            onBlur={(event) => set({ limit: Number(event.currentTarget.value) || undefined })}
          />
        </InlineField>
      </Stack>
    </Stack>
  );
}
