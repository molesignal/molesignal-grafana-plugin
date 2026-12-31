import React from 'react';
import { TimeRange } from '@grafana/data';
import { t } from '@grafana/i18n';
import { Combobox, InlineField, Input, RadioButtonGroup, Stack } from '@grafana/ui';

import type { DataSource } from '../datasource';
import { MoleSignalQuery, RedMeasure, TraceSort } from '../types';
import { FieldQueryEditor } from './FieldQueryEditor';
import { StreamPicker } from './StreamPicker';

// What the inputs show before they hold anything: identifiers, not prose.
const EXAMPLES = { traceId: '0af7651916cd43dd8448eb211c80319c', field: 'service.name' };

interface Props {
  datasource: DataSource;
  query: MoleSignalQuery;
  onChange: (query: MoleSignalQuery) => void;
  onRun: () => void;
  range?: TimeRange;
}

function setter({ query, onChange, onRun }: Props) {
  return (patch: Partial<MoleSignalQuery>, run = true) => {
    onChange({ ...query, ...patch });

    if (run) {
      onRun();
    }
  };
}

function LimitField({ query, set, fallback }: { query: MoleSignalQuery; set: ReturnType<typeof setter>; fallback: number }) {
  return (
    <InlineField label={t('editor.limit', 'Row limit')} labelWidth={10}>
      <Input
        type="number"
        width={10}
        placeholder={String(fallback)}
        defaultValue={query.limit}
        onBlur={(event) => set({ limit: Number(event.currentTarget.value) || undefined })}
      />
    </InlineField>
  );
}

/** The newest records of a logs stream a field query matches. */
export function LogsEditor(props: Props) {
  const { datasource, query, onRun, range } = props;
  const set = setter(props);
  const stream = query.stream || datasource.logsStream;

  return (
    <Stack direction="column" gap={1}>
      <Stack gap={0.5} wrap="wrap">
        <InlineField label={t('editor.stream.label', 'Stream')} labelWidth={8}>
          <StreamPicker datasource={datasource} type="logs" value={stream} onChange={(next) => set({ stream: next })} />
        </InlineField>
        <LimitField query={query} set={set} fallback={1000} />
      </Stack>
      <FieldQueryEditor
        datasource={datasource}
        stream={stream}
        streamType="logs"
        value={query.expr ?? ''}
        onChange={(expr) => set({ expr }, false)}
        onRun={onRun}
        range={range}
      />
    </Stack>
  );
}

/** One trace by its id. */
export function TraceEditor(props: Props) {
  const set = setter(props);

  return (
    <InlineField label={t('editor.trace.id', 'Trace ID')} labelWidth={10} grow>
      <Input
        placeholder={EXAMPLES.traceId}
        defaultValue={props.query.traceId}
        onBlur={(event) => set({ traceId: event.currentTarget.value.trim() })}
      />
    </InlineField>
  );
}

/** The traces a field query matches, as a table. */
export function TraceSearchEditor(props: Props) {
  const { datasource, query, onRun, range } = props;
  const set = setter(props);
  const sorts: Array<{ label: string; value: TraceSort }> = [
    { label: t('editor.trace.sort.latest', 'Latest'), value: 'latest' },
    { label: t('editor.trace.sort.earliest', 'Earliest'), value: 'earliest' },
    { label: t('editor.trace.sort.duration-desc', 'Longest'), value: 'duration_desc' },
    { label: t('editor.trace.sort.duration-asc', 'Shortest'), value: 'duration_asc' },
    { label: t('editor.trace.sort.spans', 'Most spans'), value: 'span_count_desc' },
    { label: t('editor.trace.sort.errors', 'Most errors'), value: 'errors_desc' },
  ];

  return (
    <Stack direction="column" gap={1}>
      <FieldQueryEditor
        datasource={datasource}
        streamType="traces"
        value={query.expr ?? ''}
        onChange={(expr) => set({ expr }, false)}
        onRun={onRun}
        range={range}
      />
      <Stack gap={0.5} wrap="wrap">
        <InlineField label={t('editor.trace.sort.label', 'Order')} labelWidth={8}>
          <Combobox<TraceSort> options={sorts} value={query.sort ?? 'latest'} width={18} onChange={(option) => set({ sort: option.value })} />
        </InlineField>
        <LimitField query={query} set={set} fallback={100} />
      </Stack>
    </Stack>
  );
}

/** The rate, errors or duration of the requests a field query matches. */
export function RedEditor(props: Props) {
  const { datasource, query, onRun, range } = props;
  const set = setter(props);
  const measures: Array<{ label: string; value: RedMeasure }> = [
    { label: t('editor.red.rate', 'Requests per second'), value: 'rate' },
    { label: t('editor.red.errors', 'Errors per second'), value: 'errors' },
    { label: t('editor.red.error-ratio', 'Error ratio'), value: 'error_ratio' },
    { label: t('editor.red.p50', 'Duration p50'), value: 'p50' },
    { label: t('editor.red.p95', 'Duration p95'), value: 'p95' },
    { label: t('editor.red.p99', 'Duration p99'), value: 'p99' },
  ];

  return (
    <Stack direction="column" gap={1}>
      <FieldQueryEditor
        datasource={datasource}
        streamType="traces"
        value={query.expr ?? ''}
        onChange={(expr) => set({ expr }, false)}
        onRun={onRun}
        range={range}
      />
      <Stack gap={0.5} wrap="wrap">
        <InlineField label={t('editor.red.measure', 'Measure')} labelWidth={10}>
          <Combobox<RedMeasure>
            options={measures}
            value={query.measure ?? 'rate'}
            width={24}
            onChange={(option) => set({ measure: option.value })}
          />
        </InlineField>
        <InlineField
          label={t('editor.red.breakdown', 'By')}
          tooltip={t('editor.red.breakdown-tooltip', 'A field to draw a series per value of, such as service.name.')}
          labelWidth={6}
        >
          <Input
            width={20}
            placeholder={EXAMPLES.field}
            defaultValue={query.breakdown}
            onBlur={(event) => set({ breakdown: event.currentTarget.value.trim() })}
          />
        </InlineField>
        <InlineField
          label={t('editor.red.scope', 'Requests')}
          tooltip={t(
            'editor.red.scope-tooltip',
            'Entry spans are where a service took a request in: server and consumer spans, and trace roots.'
          )}
          labelWidth={10}
        >
          <RadioButtonGroup<'entry' | 'all'>
            options={[
              { label: t('editor.red.entry', 'Entry spans'), value: 'entry' },
              { label: t('editor.red.all', 'All spans'), value: 'all' },
            ]}
            value={query.scope ?? 'entry'}
            onChange={(scope) => set({ scope })}
          />
        </InlineField>
      </Stack>
    </Stack>
  );
}

/** The calls between services, drawn as a node graph. */
export function ServiceGraphEditor(props: Props) {
  const set = setter(props);

  return (
    <InlineField
      label={t('editor.graph.service', 'Service')}
      tooltip={t('editor.graph.service-tooltip', 'Only the calls to and from this service; every call when empty.')}
      labelWidth={10}
    >
      <Input
        width={30}
        placeholder={t('editor.graph.all', 'All services')}
        defaultValue={props.query.service}
        onBlur={(event) => set({ service: event.currentTarget.value.trim() })}
      />
    </InlineField>
  );
}
