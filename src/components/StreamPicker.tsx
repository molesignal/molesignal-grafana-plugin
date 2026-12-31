import React, { useEffect, useState } from 'react';
import { t } from '@grafana/i18n';
import { Combobox, ComboboxOption } from '@grafana/ui';

import type { DataSource } from '../datasource';
import { StreamType } from '../types';

interface Props {
  datasource: DataSource;
  type?: StreamType;
  value?: string;
  onChange: (stream: string | undefined) => void;
  width?: number;
}

interface Loaded {
  type?: StreamType;
  options: Array<ComboboxOption<string>>;
}

/** A stream of the organization, of one type; a name it does not list can be typed. */
export function StreamPicker({ datasource, type, value, onChange, width = 30 }: Props) {
  const [loaded, setLoaded] = useState<Loaded | null>(null);

  useEffect(() => {
    let current = true;

    datasource.lookups
      .streamsOf(type)
      .then((streams) => streams.map((stream) => ({ label: stream.name, value: stream.name })))
      .catch(() => [])
      .then((options) => current && setLoaded({ type, options }));

    return () => {
      current = false;
    };
  }, [datasource, type]);

  const ready = loaded !== null && loaded.type === type;

  return (
    <Combobox<string>
      aria-label={t('editor.stream.label', 'Stream')}
      options={ready ? loaded.options : []}
      value={value || null}
      loading={!ready}
      createCustomValue
      isClearable
      placeholder={t('editor.stream.placeholder', 'Choose a stream')}
      width={width}
      onChange={(option) => onChange(option?.value)}
    />
  );
}
