import assert from 'node:assert/strict';

// Called with an existing admitted browser/page and an explicitly owner-issued
// pairing code. Never logs secrets, installs packages or launches inference.
export default async function runMonitorBrowser(page, origin, options) {
  const external = [];
  const errors = [];
  page.on('request', request => { if (new URL(request.url()).origin !== origin) external.push(request.url()); });
  page.on('pageerror', error => errors.push(error.message));
  await page.setViewportSize({ width: 1440, height: 1000 });
  await page.goto(origin + '/monitor.html#/runs');
  await page.getByRole('heading', { name: 'Run Monitor', exact: true }).waitFor();
  assert.equal(await page.getByText('Demo workspace · Synthetic data · No operations performed', { exact: true }).count(), 0);
  const input = page.getByLabel('Owner-issued pairing code', { exact: true });
  await input.fill(options.pairingCode);
  await input.press('Tab');
  await page.getByRole('button', { name: 'Pair read-only session', exact: true }).press('Enter');
  await page.getByRole('status').filter({ hasText: /^Observed$/ }).waitFor();
  assert.match(await page.getByRole('definition').allTextContents().then(v => v.join('\n')), /Succeeded/);
  assert.equal(await page.locator('pre').innerText(), 'NEXORA_R1_READY');
  assert.equal(await input.count(), 0);
  assert.equal(await page.evaluate(() => localStorage.length + sessionStorage.length), 0);
  assert.equal(await page.evaluate(() => document.cookie), '');
  await page.screenshot({ path: options.desktopScreenshot, fullPage: true });
  await page.setViewportSize({ width: 390, height: 844 });
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth), false);
  await page.screenshot({ path: options.mobileScreenshot, fullPage: true });
  if (options.revokeRead) {
    await options.revokeRead();
    await page.getByRole('status').filter({ hasText: /Read access denied/ }).waitFor({ timeout: 12000 });
    assert.equal(await page.locator('pre').count(), 0);
  }
  await page.goto(origin + '/#/office');
  await page.getByRole('heading', { name: /Virtual Office/ }).waitFor();
  assert.match(await page.locator('body').innerText(), /Synthetic data/);
  await page.goto(origin + '/monitor.html#/runs');
  await input.waitFor();
  assert.equal(await page.locator('pre').count(), 0);
  assert.deepEqual(external, []);
  assert.deepEqual(errors, []);
  return { status: 'PASS', actualOwnerRead: true, keyboardPairing: true, desktopMobile: true, noStorageOrCookies: true, protectedDataCleared: true, syntheticRoutePreserved: true, externalRequests: 0 };
}

// Browser fault cases use injected API responses, separate from the actual-owner
// journey above. They establish presentation/clearing behavior, not DB authority.
export async function checkRunMonitorFaults(browser, origin) {
  const results = [];
  for (const mode of ['inert text', 'visibility', 'malformed', 'unavailable', 'expiry']) {
    const context = await browser.newContext({ reducedMotion: 'reduce' });
    const page = await context.newPage();
    let reads = 0;
    const text = '<img src=x onerror="window.nexoraInjected=true">';
    const envelope = () => ({ version: 1, code: 'OK', run: {
      parent_run: `run_${'a'.repeat(32)}`, child_run: `run_${'b'.repeat(32)}`,
      state: 'Finished', outcome: 'Succeeded', effect: 'response_observed',
      input_tokens: 1, output_tokens: 2, text, observed_at: new Date().toISOString(),
    } });
    await page.route(origin + '/api/pair', route => route.fulfill({ contentType: 'application/json', body: JSON.stringify({
      version: 1, code: 'PAIRED', session_token: '2'.repeat(64), expires_at: new Date(Date.now() + (mode === 'expiry' ? 2500 : 300000)).toISOString(),
    }) }));
    await page.route(origin + '/api/run', route => {
      reads++;
      if (reads > 1 && mode === 'malformed') return route.fulfill({ contentType: 'application/json', body: JSON.stringify({ version: 2, code: 'OK', run: envelope().run }) });
      if (reads > 1 && mode === 'unavailable') return route.fulfill({ status: 503, contentType: 'application/json', body: JSON.stringify({ version: 1, code: 'UNAVAILABLE', run: null }) });
      return route.fulfill({ contentType: 'application/json', body: JSON.stringify(envelope()) });
    });
    try {
      await page.goto(origin + '/monitor.html#/runs');
      await page.getByLabel('Owner-issued pairing code').fill('1'.repeat(64));
      await page.getByRole('button', { name: 'Pair read-only session', exact: true }).click();
      await page.getByRole('status').filter({ hasText: /^Observed$/ }).waitFor();
      assert.equal(await page.locator('pre').innerText(), text);
      assert.equal(await page.locator('pre img').count(), 0);
      assert.equal(await page.evaluate(() => window.nexoraInjected === true), false);
      if (mode === 'visibility') {
        // Dispatching the real visibility event with a hidden document fixture
        // tests the handler without relying on headless window-manager behavior.
        await page.evaluate(() => { Object.defineProperty(document, 'hidden', { configurable: true, value: true }); document.dispatchEvent(new Event('visibilitychange')); });
        await page.getByRole('status').filter({ hasText: /Page inactive/ }).waitFor();
      } else if (mode === 'malformed') await page.getByRole('status').filter({ hasText: /Invalid response/ }).waitFor({ timeout: 10000 });
      else if (mode === 'unavailable') await page.getByRole('status').filter({ hasText: /Backend unavailable/ }).waitFor({ timeout: 10000 });
      else if (mode === 'expiry') await page.getByRole('status').filter({ hasText: /Session expired/ }).waitFor({ timeout: 6000 });
      if (mode !== 'inert text') assert.equal(await page.locator('pre').count(), 0);
      assert.equal(await page.evaluate(() => localStorage.length + sessionStorage.length), 0);
      results.push({ mode, status: 'PASS', injectedApiOnly: true });
    } finally { await context.close(); }
  }
  return results;
}
