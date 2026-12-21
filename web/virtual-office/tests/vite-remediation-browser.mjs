import assert from 'node:assert/strict';

// Uses only an admitted static fixture server; no Vite dev server or real DB.
export default async function verifyUpdatedBundle(page, origin, screenshots) {
  const errors = [];
  const external = [];
  page.on('pageerror', error => errors.push(error.message));
  page.on('request', request => { if (new URL(request.url()).origin !== origin) external.push(request.url()); });
  await page.setViewportSize({ width: 1440, height: 1000 });
  await page.goto(origin + '/#/office');
  await page.locator('.office-webgl[aria-busy=false] canvas').waitFor();
  assert.equal(await page.locator('canvas').evaluate(canvas => canvas.getContext('webgl2') !== null), true);
  const noah = page.locator('.agent-select').filter({ hasText: 'Noah' });
  await noah.focus(); await page.keyboard.press('Enter');
  assert.equal(await page.locator('.agent-inspector h2').innerText(), 'Noah');
  await page.getByRole('button', { name: 'Dark theme', exact: true }).click();
  await page.locator('.office-webgl[aria-busy=false] canvas').waitFor();
  assert.equal(await page.locator('.app-shell').getAttribute('data-theme'), 'dark');
  await page.getByRole('button', { name: '2D floor plan', exact: true }).click();
  await page.locator('svg.office-scene').waitFor();
  await page.getByRole('button', { name: '3D office', exact: true }).click();
  await page.locator('.office-webgl[aria-busy=false] canvas').waitFor();
  await page.screenshot({ path: screenshots.desktop, fullPage: true });
  await page.goto(origin + '/#/agents');
  await page.getByLabel('Search agents', { exact: true }).fill('Noah');
  assert.match(await page.locator('.result-count').innerText(), /1 of 8/);
  await page.getByRole('button', { name: 'Clear filters', exact: true }).click();
  assert.match(await page.locator('.result-count').innerText(), /8 of 8/);
  await page.goto(origin + '/#/tasks');
  await page.getByRole('heading', { name: 'Task Board', exact: true }).waitFor();
  assert.match(await page.locator('body').innerText(), /Synthetic data/);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto(origin + '/#/office');
  await page.locator('svg.office-scene').waitFor();
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth), false);
  await page.screenshot({ path: screenshots.mobile, fullPage: true });
  assert.deepEqual(errors, []);
  assert.deepEqual(external, []);
  return { status: 'PASS', realThreeWebGL: true, twoThreeToggle: true, keyboardSelection: true, theme: true, directoryFilter: true, taskBoard: true, mobileFallback: true, externalRequests: 0, backend: 'none; static fixture only' };
}
