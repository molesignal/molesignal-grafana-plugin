import { DataSourcePlugin } from '@grafana/data';
import { initPluginTranslations } from '@grafana/i18n';
import pluginJson from 'plugin.json';

import { ConfigEditor } from './components/ConfigEditor';
import { QueryEditor } from './components/QueryEditor';
import { DataSource } from './datasource';
import { MoleSignalOptions, MoleSignalQuery, MoleSignalSecureOptions } from './types';

await initPluginTranslations(pluginJson.id);

export const plugin = new DataSourcePlugin<DataSource, MoleSignalQuery, MoleSignalOptions, MoleSignalSecureOptions>(
  DataSource
)
  .setConfigEditor(ConfigEditor)
  .setQueryEditor(QueryEditor);
