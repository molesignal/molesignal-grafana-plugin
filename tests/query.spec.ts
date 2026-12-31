import { expect, test } from '@grafana/plugin-e2e';

const reachable = Boolean(process.env.MOLESIGNAL_TOKEN);

test('the query editor offers every query type', async ({ panelEditPage, readProvisionedDataSource }) => {
  const ds = await readProvisionedDataSource({ fileName: 'datasources.yml' });
  await panelEditPage.datasource.set(ds.name);

  const row = panelEditPage.getQueryEditorRow('A');

  for (const type of ['PromQL', 'SQL', 'Logs', 'Trace', 'Trace search', 'RED', 'Service graph']) {
    await expect(row.getByText(type, { exact: true })).toBeVisible();
  }
});

test('a logs query shows the stream picker', async ({ panelEditPage, readProvisionedDataSource }) => {
  const ds = await readProvisionedDataSource({ fileName: 'datasources.yml' });
  await panelEditPage.datasource.set(ds.name);

  const row = panelEditPage.getQueryEditorRow('A');
  await row.getByRole('radio', { name: 'Logs', exact: true }).check();

  // The label beside the picker: Grafana 12's Combobox does not put its aria-label on the input.
  await expect(row.getByText('Stream', { exact: true })).toBeVisible();
});

test('a PromQL query is answered by MoleSignal', async ({ panelEditPage, readProvisionedDataSource, page }) => {
  test.skip(!reachable, 'set MOLESIGNAL_URL and MOLESIGNAL_TOKEN to test against a MoleSignal');

  const ds = await readProvisionedDataSource({ fileName: 'datasources.yml' });
  await panelEditPage.datasource.set(ds.name);
  await panelEditPage.getQueryEditorRow('A').getByRole('code').click();
  await page.keyboard.type('count({__name__=~".+"})');

  await expect(panelEditPage.refreshPanel()).toBeOK();
});

test('a logs query draws log lines in Explore', async ({ explorePage, readProvisionedDataSource }) => {
  test.skip(!reachable, 'set MOLESIGNAL_URL and MOLESIGNAL_TOKEN to test against a MoleSignal');

  const ds = await readProvisionedDataSource({ fileName: 'datasources.yml' });
  await explorePage.datasource.set(ds.name);

  const row = explorePage.getQueryEditorRow('A');
  await row.getByRole('radio', { name: 'Logs', exact: true }).check();

  await expect(explorePage.runQuery()).toBeOK();
});
