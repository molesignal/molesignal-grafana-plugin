import { expect, test } from '@grafana/plugin-e2e';

import { MoleSignalOptions, MoleSignalSecureOptions } from '../src/types';

// A real MoleSignal is reached only when the run is given a token for it.
const reachable = Boolean(process.env.MOLESIGNAL_TOKEN);

test('the config page asks for the address and a token', async ({ createDataSourceConfigPage, page }) => {
  await createDataSourceConfigPage({ type: 'molesignal-datasource' });

  await expect(page.getByPlaceholder('https://molesignal.example.com').first()).toBeVisible();
  await expect(page.getByPlaceholder('mspat-…')).toBeVisible();
});

test('Save & test says what is missing', async ({ createDataSourceConfigPage, page }) => {
  const configPage = await createDataSourceConfigPage({ type: 'molesignal-datasource' });

  await page.getByPlaceholder('https://molesignal.example.com').first().fill('http://localhost:5080');
  await expect(configPage.saveAndTest()).not.toBeOK();
  await expect(configPage).toHaveAlert('error', { hasText: 'token' });
});

test('Save & test reaches MoleSignal', async ({ createDataSourceConfigPage, readProvisionedDataSource, page }) => {
  test.skip(!reachable, 'set MOLESIGNAL_URL and MOLESIGNAL_TOKEN to test against a MoleSignal');

  const ds = await readProvisionedDataSource<MoleSignalOptions, MoleSignalSecureOptions>({ fileName: 'datasources.yml' });
  const configPage = await createDataSourceConfigPage({ type: ds.type });

  await page.getByPlaceholder('https://molesignal.example.com').first().fill(process.env.MOLESIGNAL_URL ?? '');
  await page.getByPlaceholder('mspat-…').fill(process.env.MOLESIGNAL_TOKEN ?? '');
  await expect(configPage.saveAndTest()).toBeOK();
  await expect(configPage).toHaveAlert('success', { hasText: 'Connected to MoleSignal' });
});
