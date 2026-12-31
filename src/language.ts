import type { Monaco } from '@grafana/ui';

/** The language id of the field query of logs and traces. */
export const FIELD_QUERY_LANGUAGE = 'molesignal-fields';

const PROMQL_KEYWORDS = [
  'by',
  'without',
  'on',
  'ignoring',
  'group_left',
  'group_right',
  'bool',
  'offset',
  'and',
  'or',
  'unless',
];

const FIELD_KEYWORDS = ['AND', 'OR', 'contains', 'like', 'in', 'eq', 'ne', 'MATCH', 'MATCH_TEXT'];

const promqlTokens = {
  keywords: PROMQL_KEYWORDS,
  tokenizer: {
    root: [
      [/#.*$/, 'comment'],
      [/"([^"\\]|\\.)*"/, 'string'],
      [/'([^'\\]|\\.)*'/, 'string'],
      [/`[^`]*`/, 'string'],
      [/\d+(\.\d+)?(ms|s|m|h|d|w|y)?/, 'number'],
      [/[a-zA-Z_:][\w:]*(?=\s*\()/, 'predefined'],
      [/[a-zA-Z_:][\w:]*/, { cases: { '@keywords': 'keyword', '@default': 'identifier' } }],
      [/[{}()\[\]]/, '@brackets'],
      [/[-+*\/%^=!<>~]+/, 'operator'],
    ],
  },
};

const fieldTokens = {
  ignoreCase: true,
  keywords: FIELD_KEYWORDS,
  tokenizer: {
    root: [
      [/"([^"\\]|\\.)*"/, 'string'],
      [/'([^'\\]|\\.)*'/, 'string'],
      [/-?\d+(\.\d+)?\b/, 'number'],
      [/[a-zA-Z_][\w.]*(?=\s*(>=|<=|!=|=|>|<|\s(contains|like|in|eq|ne)\b))/, 'variable'],
      [/[a-zA-Z_][\w]*/, { cases: { '@keywords': 'keyword', '@default': 'identifier' } }],
      [/[()]/, '@brackets'],
      [/(>=|<=|!=|=|>|<)/, 'operator'],
    ],
  },
};

/** Registers the two languages Monaco does not know, once per page. */
export function registerLanguages(monaco: Monaco) {
  const known = new Set(monaco.languages.getLanguages().map((language) => language.id));

  for (const [id, tokens] of [
    ['promql', promqlTokens],
    [FIELD_QUERY_LANGUAGE, fieldTokens],
  ] as const) {
    if (known.has(id)) {
      continue;
    }

    monaco.languages.register({ id });
    monaco.languages.setMonarchTokensProvider(id, tokens as Parameters<typeof monaco.languages.setMonarchTokensProvider>[1]);
  }
}
