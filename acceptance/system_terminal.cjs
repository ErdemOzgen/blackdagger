// Run the embedded GoTTY stream in both products with disposable credentials.
const assert = require('node:assert/strict')
const { once } = require('node:events')
const { spawn } = require('node:child_process')
const { randomBytes, createHash } = require('node:crypto')
const fs = require('node:fs')
const os = require('node:os')
const path = require('node:path')
const net = require('node:net')
const { chromium } = require('playwright')

const out = path.resolve(process.argv[2] || 'artifacts/gotty')
const temp = fs.mkdtempSync(path.join(os.tmpdir(), 'bd-console-'))
const password = randomBytes(32).toString('hex')
const sha = (data) => createHash('sha256').update(data).digest('hex')
const result = {
  status: 'FAIL',
  platform: process.platform + '-' + process.arch,
  binaries: {},
  checks: [],
  captures: {},
}
const check = (name, value) => {
  assert.ok(value, name)
  result.checks.push(name)
}
const failures = []
async function capture(page, name) {
  const text = await page.locator('body').innerText()
  assert(
    !text.includes(password) &&
      !/127\.0\.|localhost|@|\/Users\/|\/private\/|[a-zA-Z]:\\/.test(text),
  )
  await page.evaluate(() => document.fonts.ready)
  const data = await page.screenshot({ path: path.join(out, name + '.png') })
  result.captures[name] = sha(data)
}
async function run(browser, classic) {
  const edition = classic ? 'Classic' : 'Management'
  const server = net.createServer().listen(0, '127.0.0.1')
  await once(server, 'listening')
  const port = String(server.address().port)
  server.close()
  await once(server, 'close')
  const origin = 'http://127.0.0.1:' + port
  const base = origin + (classic ? '/' : '/local/')
  const binary = path.resolve(
    'blackdagger/bin/' + (classic ? 'blackdagger' : 'management'),
  )
  result.binaries[edition] = sha(fs.readFileSync(binary))
  const env = {
    HOME: temp,
    TZ: 'UTC',
    BLACKDAGGER_HOME: temp,
    BLACKDAGGER_SKIP_INITIAL_DAG_PULLS: 'true',
    BLACKDAGGER_GOTTY_ENABLED: 'true',
  }
  if (classic)
    Object.assign(env, {
      BLACKDAGGER_IS_BASICAUTH: 'true',
      BLACKDAGGER_BASICAUTH_USERNAME: 'operator',
      BLACKDAGGER_BASICAUTH_PASSWORD: password,
    })
  const proc = spawn(
    binary,
    classic
      ? ['server', '--port', port, '--dags', path.join(temp, 'dags')]
      : [
          '-port',
          port,
          '-base',
          '/local/',
          '-no-browser',
          '-data',
          'data',
          '-access-file',
          'access',
        ],
    { cwd: temp, env, stdio: 'ignore' },
  )
  const ctx = await browser.newContext({
    viewport: { width: 1440, height: 940 },
    locale: 'en-US',
    serviceWorkers: 'block',
    httpCredentials: { origin, username: 'operator', password },
  })
  try {
    let streams = 0
    await ctx.route('**/*', async (r) => {
      const req = r.request()
      if (req.url().startsWith(base)) {
        if (req.url().endsWith('/system-terminal')) {
          streams++
          if (
            req.method() !== 'GET' ||
            req.postData() ||
            req.isNavigationRequest()
          )
            failures.push('unexpected stream request')
        }
        return r.continue()
      }
      failures.push('unexpected request')
      return r.abort()
    })
    for (let i = 0; i < 100; i++) {
      if (proc.exitCode !== null) throw Error(edition + ' startup')
      if (
        await fetch(base, { redirect: 'manual' }).then(
          () => true,
          () => false,
        )
      )
        break
      await new Promise((resolve) => setTimeout(resolve, 80))
    }
    const p = await ctx.newPage()
    p.on('pageerror', (e) => failures.push(e.name))
    p.setDefaultTimeout(7500)
    await p.goto(base)
    assert.ok(
      await p.evaluate(async () =>
        (await (await fetch('gotty-license.txt')).text()).includes(
          'MIT License',
        ),
      ),
    )
    const nav = p.getByRole('button', { name: 'System Terminal', exact: true })
    const panel = p.locator('#system-stream')
    const control = (name) => panel.getByRole('button', { name, exact: true })
    const output = panel.locator('.gt-output')
    const live = panel.getByText('Live', { exact: true })
    await nav.waitFor()
    await p.locator('#ready').filter({ hasText: 'API ready' }).waitFor()
    const command = p.locator('#view input').first()
    if (!classic) {
      await p.locator('a[href="#terminal"]').click()
      await p.getByText('Workflow console', { exact: true }).waitFor()
      await command.fill('help')
    }
    const original = p.url()
    check(edition + ' · no stream before selection', streams === 0)
    await capture(p, edition + '-entry')
    await nav.click()
    await live.waitFor()
    await control('Follow').click()
    assert.equal(await control('Follow').getAttribute('aria-pressed'), 'false')
    await control('Follow').click()
    assert.equal(await control('Follow').getAttribute('aria-pressed'), 'true')
    await output
      .getByText(/GC cycles/)
      .nth(1)
      .waitFor()
    check(
      edition + ' · live GoTTY samples in current workspace',
      p.url() === original &&
        ctx.pages().length === 1 &&
        streams === 1 &&
        (await panel
          .locator('iframe,input,textarea,[contenteditable=true],a')
          .count()) === 0,
    )
    if (!classic) {
      await output
        .getByText(/1 idle/)
        .first()
        .waitFor()
      const started = await p.evaluate(async () => {
        const r = await fetch('api/v2/start?workflowId=demo', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ revision: 1 }),
        })
        return r.ok && (await r.json()).item?.state
      })
      assert.equal(started, 'succeeded')
      await output
        .getByText(/1 succeeded/)
        .first()
        .waitFor()
      check('Management · real demo changed from idle to succeeded', true)
    }
    await output
      .getByText(/GC cycles/)
      .nth(classic ? 7 : 5)
      .waitFor({ timeout: 18000 })
    await capture(p, edition + '-live')
    await control('Pause').click()
    const saved = await output.innerText()
    await p.waitForTimeout(2250)
    check(
      edition + ' · pause holds the output',
      (await output.innerText()) === saved,
    )
    if (!classic) {
      await control('Workflows').click()
      check(
        'Management · workflow filter omits runtime',
        !(await output.innerText()).includes('GC cycles') &&
          (await output.innerText()).includes('1 succeeded'),
      )
      await capture(p, edition + '-filtered')
      await control('All output').click()
    }
    await control('Clear').click()
    check(
      edition + ' · clear empties the view',
      (await output.innerText()) === '',
    )
    await control('Resume').click()
    await live.waitFor()
    check(
      edition + ' · resume opens a fresh stream',
      streams === 2 && (await output.innerText()).includes('GC cycles'),
    )
    await p.keyboard.press('Escape')
    await panel.waitFor({ state: 'detached' })
    check(
      edition + ' · Escape restores the previous screen and focus',
      p.url() === original &&
        (await nav.evaluate((n) => n === document.activeElement)) &&
        (classic || (await command.inputValue()) === 'help'),
    )
    await p.setViewportSize({ width: 390, height: 844 })
    await p.getByRole('button', { name: 'Expand navigation' }).click()
    await nav.click()
    await live.waitFor()
    await output
      .getByText(/GC cycles/)
      .nth(1)
      .waitFor()
    check(
      edition + ' · mobile controls and output fit',
      await panel.evaluate(
        (d) =>
          d.scrollWidth <= d.clientWidth &&
          d.getBoundingClientRect().right <= innerWidth &&
          d.getBoundingClientRect().bottom <= innerHeight + 1 &&
          document.documentElement.scrollWidth <= innerWidth,
      ),
    )
    await capture(p, edition + '-mobile')
    await control('Close').click()
    await p.setViewportSize({ width: 1440, height: 940 })
    await p.route(
      '**/system-terminal',
      (r) => r.fulfill({ status: 403, body: '' }),
      { times: 1 },
    )
    await nav.click()
    await panel.getByText('Disconnected', { exact: true }).waitFor()
    check(
      edition + ' · denied stream shows no stale samples',
      !(await output.innerText()).includes('GC cycles'),
    )
    await control('Reconnect').click()
    await live.waitFor()
    await p.locator('nav [data-key="overview"]').click()
    await panel.waitFor({ state: 'detached' })
    check(
      edition + ' · reconnect and navigation cleanup',
      ctx.pages().length === 1 && failures.length === 0,
    )
    if (!classic) {
      await nav.click()
      await live.waitFor()
      const signedOut = await p.evaluate(
        async () =>
          (
            await fetch('api/v2/logout', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: '{}',
            })
          ).ok,
      )
      await panel.getByText('Disconnected', { exact: true }).waitFor()
      check(
        'Management · logout stops the stream and removes live data',
        signedOut &&
          !(await output.innerText()).includes('GC cycles') &&
          (await panel
            .locator('.gt-stats strong')
            .evaluateAll((nodes) =>
              nodes.every((el) => el.textContent === '—'),
            )),
      )
    }
    assert.deepEqual(failures, [])
  } finally {
    await ctx.close()
    if (proc.exitCode === null) {
      const exit = once(proc, 'exit')
      proc.kill('SIGTERM')
      await exit
    }
  }
}

