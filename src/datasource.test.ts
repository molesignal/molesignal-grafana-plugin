import { CoreApp, DataSourceInstanceSettings, SupplementaryQueryType } from '@grafana/data';

import { DataSource } from './datasource';
import { MoleSignalOptions, MoleSignalQuery } from './types';

jest.mock('@grafana/runtime', () => ({
  ...jest.requireActual('@grafana/runtime'),
  getTemplateSrv: () => ({
    replace: (text: string, _vars?: unknown, format?: (value: string | string[]) => string) =>
      text.replace('$service', format ? format(['api', 'web']) : 'api'),
  }),
}));

function datasource(): DataSource {
  return new DataSource({
    id: 1,
    uid: 'ms',
    name: 'MoleSignal',
    type: 'molesignal-datasource',
    jsonData: { logsStream: 'app' },
    meta: {},
    access: 'proxy',
    readOnly: false,
  } as unknown as DataSourceInstanceSettings<MoleSignalOptions>);
}

const filters = [{ key: 'env', operator: '=', value: 'prod' }];

describe('DataSource', () => {
  it('runs a query only when it says enough', () => {
    const ds = datasource();

    expect(ds.filterQuery({ refId: 'A', queryType: 'promql', expr: '' })).toBe(false);
    expect(ds.filterQuery({ refId: 'A', queryType: 'trace', traceId: 'abc' })).toBe(true);
    expect(ds.filterQuery({ refId: 'A', queryType: 'logs', expr: '' })).toBe(true);
    expect(ds.filterQuery({ refId: 'A', queryType: 'promql', expr: 'up', hide: true })).toBe(false);
  });

  it('writes ad hoc filters in the language of the query', () => {
    const ds = datasource();
    const promql = ds.applyTemplateVariables({ refId: 'A', queryType: 'promql', expr: 'rate(x[5m])' }, {}, filters);
    const logs = ds.applyTemplateVariables({ refId: 'A', queryType: 'logs', expr: 'timeout' }, {}, filters);
    const sql = ds.applyTemplateVariables({ refId: 'A', queryType: 'sql', expr: 'SELECT 1' }, {}, filters);

    expect(promql.expr).toBe('rate(x{env="prod"}[5m])');
    expect(logs.expr).toBe("timeout AND env = 'prod'");
    expect(sql.expr).toBe('SELECT 1');
  });

  it('formats a multi-value variable for each language', () => {
    const ds = datasource();

    expect(ds.applyTemplateVariables({ refId: 'A', queryType: 'promql', expr: 'up{svc=~"$service"}' }, {}).expr).toBe(
      'up{svc=~"(api|web)"}'
    );
    expect(ds.applyTemplateVariables({ refId: 'A', queryType: 'trace_search', expr: 'service.name in ($service)' }, {}).expr).toBe(
      "service.name in ('api', 'web')"
    );
  });

  it('counts a logs query in bars for the log volume', () => {
    const ds = datasource();
    const logs: MoleSignalQuery = { refId: 'A', queryType: 'logs', expr: 'timeout', stream: 'app' };

    expect(ds.getSupplementaryQuery({ type: SupplementaryQueryType.LogsVolume }, logs)).toEqual({
      ...logs,
      refId: 'log-volume-A',
      queryType: 'logs_volume',
    });
    expect(ds.getSupplementaryQuery({ type: SupplementaryQueryType.LogsVolume }, { refId: 'B', queryType: 'promql' })).toBeUndefined();
  });

  it('filters for and out a value from a line', () => {
    const ds = datasource();
    const query: MoleSignalQuery = { refId: 'A', queryType: 'logs', expr: 'a = 1 OR b = 2' };

    expect(ds.modifyQuery(query, { type: 'ADD_FILTER_OUT', options: { key: 'level', value: 'debug' } }).expr).toBe(
      "(a = 1 OR b = 2) AND level != 'debug'"
    );
  });

  it('opens Explore on the logs stream', () => {
    expect(datasource().getDefaultQuery(CoreApp.Explore)).toEqual({ queryType: 'logs', expr: '', stream: 'app' });
    expect(datasource().getDefaultQuery(CoreApp.Dashboard)).toEqual({ queryType: 'promql', expr: '' });
  });
});
