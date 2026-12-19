// Isolated v1 regression. No scheduler, remote nodes or user configuration.
const fs = require('node:fs'),
  path = require('node:path'),
  os = require('node:os'),
  net = require('node:net')
const { once } = require('node:events')
const { spawn } = require('node:child_process')
const { chromium } = require('playwright')
const assert = require('node:assert/strict')
const temp = fs.mkdtempSync(path.join(os.tmpdir(), 'classic-'))
const dir = path.join(temp, 'dags')
const binary = path.resolve('blackdagger/bin/blackdagger')
const result = {
  sha256: require('node:crypto')
    .createHash('sha256')
    .update(fs.readFileSync(binary))
    .digest('hex'),
  status: 'FAIL',
  cases: [],
}
let app, browser, page
async function run() {
  fs.mkdirSync(dir)
  for (let n = 1; n <= 101; n++) {
    const name = 'sample-' + String(n).padStart(3, '0')
    fs.writeFileSync(
      path.join(dir, name + '.yaml'),
      'name: ' +
        name +
        '\nsteps:\n  - name: count\n    executor: jq\n    command: ".items | length"\n    script: |\n      {"items":[1,2,3]}\n',
    )
  }
  const server = net.createServer().listen(0, '127.0.0.1')
  await once(server, 'listening')
  const port = String(server.address().port)
  server.close()
  await once(server, 'close')
  const base = 'http://127.0.0.1:' + port + '/'
  app = spawn(binary, ['server', '--port', port, '--dags', dir], {
    cwd: temp,
    env: { HOME: temp, BLACKDAGGER_HOME: temp, TZ: 'UTC' },
    stdio: 'ignore',
  })
  browser = await chromium.launch({
    channel: 'chromium',
    args: [
      '--disable-background-networking',
      '--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1',
    ],
  })
  page = await browser.newPage({ viewport: { width: 1400, height: 900 } })
  page.setDefaultTimeout(7500)
  const requests = [],
    errors = []
  await page.route('**/*', (r) => {
    const u = new URL(r.request().url())
    if (!r.request().url().startsWith(base)) {
      errors.push('EXTERNAL')
      return r.abort()
    }
    if (u.pathname.endsWith('/dags')) requests.push(u.searchParams.get('page'))
    return r.continue()
  })
  page.on('pageerror', (e) => errors.push(e.name))
  for (let i = 0; i < 120; i++) {
    if (app.exitCode !== null) throw Error('STARTUP')
    if (
      await fetch(base, { redirect: 'manual' }).then(
        () => true,
        () => false,
      )
    )
      break
    await new Promise((r) => setTimeout(r, 100))
  }
  await page.goto(base)
  const text = (t) => page.getByText(t, { exact: true }).first()
  await text('101 workflows').waitFor()
  assert.ok(requests.includes('2'))
  assert.equal(await page.getByText('Terminal').count(), 0)
  const captures = {}
  async function capture(name) {
    const body = await page.locator('body').innerText()
    assert.ok(
      !/QA_PRIVATE|127\.0\.|localhost|https?:|@|\/Users\/|\/private\/|chrome-extension|BEGIN PRIVATE|[a-zA-Z]:\\/.test(
        body,
      ),
    )
    await page.evaluate(() => document.fonts.ready)
    captures[name] = await page.screenshot({ animations: 'disabled' })
  }
  result.cases.push('AllPages', 'NoTerminal')
  await page.locator('.brand img').evaluate((img) => img.decode())
  await page.evaluate(() => document.fonts.ready)
  const theme = await page.evaluate(() => ({
    background: getComputedStyle(document.querySelector('main'))
      .backgroundColor,
    menu: getComputedStyle(document.querySelector('.bd-side')).backgroundColor,
    brand: document.querySelector('.brand img')?.naturalWidth,
    surface: getComputedStyle(document.querySelector('.bar')).backgroundColor,
    font: document.fonts.check('16px "BD Inter"'),
  }))
  assert.deepEqual(theme, {
    background: 'rgb(23, 22, 23)',
    menu: 'rgb(18, 18, 18)',
    brand: 500,
    surface: 'rgb(51, 51, 51)',
    font: true,
  })
  result.cases.push('SharedTheme')
  const activeMenu = page.locator(
    'nav[aria-label=Workspace] a[aria-current=page]',
  )
  assert.equal(await activeMenu.innerText(), 'Dashboard')
  await text('101 not started').waitFor()
  await text('No runs to display today.').waitFor()
  result.cases.push('IdleCount')
  await capture('dashboard')
  await page.getByRole('link', { name: 'Next page' }).click()
  await page.locator('.list>a').filter({ hasText: 'sample-101' }).waitFor()
  assert.equal(await page.locator('.list>a').count(), 1)
  await page.getByRole('link', { name: 'Previous page' }).click()
  await page.locator('.list>a').filter({ hasText: 'sample-001' }).waitFor()
  result.cases.push('OverviewPagination')
  await page.locator('.stats .failed').click()
  await text('No workflows match this view.').waitFor()
  assert.equal(await page.locator('.breakdown .all b').innerText(), '101')
  await page.goBack()
  await page.locator('.list>a').first().waitFor()
  result.cases.push('OverviewFilter')
  await page.getByRole('link', { name: 'Timeline' }).click()
  await page.waitForFunction(
    () =>
      location.hash === '#timeline' &&
      document.querySelector('#timeline').getBoundingClientRect().top <
        innerHeight,
  )
  result.cases.push('TimelineLink')
  await page.getByRole('link', { name: 'DAGs', exact: true }).click()
  await page.locator('td').filter({ hasText: 'sample-001' }).first().waitFor()
  assert.equal(
    await page
      .locator('nav[aria-label=Workspace] a[aria-current=page]')
      .innerText(),
    'DAGs',
  )
  assert.equal(
    await text('sample-001').evaluate(
      (x) => getComputedStyle(x.closest('td')).color,
    ),
    'rgb(255, 254, 254)',
  )
  result.cases.push('List', 'VisibleNavigation')
  await capture('list')
  await page.setViewportSize({ width: 390, height: 844 })
  await page.getByRole('button', { name: 'Expand navigation' }).waitFor()
  await page.locator('#workspace-nav').waitFor({ state: 'hidden' })
  await page.getByRole('button', { name: 'Expand navigation' }).press('Enter')
  await page.locator('nav a').first().waitFor()
  await page
    .getByRole('button', { name: 'Collapse navigation' })
    .press('Escape')
  await page.locator('#workspace-nav').waitFor({ state: 'hidden' })
  assert.ok(
    await page.evaluate(
      () =>
        document.documentElement.scrollWidth <= innerWidth &&
        document.querySelector('main').scrollWidth <=
          document.querySelector('main').clientWidth,
    ),
  )
  result.cases.push('CompactLayout')
  await page.setViewportSize({ width: 1400, height: 900 })
  await page.getByRole('button', { name: 'Collapse navigation' }).waitFor()
  await text('sample-001').click()
  await page.getByRole('tab', { name: /spec/i }).first().waitFor()
  result.cases.push('Details')
  await page.getByRole('link', { name: 'DAGs', exact: true }).click()
  const action = async (label, answer) => {
    page.once('dialog', (d) => d.accept(answer))
    await page.getByRole('button', { name: label, exact: true }).click()
  }
  const rejection = new Promise((resolve, reject) => {
    page.once('dialog', async (prompt) => {
      page.once('dialog', async (warning) => {
        const msg = warning.message()
        await warning.dismiss()
        if (msg === 'File name cannot contain spaces or path separators')
          resolve()
        else reject(Error('Invalid guard'))
      })
      await prompt.accept('../invalid')
    })
  })
  await page.getByRole('button', { name: 'New', exact: true }).click()
  await Promise.race([
    rejection,
    require('node:timers/promises')
      .setTimeout(3000, 0, { ref: false })
      .then(() => {
        throw Error('Missing guard')
      }),
  ])
  result.cases.push('InvalidName')
  await action('New', 'sample-extra')
  await page.waitForURL('**/dags/sample-extra/spec')
  await page.getByRole('button', { name: 'Rename', exact: true }).waitFor()
  result.cases.push('New')
  await action('Rename', 'sample-copied')
  await page.waitForURL('**/dags/sample-copied')
  await page.getByRole('tab', { name: /spec/i }).first().click()
  await page.getByRole('button', { name: 'Delete', exact: true }).waitFor()
  result.cases.push('Rename')
  await action('Delete')
  await page.waitForURL('**/dags/')
  assert.equal(
    fs.readdirSync(dir).filter((x) => x.endsWith('.yaml')).length,
    101,
  )
  result.cases.push('Delete')
  await page.locator('nav a[data-key=search]').click()
  await page.waitForURL('**/search*')
  result.cases.push('Search')
  assert.deepEqual(errors, [])
  result.cases.push('LocalOnly')
  fs.mkdirSync('artifacts/classic', { recursive: true })
  for (const [name, data] of Object.entries(captures))
    fs.writeFileSync('artifacts/classic/' + name + '.png', data)
  result.status = 'PASS'
}
run()
  .catch(async (e) => {
    process.exitCode = 1
    result.failureCode = e.name
    console.log(
      e.message.slice(0, 200),
      page && (await page.locator('body').innerText()).slice(0, 300),
    )
  })
  .finally(async () => {
    if (browser) await browser.close()
    if (app && app.exitCode === null) {
      const exited = once(app, 'exit')
      app.kill()
      await exited
    }
    fs.rmSync(temp, { recursive: true, force: true })
    fs.writeFileSync(
      'artifacts/classic.json',
      JSON.stringify(result, null, 2) + '\n',
    )
    console.log(result)
  })
