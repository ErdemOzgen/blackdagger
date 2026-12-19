// Supplementary browser assertions. No traces or desktop captures.
const fs = require('node:fs'),
  path = require('node:path'),
  os = require('node:os')
const { chromium } = require('playwright')
const { spawn } = require('node:child_process')
const { once } = require('node:events')
const { createHash } = require('node:crypto')
const assert = require('node:assert/strict')
const binary = path.resolve('blackdagger/bin/management')
const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'qa-navigation-'))
const yaml = fs.readFileSync('plan/fixtures/success.yaml', 'utf8')
const history = [1, 2].map((n) => ({
  ID: 'run-' + n,
  Parent: n === 1 ? '' : 'run-1',
  At: '2026-01-01T10:00:00Z',
  State: 'failed',
  Attempt: n,
  Revision: 1,
  Output: ['public'],
}))
fs.writeFileSync(
  path.join(dir, 'workspace.json'),
  JSON.stringify({
    Schema: 2,
    Workflows: [
      {
        ID: 'demo',
        YAML: yaml,
        Project: 'Alpha',
        Revision: 1,
        History: history,
      },
    ],
  }),
)
const app = spawn(binary, ['-data', dir, '-no-browser', '-port', '0'], {
  env: { HOME: dir, TZ: 'UTC' },
  stdio: ['ignore', 'pipe', 'ignore'],
})
const result = {
  sha256: createHash('sha256').update(fs.readFileSync(binary)).digest('hex'),
  platform: process.platform + '-' + process.arch,
  cases: [],
}
let browser,
  requests = 0
