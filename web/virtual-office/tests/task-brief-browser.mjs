import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
export default async function demonstrate(page, origin, evidence) {
  const errors = []; const unexpected = [];
  page.on('pageerror', error => errors.push(error.message));
  page.on('request', request => { const url = new URL(request.url()); if (url.origin !== origin || url.pathname.startsWith('/api/')) unexpected.push(request.url()); });
  await page.addInitScript(() => {
    Storage.prototype.setItem = () => { throw Error('Unexpected browser persistence'); };
    window.fetch = () => { throw Error('Unexpected fetch'); };
    window.XMLHttpRequest = class { constructor() { throw Error('Unexpected XHR'); } };
  });
  await page.setViewportSize({ width: 1440, height: 1000 });
  await page.goto(origin + '/monitor.html#/task-brief');
  assert.equal(await page.getByLabel('Title', { exact: true }).count(), 0);
  await page.getByRole('link', { name: 'Open local Task Brief', exact: true }).click();
  assert.equal(new URL(page.url()).pathname, '/');
  assert.match(await page.locator('meta[http-equiv="Content-Security-Policy"]').getAttribute('content'), /connect-src 'none'/);
  assert.match(await page.locator('.workspace-tag').innerText(), /HUMAN INPUT/);
  assert.equal(await page.locator('.simulation-controls').count(), 0);
  await page.getByRole('button', { name: 'Validate and export' }).click();
  await page.getByRole('alert').waitFor();
  assert.equal(await page.getByRole('alert').evaluate(node => document.activeElement === node), true);
  const values = { Title: 'NEXORA topshiriq hujjati — 日本語 Русский', Objective: 'Foydalanuvchi topshirig‘ini saqlash.\n<script>window.pwned=true</script>', 'In scope': 'Keyboard editor\nJSON round trip', 'Out of scope': 'Model execution', 'Constraints (optional)': 'No DB or Docker', 'Criterion AC-01': 'Preserve every literal character', 'Verification AC-01': 'Export, reload, import and compare' };
  for (const [label, value] of Object.entries(values)) {
    await page.getByLabel(label, { exact: true }).focus(); await page.keyboard.insertText(value);
  }
  assert.match(await page.locator('.task-brief').innerText(), /Meets document rules/);
  await page.getByRole('button', { name: 'Add criterion' }).focus(); await page.keyboard.press('Enter');
  await page.getByLabel('Criterion AC-02', { exact: true }).fill('Second criterion');
  await page.getByLabel('Verification AC-02', { exact: true }).fill('Explicit inspection');
  await page.getByRole('button', { name: 'Remove AC-02', exact: true }).click();
  const expected = JSON.parse(await page.locator('.task-brief pre').innerText());
  const downloading = page.waitForEvent('download');
  await page.getByRole('button', { name: 'Validate and export' }).focus(); await page.keyboard.press('Enter');
  const download = await downloading; assert.equal(download.suggestedFilename(), 'nexora-task-brief-v1.json');
  await download.saveAs(evidence + '/nexora-task-brief-v1.json');
  const bytes = await readFile(evidence + '/nexora-task-brief-v1.json'); assert.deepEqual(JSON.parse(bytes), expected);
  assert.equal(await page.evaluate(() => window.pwned), undefined);
  await page.screenshot({ path: evidence + '/desktop.png', fullPage: true });
  const importFile = page.getByLabel('Import JSON', { exact: true });
  for (const [name, buffer, expectedError] of [
    ['invalid.json', Buffer.from('{"title":"a","title":"b"}'), /duplicate key/],
    ['invalid-utf8.json', Buffer.from([0xc3,0x28]), /UTF-8/],
    ['oversize.json', Buffer.alloc(65537, 32), /64 KiB/],
  ]) {
    await importFile.setInputFiles({ name, mimeType: 'application/json', buffer });
    await page.getByRole('alert').waitFor(); assert.match(await page.getByRole('alert').innerText(), expectedError);
    assert.deepEqual(JSON.parse(await page.locator('.task-brief pre').innerText()), expected);
  }
  // Reset is a destructive edit only after explicit browser confirmation.
  page.once('dialog', dialog => dialog.dismiss()); await page.getByRole('button', { name: 'Reset draft' }).click();
  assert.deepEqual(JSON.parse(await page.locator('.task-brief pre').innerText()), expected);
  page.once('dialog', dialog => dialog.accept()); await page.getByRole('button', { name: 'Reset draft' }).click();
  assert.equal(await page.getByLabel('Title', { exact: true }).inputValue(), '');
  await page.reload(); await importFile.setInputFiles(evidence + '/nexora-task-brief-v1.json');
  await page.getByText('Imported locally. Export to keep subsequent edits.', { exact: true }).waitFor();
  assert.deepEqual(JSON.parse(await page.locator('.task-brief pre').innerText()), expected);
  const second = page.waitForEvent('download'); await page.getByRole('button', { name: 'Validate and export' }).click();
  const secondDownload = await second; assert.deepEqual(await readFile(await secondDownload.path()), bytes);
  page.once('dialog', dialog => dialog.dismiss()); await importFile.setInputFiles({ name:'replacement.json', mimeType:'application/json', buffer: Buffer.from(JSON.stringify({ ...expected, title:'Replacement' })) });
  await page.waitForFunction(() => !document.querySelector('input[type=file]').disabled);
  assert.deepEqual(JSON.parse(await page.locator('.task-brief pre').innerText()), expected);
  page.once('dialog', dialog => dialog.accept()); await importFile.setInputFiles({ name:'replacement.json', mimeType:'application/json', buffer: Buffer.from(JSON.stringify({ ...expected, title:'Replacement' })) });
  await page.waitForFunction(() => document.querySelector('.task-brief input:not([type=file])').value === 'Replacement');
  await page.setViewportSize({ width: 390, height: 844 });
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth), false);
  await page.screenshot({ path: evidence + '/mobile.png', fullPage: true });
  await page.evaluate(() => location.hash = '/agents');
  await page.getByRole('heading', { name: 'Agent Directory', exact: true }).waitFor();
  await page.evaluate(() => location.hash = '/task-brief');
  await page.getByRole('heading', { name: 'Task Brief', exact: true }).waitFor();
  assert.equal(await page.getByLabel('Title', { exact: true }).inputValue(), '');
  assert.deepEqual(errors, []); assert.deepEqual(unexpected, []);
  assert.deepEqual(await page.evaluate(() => [localStorage.length,sessionStorage.length,document.cookie]), [0,0,'']);
  return { status:'PASS', keyboardEntry:true, deterministicDownloadRoundTrip:true, invalidImportPreservesDraft:true, resetAndReplacementConfirm:true, mobileNoOverflow:true, routeExitClears:true, pageErrors:errors, unexpectedRequests:unexpected, backendCalls:0 };
}
