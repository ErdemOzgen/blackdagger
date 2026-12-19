// Launch both real products against the same immutable local template set.
// Only component regions with identical semantics are compared pixel for pixel.
const assert = require('node:assert/strict')
const fs = require('fs'),
  path = require('path'),
  os = require('os'),
  net = require('net'),
  { once } = require('events'),
  { spawn } = require('child_process'),
  crypto = require('crypto')
const { chromium } = require('playwright')
const folder = path.resolve('artifacts/comparison')
fs.mkdirSync(folder, { recursive: true })
const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'bd-ui-demo-'))
const lib = JSON.parse(
  fs.readFileSync('blackdagger/internal/management/library.json'),
)
  .filter((f) => f.mode !== 'actions')
  .sort((a, b) => a.id.localeCompare(b.id))
const dags = path.join(tmp, 'dags'),
  dir = path.join(tmp, 'workspace')
fs.mkdirSync(dags)
fs.mkdirSync(dir)
for (const f of lib) {
  if (
    !/^[a-z-]+$/.test(f.id) ||
    crypto.createHash('sha256').update(f.yaml).digest('hex') !== f.sha256
  )
    throw Error('template')
  fs.writeFileSync(path.join(dags, f.id + '.yaml'), f.yaml)
}
fs.writeFileSync(
  path.join(dir, 'workspace.json'),
  JSON.stringify({
    Schema: 2,
    Workflows: lib.map((f) => ({
      ID: f.id,
      Project: 'Alpha',
      YAML: f.yaml,
      Revision: 1,
      History: [],
    })),
    Reports: {},
    Tasks: {},
  }),
)
const servers = []
const start = (name, args) => {
  const child = spawn(path.resolve('blackdagger/bin/' + name), args, {
    cwd: tmp,
    env: {
      HOME: tmp,
      TZ: 'UTC',
      BLACKDAGGER_HOME: tmp,
      BLACKDAGGER_SKIP_INITIAL_DAG_PULLS: 'true',
    },
    stdio: ['ignore', 'pipe', 'ignore'],
  })
  servers.push(child)
  return child
}
let browser