async function test(id, work) {
  try {
    await work()
    result.cases.push({ id, status: 'PASS' })
  } catch (e) {
    result.cases.push({
      id,
      status: 'FAIL',
      failureCode:
        e.name === 'TimeoutError' ? 'WAIT_TIMEOUT' : 'ASSERTION_FAILED',
    })
    process.exitCode = 1
  }
}
async function run() {
  const [line] = await once(app.stdout, 'data', {
    signal: AbortSignal.timeout(10000),
  })
  const base = line.toString().match(/http:\/\/127\.0\.0\.1:\d+\//)[0]
  browser = await chromium.launch({
    channel: 'chromium',
    headless: true,
    args: [
      '--disable-background-networking',
      '--disable-sync',
      '--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1',
    ],
  })
  result.browser = browser.version()
  async function openWorkspace(locale) {
    const p = await browser.newPage({
      viewport: { width: 360, height: 720 },
      locale,
      timezoneId: 'UTC',
    })
    p.setDefaultTimeout(4000)
    await p.route('**/*', (r) => {
      if (r.request().url().startsWith(base)) return r.continue()
      requests++
      return r.abort()
    })
    await p.goto(base + '#overview')
    await p.locator('.stats').waitFor()
    return p
  }
  let p = await openWorkspace('en-US')
  const press = async (l) => l.press('Enter')
  const button = (name) => p.getByRole('button', { name, exact: true })
  await test('K10_Back', async () => {
    await press(p.locator('a[href="#overview/failed"]'))
    await p.locator('a[href="#overview/failed"][aria-current]').waitFor()
    await press(p.locator('.list a'))
    await p.locator('a[href="#editor/demo"]').waitFor()
    await p.goBack()
    await p.locator('a[href="#overview/failed"][aria-current]').waitFor()
    assert.match(await p.locator('#project').innerText(), /Alpha/)
  })
  await test('U02_parent_back', async () => {
    await p.goto(base + '#run/demo/run-2')
    await press(p.locator('a[href="#run/demo/run-1"]'))
    await p.getByRole('heading', { name: 'run-1', exact: true }).waitFor()
    await p.goBack()
    await p.getByRole('heading', { name: 'run-2', exact: true }).waitFor()
    assert.match(await p.locator('#view').innerText(), /Attempt 2 · history/)
  })
  await test('T01_keyboard', async () => {
    await press(button('Diagnostics'))
    assert.match(await p.locator('dialog p').innerText(), /run-2/)
    await press(button('Help'))
    await p.locator('dialog pre').filter({ hasText: 'health' }).waitFor()
    await p.keyboard.press('Escape')
    await p.waitForFunction(
      () =>
        !document.querySelector('dialog').open &&
        !document.querySelector('dialog pre').textContent,
    )
  })
  await test('U01_form', async () => {
    await p.goto(base + '#editor/demo')
    await p.getByLabel('Display name').fill('changed')
    const text = yaml.replace('qa-summary', 'changed')
    assert.equal(await p.locator('textarea').inputValue(), text)
    await press(button('Save'))
    await p.getByText('Revision 2').waitFor()
    await p.reload()
    assert.equal(await p.locator('textarea').inputValue(), text)
    assert.equal(await p.locator('.graph b').count(), 2)
  })
  for (const locale of ['en-US', 'tr-TR']) {
    if (locale !== 'en-US') {
      await p.close()
      p = await openWorkspace(locale)
    }
    await press(button('Expand navigation'))
    await p.locator('nav a').first().waitFor()
    for (const zoom of [1, 2]) {
      await p.evaluate((z) => (document.documentElement.style.zoom = z), zoom)
      for (const route of [
        'overview',
        'library',
        'inventory',
        'reports',
        'sources',
        'analysis',
        'connections',
      ]) {
        await test('K10_' + locale + '_' + zoom + '_' + route, async () => {
          const l = p.locator('nav a[href="#' + route + '"]')
          const title = {
            overview: 'Workflows',
            library: 'Library',
            inventory: 'Inventory',
            reports: 'Evidence',
            sources: 'Sources',
            analysis: 'Assistant',
            connections: 'Connections',
          }[route]
          assert.equal(await p.evaluate(() => navigator.language), locale)
          assert.equal(await p.locator('html').getAttribute('lang'), 'en')
          assert.equal(
            await p.locator('#lang, [aria-label="Change language"]').count(),
            0,
          )
          assert.equal(
            await l.innerText(),
            route === 'overview' ? 'Dashboard' : title,
          )
          await press(l)
          await p
            .getByRole('heading', { name: title, exact: true })
            .first()
            .waitFor()
          const status = await p.evaluate(() => {
            const controls = [
              ...document.querySelectorAll(
                'nav a,nav button,#view a,#view button,#view input,#view select',
              ),
            ]
            return (
              document.documentElement.scrollWidth <= innerWidth &&
              controls.every(
                (el) =>
                  el.offsetWidth > 0 &&
                  !!(
                    el.getAttribute('aria-label') ||
                    el.textContent.trim() ||
                    el.labels?.length
                  ),
              )
            )
          })
          assert.ok(status)
          await p.locator('#view').focus()
          await p.keyboard.press('Tab')
          assert.ok(
            await p.evaluate(() =>
              document.activeElement.matches('a,button,input'),
            ),
          )
        })
      }
    }
  }
  await test('Connections_narrow_keyboard', async () => {
    await p.keyboard.press('Tab')
    const select = p.getByLabel('Client')
    await select.focus()
    // Native select menus handle the first arrow differently across OSes.
    await p.keyboard.type('cl')
    assert.equal(await select.inputValue(), 'Claude Code')
    await p.locator('#view pre').filter({ hasText: 'claude mcp add' }).waitFor()
    await press(p.locator('#view summary'))
    await p.locator('.tool-names code').last().scrollIntoViewIfNeeded()
    assert.equal(await p.locator('.tool-names code').count(), 4)
    assert.ok(
      await p.evaluate(() => {
        const r = document
          .querySelector('.tool-names code:last-child')
          .getBoundingClientRect()
        return (
          r.left >= 0 &&
          r.right <= innerWidth &&
          r.top >= 0 &&
          r.bottom <= innerHeight &&
          document.documentElement.scrollWidth <= innerWidth
        )
      }),
    )
  })
  await test('local', async () => assert.equal(requests, 0))
}
run()
  .catch(() => {
    process.exitCode = 1
    result.failureCode = 'NAVIGATION_RUNNER'
  })
  .finally(async () => {
    if (browser) await browser.close()
    if (app.exitCode === null) {
      const exited = once(app, 'exit')
      app.kill('SIGTERM')
      await exited
    }
    fs.rmSync(dir, { recursive: true, force: true })
    fs.writeFileSync(
      'artifacts/navigation.json',
      JSON.stringify(result, null, 2) + '\n',
    )
    console.log(
      result.cases.length,
      result.cases.filter((c) => c.status !== 'PASS'),
    )
  })
