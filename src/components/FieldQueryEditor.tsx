import React, { useEffect, useState } from 'react';
import { TimeRange } from '@grafana/data';
import { t } from '@grafana/i18n';
import {
  Button,
  CodeEditorSuggestionItem,
  CodeEditorSuggestionItemKind,
  Combobox,
  ComboboxOption,
  InlineField,
  Stack,
} from '@grafana/ui';

import type { DataSource } from '../datasource';
import { FIELD_QUERY_LANGUAGE } from '../language';
import { andFieldClause, quoteFieldValue } from '../queryText';
import { StreamType } from '../types';
import { CodeField } from './CodeField';

interface Props {
  datasource: DataSource;
  /** The stream whose fields are offered: a logs stream, or every traces stream. */
  stream?: string;
  streamType: StreamType;
  value: string;
  onChange: (value: string) => void;
  onRun: () => void;
  range?: TimeRange;
}

const OPERATORS = ['=', '!=', 'contains', '>', '>=', '<', '<='];
const ORDERED = new Set(['>', '>=', '<', '<=']);
const SEARCH_FUNCTIONS = ['MATCH', 'MATCH_TEXT'];
const KEYWORDS = ['AND', 'OR', 'contains'];

interface Fields {
  key: string;
  names: string[];
}

/** The fields offered for a stream: one logs stream's, or those of every traces stream. */
function readFields(datasource: DataSource, streamType: StreamType, stream?: string): Promise<string[]> {
  if (streamType === 'logs') {
    return stream ? datasource.lookups.fieldsOf(stream, 'logs') : Promise.resolve([]);
  }

  return datasource.lookups
    .streamsOf(streamType)
    .then((streams) => [...new Set(streams.flatMap((info) => info.fields.map((item) => item.name)))].sort());
}

/**
 * The field query of the Logs and Traces pages, `level = 'error' AND
 * (service.name = 'api' OR timeout)`, with the fields of the stream offered
 * as completions and a row that adds a condition without typing it.
 */
export function FieldQueryEditor({ datasource, stream, streamType, value, onChange, onRun, range }: Props) {
  const key = `${streamType}:${stream ?? ''}`;
  const [fields, setFields] = useState<Fields>({ key: '', names: [] });
  const [field, setField] = useState<string>();
  const [operator, setOperator] = useState('=');
  const [term, setTerm] = useState<string>();

  useEffect(() => {
    let current = true;

    readFields(datasource, streamType, stream)
      .catch(() => [])
      .then((names) => current && setFields({ key, names }));

    return () => {
      current = false;
    };
  }, [datasource, streamType, stream, key]);

  const names = fields.key === key ? fields.names : [];

  // The commonest values of the chosen field of a logs stream, read as the list opens.
  const values = async (typed: string): Promise<Array<ComboboxOption<string>>> => {
    if (streamType !== 'logs' || !stream || !field) {
      return typed ? [{ value: typed }] : [];
    }

    const found = await datasource.lookups
      .fieldValues(stream, field, range?.from.valueOf(), range?.to.valueOf())
      .catch(() => []);

    return found
      .filter((item) => item.value.toLowerCase().includes(typed.toLowerCase()))
      .map((item) => ({ value: item.value, description: String(item.count) }));
  };

  const suggestions = (): CodeEditorSuggestionItem[] => [
    ...names.map((name) => ({ label: name, kind: CodeEditorSuggestionItemKind.Field })),
    ...KEYWORDS.map((word) => ({ label: word, kind: CodeEditorSuggestionItemKind.Text })),
    ...(streamType === 'logs'
      ? SEARCH_FUNCTIONS.map((name) => ({
          label: name,
          kind: CodeEditorSuggestionItemKind.Method,
          insertText: `${name}(message, '')`,
        }))
      : []),
  ];

  const add = () => {
    if (!field || !term) {
      return;
    }

    const numeric = ORDERED.has(operator) && /^-?\d+(\.\d+)?$/.test(term);
    const clause = `${field} ${operator} ${numeric ? term : quoteFieldValue(term)}`;

    onChange(andFieldClause(value, clause));
    setTerm(undefined);
    onRun();
  };

  return (
    <Stack direction="column" gap={1}>
      <CodeField
        value={value}
        language={FIELD_QUERY_LANGUAGE}
        onChange={onChange}
        onRun={onRun}
        suggestions={suggestions}
        height={60}
      />
      <Stack gap={0.5} alignItems="center" wrap="wrap">
        <InlineField label={t('editor.condition.label', 'Add a condition')} labelWidth={18}>
          <Combobox<string>
            aria-label={t('editor.condition.field', 'Field')}
            options={names.map((name) => ({ value: name }))}
            value={field ?? null}
            createCustomValue
            isClearable
            placeholder={t('editor.condition.field', 'Field')}
            width={24}
            onChange={(option) => setField(option?.value)}
          />
        </InlineField>
        <Combobox<string>
          aria-label={t('editor.condition.operator', 'Operator')}
          options={OPERATORS.map((op) => ({ value: op }))}
          value={operator}
          width={12}
          onChange={(option) => setOperator(option.value)}
        />
        <Combobox<string>
          key={field}
          aria-label={t('editor.condition.value', 'Value')}
          options={values}
          value={term ?? null}
          createCustomValue
          isClearable
          placeholder={t('editor.condition.value', 'Value')}
          width={28}
          onChange={(option) => setTerm(option?.value)}
        />
        <Button variant="secondary" icon="plus" onClick={add} disabled={!field || !term}>
          {t('editor.condition.add', 'Add')}
        </Button>
      </Stack>
    </Stack>
  );
}
