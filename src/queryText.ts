/**
 * Small edits of query text: a clause added to a field query, matchers added
 * to PromQL, and template variables written the way each language reads them.
 */

/** A comparison Grafana adds to a query: an ad hoc filter, or "filter for value". */
export interface Comparison {
  key: string;
  operator: string;
  value: string;
}

/** A value as the field query writes a quoted word. */
export function quoteFieldValue(value: string): string {
  const escaped = value
    .replace(/\\/g, '\\\\')
    .replace(/'/g, "\\'")
    .replace(/\n/g, '\\n')
    .replace(/\r/g, '\\r')
    .replace(/\t/g, '\\t');

  return `'${escaped}'`;
}

/** Whether `keyword` stands at `index` as a word of its own. */
function keywordAt(text: string, index: number, keyword: string): boolean {
  if (text.slice(index, index + keyword.length).toUpperCase() !== keyword) {
    return false;
  }

  const before = index === 0 ? ' ' : text[index - 1];
  const after = index + keyword.length >= text.length ? ' ' : text[index + keyword.length];

  return /[\s)]/.test(before) && /[\s(]/.test(after);
}

/** Whether the text joins alternatives with an `OR` outside quotes and brackets. */
export function hasTopLevelOr(text: string): boolean {
  let depth = 0;
  let quote: string | null = null;
  let escaped = false;

  for (let index = 0; index < text.length; index += 1) {
    const character = text[index];

    if (escaped) {
      escaped = false;
    } else if (character === '\\') {
      escaped = true;
    } else if (quote) {
      if (character === quote) {
        quote = null;
      }
    } else if (character === "'" || character === '"') {
      quote = character;
    } else if (character === '(') {
      depth += 1;
    } else if (character === ')') {
      depth = Math.max(0, depth - 1);
    } else if (depth === 0 && keywordAt(text, index, 'OR')) {
      return true;
    }
  }

  return false;
}

/**
 * The field query with one more clause that has to hold. A query that joins
 * alternatives with OR is put in brackets first, so the clause narrows all of it.
 */
export function andFieldClause(statement: string, clause: string): string {
  const trimmed = statement.trim();

  if (!trimmed) {
    return clause;
  }

  if (/\bAND\s*$/i.test(trimmed)) {
    return `${trimmed} ${clause}`;
  }

  return hasTopLevelOr(trimmed) ? `(${trimmed}) AND ${clause}` : `${trimmed} AND ${clause}`;
}

const FIELD_OPERATORS: Record<string, string> = {
  '=': '=',
  '!=': '!=',
  '>': '>',
  '<': '<',
  '>=': '>=',
  '<=': '<=',
};

/** A comparison as a clause of the field query; null for an operator it has no word for. */
export function fieldClause({ key, operator, value }: Comparison): string | null {
  const op = FIELD_OPERATORS[operator];

  if (!op || !/^[A-Za-z_][\w.]*$/.test(key)) {
    return null;
  }

  return `${key} ${op} ${quoteFieldValue(value)}`;
}

const PROM_KEYWORDS = new Set([
  'and',
  'or',
  'unless',
  'by',
  'without',
  'on',
  'ignoring',
  'group_left',
  'group_right',
  'bool',
  'offset',
  'atan2',
  'inf',
  'nan',
]);
const PROM_LABEL_LISTS = new Set(['by', 'without', 'on', 'ignoring', 'group_left', 'group_right']);
// Aggregation operators may stand before `by (...)` rather than their own bracket.
const PROM_AGGREGATIONS = new Set([
  'sum',
  'avg',
  'min',
  'max',
  'count',
  'stddev',
  'stdvar',
  'topk',
  'bottomk',
  'quantile',
  'count_values',
  'group',
  'limitk',
  'limit_ratio',
]);
const PROM_OPERATORS: Record<string, string> = { '=': '=', '!=': '!=', '=~': '=~', '!~': '!~' };

function promMatcher({ key, operator, value }: Comparison): string | null {
  const op = PROM_OPERATORS[operator];

  if (!op || !/^[A-Za-z_][A-Za-z0-9_]*$/.test(key)) {
    return null;
  }

  return `${key}${op}"${value.replace(/\\/g, '\\\\').replace(/"/g, '\\"')}"`;
}

/** Where a string literal that opens at `start` ends, past its closing quote. */
function stringEnd(text: string, start: number): number {
  const quote = text[start];
  let index = start + 1;

  while (index < text.length) {
    if (text[index] === '\\' && quote !== '`') {
      index += 2;
      continue;
    }

    if (text[index] === quote) {
      return index + 1;
    }

    index += 1;
  }

  return text.length;
}

/** The braces of a selector with the matchers it lacks added. */
function mergeMatchers(braces: string, matchers: Array<{ key: string; text: string }>): string {
  const inner = braces.slice(1, -1).trim();
  const present = new Set([...inner.matchAll(/([A-Za-z_][A-Za-z0-9_]*)\s*(?:=~|!~|!=|=)/g)].map((match) => match[1]));
  const added = matchers.filter((matcher) => !present.has(matcher.key)).map((matcher) => matcher.text);

  return `{${[inner, ...added].filter(Boolean).join(', ')}}`;
}

/**
 * PromQL with matchers added to every selector that lacks their labels:
 * `rate(x[5m])` with `job="api"` is `rate(x{job="api"}[5m])`. Strings, ranges,
 * function names, keywords and the label lists of `by (...)` are left alone.
 */
export function addPromqlMatchers(expr: string, comparisons: Comparison[]): string {
  const matchers = comparisons
    .map((comparison) => ({ key: comparison.key, text: promMatcher(comparison) }))
    .filter((matcher): matcher is { key: string; text: string } => matcher.text !== null);

  if (matchers.length === 0) {
    return expr;
  }

  let output = '';
  let index = 0;
  let depth = 0;
  let labelListDepth = -1;
  let labelListNext = false;

  const nextVisible = (from: number) => {
    let at = from;

    while (at < expr.length && /\s/.test(expr[at])) {
      at += 1;
    }

    return expr[at];
  };

  while (index < expr.length) {
    const character = expr[index];

    if (character === '"' || character === "'" || character === '`') {
      const end = stringEnd(expr, index);
      output += expr.slice(index, end);
      index = end;
    } else if (character === '[') {
      const end = expr.indexOf(']', index);
      const stop = end < 0 ? expr.length : end + 1;
      output += expr.slice(index, stop);
      index = stop;
    } else if (character === '{') {
      let end = index + 1;

      while (end < expr.length && expr[end] !== '}') {
        end = expr[end] === '"' || expr[end] === "'" || expr[end] === '`' ? stringEnd(expr, end) : end + 1;
      }

      output += mergeMatchers(expr.slice(index, end + 1), matchers);
      index = end + 1;
    } else if (character === '(') {
      depth += 1;

      if (labelListNext) {
        labelListDepth = depth;
        labelListNext = false;
      }

      output += character;
      index += 1;
    } else if (character === ')') {
      if (depth === labelListDepth) {
        labelListDepth = -1;
      }

      depth -= 1;
      output += character;
      index += 1;
    } else if (/[0-9.]/.test(character)) {
      const number = /^[0-9.]+(?:[eE][+-]?[0-9]+)?[a-zA-Z]*/.exec(expr.slice(index))![0];
      output += number;
      index += number.length;
    } else if (/[A-Za-z_:]/.test(character)) {
      const word = /^[A-Za-z_:][A-Za-z0-9_:]*/.exec(expr.slice(index))![0];
      output += word;
      index += word.length;

      const lower = word.toLowerCase();
      const next = nextVisible(index);

      if (labelListDepth !== -1) {
        continue;
      }

      if (PROM_LABEL_LISTS.has(lower)) {
        labelListNext = next === '(';
        continue;
      }

      if (next === '(' || next === '{' || PROM_KEYWORDS.has(lower) || PROM_AGGREGATIONS.has(lower)) {
        continue;
      }

      output += mergeMatchers('{}', matchers);
    } else {
      output += character;
      index += 1;
    }
  }

  return output;
}

/** A multi-value variable in PromQL: a regex alternation, as `=~` reads it. */
export function formatPromqlVariable(value: string | string[]): string {
  if (typeof value === 'string') {
    return value;
  }

  if (value.length === 1) {
    return value[0];
  }

  return `(${value.map((item) => item.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('|')})`;
}

/** A multi-value variable in SQL: a list of string literals, as `IN (...)` reads it. */
export function formatSqlVariable(value: string | string[]): string {
  if (typeof value === 'string') {
    return value;
  }

  return value.map((item) => `'${item.replace(/'/g, "''")}'`).join(', ');
}

/** A multi-value variable in a field query: quoted words, as `field in (...)` reads them. */
export function formatFieldVariable(value: string | string[]): string {
  if (typeof value === 'string') {
    return value;
  }

  return value.map(quoteFieldValue).join(', ');
}
