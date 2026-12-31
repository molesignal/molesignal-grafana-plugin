import {
  addPromqlMatchers,
  andFieldClause,
  fieldClause,
  formatFieldVariable,
  formatPromqlVariable,
  formatSqlVariable,
  hasTopLevelOr,
  quoteFieldValue,
} from './queryText';

const job = { key: 'job', operator: '=', value: 'api' };

describe('addPromqlMatchers', () => {
  it('adds matchers to a bare selector and inside a range', () => {
    expect(addPromqlMatchers('up', [job])).toBe('up{job="api"}');
    expect(addPromqlMatchers('rate(http_requests_total[5m])', [job])).toBe('rate(http_requests_total{job="api"}[5m])');
  });

  it('merges into existing braces without repeating a label', () => {
    expect(addPromqlMatchers('up{instance="a"}', [job])).toBe('up{instance="a", job="api"}');
    expect(addPromqlMatchers('up{job="web"}', [job])).toBe('up{job="web"}');
  });

  it('leaves functions, keywords, label lists and strings alone', () => {
    expect(addPromqlMatchers('sum by (service) (rate(x[1m]))', [job])).toBe('sum by (service) (rate(x{job="api"}[1m]))');
    expect(addPromqlMatchers('sum(rate(x[1m])) without (pod)', [job])).toBe('sum(rate(x{job="api"}[1m])) without (pod)');
    expect(addPromqlMatchers('a / on(instance) group_left b', [job])).toBe('a{job="api"} / on(instance) group_left b{job="api"}');
    expect(addPromqlMatchers('label_replace(up, "dst", "$1", "src", "(.*)")', [job])).toBe(
      'label_replace(up{job="api"}, "dst", "$1", "src", "(.*)")'
    );
    expect(addPromqlMatchers('x offset 5m', [job])).toBe('x{job="api"} offset 5m');
  });

  it('escapes the value and skips operators PromQL has no word for', () => {
    expect(addPromqlMatchers('up', [{ key: 'path', operator: '=', value: 'a"b' }])).toBe('up{path="a\\"b"}');
    expect(addPromqlMatchers('up', [{ key: 'n', operator: '>', value: '1' }])).toBe('up');
  });
});

describe('field query clauses', () => {
  it('quotes values with their escapes', () => {
    expect(quoteFieldValue("it's")).toBe("'it\\'s'");
    expect(quoteFieldValue('a\\b\nc')).toBe("'a\\\\b\\nc'");
  });

  it('writes a comparison, and nothing for an operator it has no word for', () => {
    expect(fieldClause({ key: 'service.name', operator: '!=', value: 'api' })).toBe("service.name != 'api'");
    expect(fieldClause({ key: 'level', operator: '=~', value: 'err.*' })).toBeNull();
  });

  it('narrows a query with alternatives as a whole', () => {
    expect(andFieldClause('', "level = 'error'")).toBe("level = 'error'");
    expect(andFieldClause('timeout', "level = 'error'")).toBe("timeout AND level = 'error'");
    expect(andFieldClause('a = 1 OR b = 2', 'c = 3')).toBe('(a = 1 OR b = 2) AND c = 3');
    expect(andFieldClause("message contains 'x or y'", 'c = 3')).toBe("message contains 'x or y' AND c = 3");
  });

  it('finds an OR only outside quotes and brackets', () => {
    expect(hasTopLevelOr('a = 1 or b = 2')).toBe(true);
    expect(hasTopLevelOr("(a = 1 OR b = 2) AND c = 'x OR y'")).toBe(false);
    expect(hasTopLevelOr('ORDER = 1')).toBe(false);
  });
});

describe('template variables', () => {
  it('formats multiple values the way each language reads a list', () => {
    expect(formatPromqlVariable(['a.b', 'c'])).toBe('(a\\.b|c)');
    expect(formatSqlVariable(["o'k", 'b'])).toBe("'o''k', 'b'");
    expect(formatFieldVariable(['a', 'b'])).toBe("'a', 'b'");
  });

  it('leaves a single value as it is', () => {
    expect(formatPromqlVariable('api')).toBe('api');
    expect(formatSqlVariable('api')).toBe('api');
    expect(formatFieldVariable(['api'])).toBe("'api'");
  });
});
