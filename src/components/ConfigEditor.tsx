import React from 'react';
import { DataSourcePluginOptionsEditorProps } from '@grafana/data';
import { t, Trans } from '@grafana/i18n';
import { config } from '@grafana/runtime';
import {
  Button,
  Divider,
  Field,
  FieldSet,
  Input,
  SecretInput,
  SecureSocksProxySettings,
  Stack,
  Switch,
  TextArea,
} from '@grafana/ui';

import { MoleSignalOptions, MoleSignalSecureOptions } from '../types';

type Props = DataSourcePluginOptionsEditorProps<MoleSignalOptions, MoleSignalSecureOptions>;

// What the inputs show before they hold anything: addresses, names and defaults, not prose.
const EXAMPLES = {
  url: 'https://molesignal.example.com',
  token: 'mspat-…',
  certificate: '-----BEGIN CERTIFICATE-----',
  stream: 'default',
  message: 'message',
  level: 'level',
  trace: 'trace_id',
  scrape: '15s',
  clusters: 'local, eu-west',
  timeout: '60',
  concurrency: '10',
};

type TlsOptions = MoleSignalOptions & { tlsSkipVerify?: boolean; tlsAuthWithCACert?: boolean };
type TlsSecureOptions = MoleSignalSecureOptions & { tlsCACert?: string };

/**
 * The address of MoleSignal and a token of a service account, then the
 * defaults the queries use. The token is kept encrypted on the Grafana
 * server and never reaches a browser.
 */