async function main() {
  fs.mkdirSync(out, { mode: 0o700 })
  fs.writeFileSync(path.join(temp, 'access'), password, { mode: 0o600 })
  fs.mkdirSync(path.join(temp, 'dags'))
  fs.writeFileSync(
    path.join(temp, 'dags', 'example.yaml'),
    'name: example\nsteps:\n  - name: reviewed\n    command: echo ready\n',
  )
  const browser = await chromium.launch({
    channel: 'chromium',
    args: [
      '--disable-background-networking',
      '--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1',
    ],
  })
  try {
    result.browser = browser.version()
    await run(browser, false)
    if (!process.argv.includes('--management-only')) await run(browser, true)
    const page = await browser.newPage({
      viewport: { width: 1152, height: 1050 },
    })
    await page.setContent(
      '<style>body{background:#171617;color:#eee;font:17px/1.5 system-ui;margin:54px}p{color:#bbb}div{padding:3px;border-top:1px solid #444}strong{color:#8fdea8}</style><h1>BlackDagger · System Terminal</h1><p>' +
        result.platform +
        ' · Chromium ' +
        result.browser +
        ' · Local browser checks</p>' +
        result.checks
          .map((name) => '<div><strong>PASS</strong>　' + name + '</div>')
          .join('') +
        '<p>Only the local application origin was allowed. All profiles and workflow data were temporary.</p>',
    )
    await capture(page, 'results')
    result.status = 'PASS'
  } finally {
    await browser.close()
  }
}
main()
  .catch((e) => {
    console.error(e)
    process.exitCode = 1
  })
  .finally(() => {
    if (Object.keys(result.binaries).length)
      fs.writeFileSync(
        path.join(out, 'result.json'),
        JSON.stringify(result, null, 2) + '\n',
      )
    fs.rmSync(temp, { recursive: true, force: true })
    console.log(result.status, result.checks.length)
  })
