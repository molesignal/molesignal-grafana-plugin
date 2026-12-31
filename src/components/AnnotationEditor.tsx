import React from 'react';
import { QueryEditorProps } from '@grafana/data';
import { t } from '@grafana/i18n';
import { InlineField, Input, RadioButtonGroup, Stack } from '@grafana/ui';

import type { DataSource } from '../datasource';
import { AnnotationSource, MoleSignalOptions, MoleSignalQuery } from '../types';

type Props = QueryEditorProps<DataSource, MoleSignalQuery, MoleSignalOptions>;

/** What a dashboard marks on its time axis: annotations, deployments or incidents of MoleSignal. */
export function AnnotationEditor({ query, onChange }: Props) {
  const source: AnnotationSource = query.source ?? 'annotations';
  const set = (patch: Partial<MoleSignalQuery>) => onChange({ ...query, queryType: 'annotations', ...patch });

  return (
    <Stack direction="column" gap={1}>
      <InlineField label={t('annotations.source', 'Source')} labelWidth={12}>
        <RadioButtonGroup<AnnotationSource>
          options={[
            { label: t('annotations.notes', 'Annotations'), value: 'annotations' },
            { label: t('annotations.deployments', 'Deployments'), value: 'deployments' },
            { label: t('annotations.incidents', 'Incidents'), value: 'incidents' },
          ]}
          value={source}
          onChange={(next) => set({ source: next })}
        />
      </InlineField>
      {source === 'annotations' ? (
        <Stack gap={0.5}>
          <InlineField label={t('editor.stream.label', 'Stream')} labelWidth={12}>
            <Input width={24} defaultValue={query.stream} onBlur={(event) => set({ stream: event.currentTarget.value.trim() })} />
          </InlineField>
          <InlineField label={t('annotations.tag', 'Tag')} labelWidth={8}>
            <Input width={20} defaultValue={query.tag} onBlur={(event) => set({ tag: event.currentTarget.value.trim() })} />
          </InlineField>
        </Stack>
      ) : (
        <InlineField
          label={t('editor.graph.service', 'Service')}
          tooltip={t('annotations.service-tooltip', 'Only this service; every service when empty.')}
          labelWidth={12}
        >
          <Input width={30} defaultValue={query.service} onBlur={(event) => set({ service: event.currentTarget.value.trim() })} />
        </InlineField>
      )}
    </Stack>
  );
}