export function ConfigEditor({ options, onOptionsChange }: Props) {
  const jsonData = options.jsonData as TlsOptions;
  const secure = (options.secureJsonData ?? {}) as TlsSecureOptions;
  const fields = options.secureJsonFields ?? {};

  const setJson = (patch: Partial<TlsOptions>) => onOptionsChange({ ...options, jsonData: { ...jsonData, ...patch } });
  const setSecure = (patch: Partial<TlsSecureOptions>) =>
    onOptionsChange({ ...options, secureJsonData: { ...secure, ...patch } });
  const resetSecure = (key: keyof TlsSecureOptions) =>
    onOptionsChange({
      ...options,
      secureJsonFields: { ...fields, [key]: false },
      secureJsonData: { ...secure, [key]: '' },
    });
  const text = (key: keyof MoleSignalOptions) => (event: React.ChangeEvent<HTMLInputElement>) =>
    setJson({ [key]: event.currentTarget.value });
  const number = (key: keyof MoleSignalOptions) => (event: React.ChangeEvent<HTMLInputElement>) =>
    setJson({ [key]: Number(event.currentTarget.value) || undefined });

  return (
    <Stack direction="column" gap={2}>
      <FieldSet label={t('config.connection.title', 'Connection')}>
        <Field
          label={t('config.url.label', 'URL')}
          description={t('config.url.description', 'The address of MoleSignal, such as https://molesignal.example.com.')}
          required
        >
          <Input
            width={60}
            placeholder={EXAMPLES.url}
            value={options.url}
            onChange={(event) => onOptionsChange({ ...options, url: event.currentTarget.value })}
          />
        </Field>
        <Field
          label={t('config.token.label', 'API token')}
          description={
            <Trans i18nKey="config.token.description">
              In MoleSignal, open Identity &amp; Access → Service accounts, create an account for Grafana with the Viewer
              role, and paste its token.
            </Trans>
          }
          required
        >
          <SecretInput
            width={60}
            placeholder={EXAMPLES.token}
            isConfigured={Boolean(fields.apiToken)}
            value={secure.apiToken ?? ''}
            onChange={(event) => setSecure({ apiToken: event.currentTarget.value })}
            onReset={() => resetSecure('apiToken')}
          />
        </Field>
        <Field
          label={t('config.tls.skip', 'Skip TLS certificate verification')}
          description={t('config.tls.skip-description', 'Only for a test instance with a self-signed certificate.')}
        >
          <Switch value={Boolean(jsonData.tlsSkipVerify)} onChange={() => setJson({ tlsSkipVerify: !jsonData.tlsSkipVerify })} />
        </Field>
        <Field label={t('config.tls.ca', 'CA certificate')} description={t('config.tls.ca-description', 'The certificate authority MoleSignal\'s certificate is signed by, in PEM.')}>
          <Stack direction="column" gap={1}>
            <Switch
              value={Boolean(jsonData.tlsAuthWithCACert)}
              onChange={() => setJson({ tlsAuthWithCACert: !jsonData.tlsAuthWithCACert })}
            />
            {jsonData.tlsAuthWithCACert &&
              (fields.tlsCACert ? (
                <Button variant="secondary" size="sm" onClick={() => resetSecure('tlsCACert')}>
                  {t('config.tls.ca-reset', 'Replace the configured certificate')}
                </Button>
              ) : (
                <TextArea
                  rows={5}
                  placeholder={EXAMPLES.certificate}
                  value={secure.tlsCACert ?? ''}
                  onChange={(event) => setSecure({ tlsCACert: event.currentTarget.value })}
                />
              ))}
          </Stack>
        </Field>
        {config.secureSocksDSProxyEnabled && <SecureSocksProxySettings options={options} onOptionsChange={onOptionsChange} />}
      </FieldSet>

      <Divider />

      <FieldSet label={t('config.queries.title', 'Queries')}>
        <Field label={t('config.logs-stream.label', 'Logs stream')} description={t('config.logs-stream.description', 'The stream a new logs query starts on, and Explore\'s ad hoc filters read.')}>
          <Input width={40} placeholder={EXAMPLES.stream} value={jsonData.logsStream ?? ''} onChange={text('logsStream')} />
        </Field>
        <Field
          label={t('config.fields.label', 'Log fields')}
          description={t('config.fields.description', 'The fields holding the line, its level and its trace, as the stream names them.')}
        >
          <Stack gap={1}>
            <Input width={20} prefix={t('config.fields.message', 'Line')} placeholder={EXAMPLES.message} value={jsonData.logMessageField ?? ''} onChange={text('logMessageField')} />
            <Input width={20} prefix={t('config.fields.level', 'Level')} placeholder={EXAMPLES.level} value={jsonData.logLevelField ?? ''} onChange={text('logLevelField')} />
            <Input width={22} prefix={t('config.fields.trace', 'Trace')} placeholder={EXAMPLES.trace} value={jsonData.traceIdField ?? ''} onChange={text('traceIdField')} />
          </Stack>
        </Field>
        <Field
          label={t('config.scrape.label', 'Scrape interval')}
          description={t('config.scrape.description', 'How often metrics arrive. $__rate_interval is four of them at least.')}
        >
          <Input width={12} placeholder={EXAMPLES.scrape} value={jsonData.scrapeInterval ?? ''} onChange={text('scrapeInterval')} />
        </Field>
        <Field
          label={t('config.clusters.label', 'Federated clusters')}
          description={t('config.clusters.description', 'Clusters every SQL and PromQL query reaches, comma separated; this cluster alone when empty.')}
        >
          <Input width={40} placeholder={EXAMPLES.clusters} value={jsonData.clusters ?? ''} onChange={text('clusters')} />
        </Field>
        <Field label={t('config.web-url.label', 'MoleSignal web address')} description={t('config.web-url.description', 'Where "Open in MoleSignal" links lead; the URL above when empty.')}>
          <Input width={60} placeholder={options.url || EXAMPLES.url} value={jsonData.webUrl ?? ''} onChange={text('webUrl')} />
        </Field>
        <Stack gap={2}>
          <Field label={t('config.timeout.label', 'Timeout (seconds)')}>
            <Input type="number" width={12} placeholder={EXAMPLES.timeout} value={jsonData.timeoutSeconds ?? ''} onChange={number('timeoutSeconds')} />
          </Field>
          <Field label={t('config.concurrency.label', 'Queries at once')}>
            <Input type="number" width={12} placeholder={EXAMPLES.concurrency} value={jsonData.maxConcurrent ?? ''} onChange={number('maxConcurrent')} />
          </Field>
        </Stack>
      </FieldSet>
    </Stack>
  );
}