const sha = (data) => crypto.createHash('sha256').update(data).digest('hex')
const report = {
  status: 'FAIL',
  builds: Object.fromEntries(
    ['blackdagger', 'management'].map((n) => [
      n,
      sha(fs.readFileSync('blackdagger/bin/' + n)),
    ]),
  ),
  comparisons: [],
  captures: {},
  cases: [],
}
const errors = []
async function run() {
  const socket = net.createServer().listen(0, '127.0.0.1')
  await once(socket, 'listening')
  const port = String(socket.address().port)
  socket.close()
  await once(socket, 'close')
  const classic = start('blackdagger', [
    'server',
    '--host',
    '127.0.0.1',
    '--port',
    port,
    '--dags',
    dags,
  ])
  const mg = start('management', [
    '-data',
    dir,
    '-no-browser',
    '-port',
    '0',
    '-base',
    '/demo/',
  ])
  const [data] = await once(mg.stdout, 'data', {
    signal: AbortSignal.timeout(10000),
  })
  const v1 = 'http://127.0.0.1:' + port + '/',
    v2 = data.toString().match(/http:\/\/127\.0\.0\.1:\d+\/demo\//)[0]
  for (let i = 0; i < 100; i++) {
    if (classic.exitCode !== null) throw Error('classic exited')
    if (
      await fetch(v1).then(
        (r) => r.ok,
        () => false,
      )
    )
      break
    await new Promise((r) => setTimeout(r, 100))
  }

  browser = await chromium.launch({
    channel: 'chromium',
    headless: true,
    args: [
      '--disable-background-networking',
      '--disable-gpu',
      '--disable-sync',
      '--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1',
    ],
  })
  const ctx = await browser.newContext({
    viewport: { width: 1400, height: 900 },
    deviceScaleFactor: 1,
    locale: 'tr-TR',
    timezoneId: 'UTC',
  })
  ctx.setDefaultTimeout(7500)
  const pages = [await ctx.newPage(), await ctx.newPage()]

  await ctx.route('**/*', (r) => {
    if ([v1, v2].some((s) => r.request().url().startsWith(s)))
      return r.continue()
    errors.push('EXTERNAL')
    return r.abort()
  })
  for (const p of pages) p.on('pageerror', (e) => errors.push(e.name))
  report.browser = browser.version()
  async function capture(p, name) {
    await p.evaluate(() => document.fonts.ready)
    await p.mouse.move(0, 0)
    assert.ok(
      await p.evaluate(() => {
        const logo = document.querySelector('.brand img')
        return (
          logo.naturalWidth === 500 &&
          getComputedStyle(document.querySelector('main')).backgroundColor ===
            'rgb(23, 22, 23)' &&
          document.fonts.check('16px "BD Inter"') &&
          Array.from(document.fonts).some(
            (face) =>
              face.family.includes('BD Inter') && face.status === 'loaded',
          ) &&
          getComputedStyle(document.querySelector('.bar')).backgroundColor ===
            'rgb(51, 51, 51)' &&
          logo.getBoundingClientRect().width >= (innerWidth > 930 ? 156 : 40)
        )
      }),
      'Original dark theme and artwork',
    )
    const body = await p.locator('body').innerText()
    assert.doesNotMatch(
      body,
      /127\.0|localhost|https?:|@|\/Users\/|\/private\/|\/var\/|QA_PRIVATE|[a-zA-Z]:\\/,
    )
    assert.ok(
      await p.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
      'layout ' + name,
    )
    const data = await p.screenshot({
      path: path.join(folder, name + '.png'),
      animations: 'disabled',
    })
    report.captures[name] = sha(data)
  }
  const [a, b] = pages
  await Promise.all([a.goto(v1), b.goto(v2 + '#overview')])
  for (const p of pages) {
    await p
      .locator('.list>a')
      .nth(lib.length - 1)
      .waitFor()
    assert.deepEqual(
      await p.locator('.list strong').allTextContents(),
      lib.map((f) => f.id),
    )
    assert.equal(
      await p.locator('.breakdown .all b').innerText(),
      String(lib.length),
    )
    assert.equal(await p.locator('.breakdown .unknown b').innerText(), '0')
    await p.locator('.brand img').evaluate((img) => img.decode())
    const logo = await p
      .locator('.brand img')
      .evaluate(async (img) =>
        Array.from(new Uint8Array(await (await fetch(img.src)).arrayBuffer())),
      )
    assert.equal(
      sha(Buffer.from(logo)),
      sha(fs.readFileSync('blackdagger/assets/images/blackdaggerReadme.png')),
    )
    assert.deepEqual(await p.locator('.stats b').allTextContents(), [
      '0',
      '0',
      '0',
      '0',
    ])
  }
  report.cases.push('CatalogIdentity')
  const sizes = [
    [1400, ''],
    [860, '-compact'],
    [390, '-mobile'],
  ]
  for (const [width, suffix] of sizes) {
    for (const p of pages) {
      await p.setViewportSize({ width, height: 900 })
      await p
        .locator('.menu-toggle[aria-expanded="' + (width > 930) + '"]')
        .waitFor()
      await capture(p, (p === a ? 'classic' : 'management') + suffix)
    }
    for (const selector of [
      '.brand',
      '.bar',
      '.bd-side',
      'h1',
      '.stats',
      '.breakdown',
      '.lookup',
      '.list > a:first-of-type',
      ...(width > 930 ? ['nav a[aria-current]'] : []),
    ]) {
      const samples = await Promise.all(
        pages.map(async (p) => {
          const target = p.locator(selector),
            box = await target.boundingBox()
          const style = await target.evaluate((e) => {
            const c = getComputedStyle(e)
            return [
              c.backgroundColor,
              c.color,
              c.fontFamily,
              c.fontSize,
              c.fontWeight,
              c.lineHeight,
              c.borderRadius,
              c.padding,
              c.gap,
            ]
          })
          const pixel = ['.bar', '.bd-side'].includes(selector)
            ? null
            : sha(await p.screenshot({ clip: box, animations: 'disabled' }))
          return { box, style, pixel }
        }),
      )
      if (JSON.stringify(samples[0]) !== JSON.stringify(samples[1]))
        console.error(width, selector, samples)
      assert.deepEqual(samples[0], samples[1], width + ' ' + selector)
      report.comparisons.push({ width, selector, ...samples[0] })
    }
    for (const p of pages) {
      const toggle = p.locator('.menu-toggle')
      await toggle.press('Enter')
      await p
        .locator('.menu-toggle[aria-expanded="' + (width <= 930) + '"]')
        .waitFor()
      if (width <= 930)
        for (const l of await p.locator('#workspace-nav a').all()) {
          assert.ok(
            await l.evaluate(
              (n) =>
                n.scrollWidth <= n.clientWidth &&
                n.getBoundingClientRect().right <= innerWidth,
            ),
          )
        }
      await toggle.press('Enter')
      await p.getByLabel('Workflow ID').fill('daily-volume')
      await p.getByRole('button', { name: 'Refresh', exact: true }).click()
      await p.getByRole('button', { name: 'Refresh', exact: true }).waitFor()
      assert.equal(
        await p.getByLabel('Workflow ID').inputValue(),
        'daily-volume',
      )
      assert.equal(await p.evaluate(() => navigator.language), 'tr-TR')
      assert.equal(await p.locator('html').getAttribute('lang'), 'en')
      assert.equal(
        await p.locator('#lang, [aria-label="Change language"]').count(),
        0,
      )
      await p.getByRole('heading', { name: 'Workflows' }).waitFor()
      await p.locator('.stats .failed').click()
      await p.getByText('No workflows match this view.').waitFor()
      await p.goBack()
      await p
        .locator('.list>a')
        .nth(lib.length - 1)
        .waitFor()
    }
    report.cases.push('KeyboardEnglishFilterBack-' + width)
  }
  for (const p of pages) {
    await p.setViewportSize({ width: 1400, height: 900 })
    await p.getByLabel('Workflow ID').fill('response-times')
    await p.getByLabel('Workflow ID').press('Enter')
  }
  await a.getByRole('tab', { name: /spec/i }).first().waitFor()
  await b.locator('a[href="#editor/response-times"]').waitFor()
  report.cases.push('OpenSameWorkflow')
  await a.getByRole('link', { name: 'DAGs', exact: true }).click()
  await a.locator('td').filter({ hasText: 'response-times' }).first().waitFor()
  await capture(a, 'dags')
  await b.locator('nav a[href="#connections"]').click()
  await b.getByRole('heading', { name: 'Connections' }).waitFor()
  await capture(b, 'connections')
  assert.deepEqual(errors, [])
  report.cases.push('DistinctActions', 'LocalOnly')
  report.status = 'PASS'
}
run()
  .catch((e) => {
    process.exitCode = 1
    report.failureCode = 'WORKSPACE_' + e.name
    console.error(e.message.slice(0, 300))
  })
  .finally(async () => {
    if (browser) await browser.close()
    for (const child of servers)
      if (child.exitCode === null) {
        const done = once(child, 'exit')
        child.kill()
        await done
      }
    fs.rmSync(tmp, { recursive: true, force: true })
    fs.writeFileSync(
      path.join(folder, 'result.json'),
      JSON.stringify(report, null, 2) + '\n',
    )
    console.log(report.status, report.comparisons.length, report.cases)
  })
