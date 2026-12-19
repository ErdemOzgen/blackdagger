// U04. Count execution in the Go application, separate from the browser runner.
const { execFileSync, spawnSync, spawn } = require('node:child_process')
const fs = require('node:fs'),
  path = require('node:path'),
  os = require('node:os')
const { once } = require('node:events')
const { chromium } = require('playwright')
const assert = require('node:assert/strict')
const temp = fs.mkdtempSync(path.join(os.tmpdir(), 'qa-validation-'))
const binary = path.join(temp, 'instrumented')
const dir = path.join(temp, 'workspace')
const sample = (name) => path.resolve('plan/fixtures/' + name + '.yaml')
const go = (...args) =>
  execFileSync('go', args, { cwd: 'blackdagger', encoding: 'utf8' })
const report = {
  platform: process.platform + '-' + process.arch,
  executionClass: 'INSTRUMENTED_HOST',
  cases: [],
}
const env = (label) => {
  const GOCOVERDIR = path.join(temp, label)
  fs.mkdirSync(GOCOVERDIR)
  return { HOME: temp, TZ: 'UTC', GOCOVERDIR }
}
function verify(label) {
  const output = path.join(temp, 'coverage.out')
  go(
    'tool',
    'covdata',
    'textfmt',
    '-i=' + path.join(temp, label),
    '-o=' + output,
  )
  const functions = go('tool', 'cover', '-func=' + output)
    .trim()
    .split('\n')
    .map((l) => l.trim().split(/\s+/))
  function counters(file, name) {
    const found = functions.filter(
      ([location, fn]) => fn === name && location.includes(file + ':'),
    )
    assert.ok(found.length)
    return found.map((row) => parseFloat(row[2]))
  }
  assert.ok(
    counters('management/validation.go', 'validate').every((p) => p > 0),
  )
  const rates = {}
  for (const [file, fn] of [
    ['os/exec.go', 'StartProcess'],
    ['net/dial.go', 'Dial'],
    ['net/dial.go', 'DialContext'],
    ['management/workspace.go', 'save'],
    ['management/workspace.go', 'startValidated'],
    ['atomicfile/replace.go', 'Replace'],
  ]) {
    rates[fn] = counters(file, fn)
    assert.ok(rates[fn].every((n) => n === 0))
  }
  report.cases.push({
    label,
    validationObserved: true,
    sideEffectCoveragePercent: rates,
  })
}
async function run() {
  const deps = go('list', '-deps', './cmd/management').split('\n')
  report.absentPackages = ['net/smtp', 'os/exec', 'internal/scheduler'].filter(
    (pkg) => deps.every((dep) => dep !== pkg && !dep.endsWith('/' + pkg)),
  )
  assert.equal(report.absentPackages.length, 3)
  go(
    'build',
    '-cover',
    '-covermode=atomic',
    '-coverpkg=./cmd/management,net,os,./internal/atomicfile,./internal/management',
    '-o',
    binary,
    './cmd/management',
  )
  const expected = {}
  for (const [name, status, code] of [
    ['success', 0, 'OK'],
    ['cycle', 2, 'CYCLE'],
  ]) {
    const p = spawnSync(binary, ['validate', sample(name)], {
      env: env(name),
      encoding: 'utf8',
      timeout: 5000,
    })
    assert.equal(p.status, status)
    expected[name] = JSON.parse(p.stdout)
    assert.equal(expected[name].code, code)
    verify(name)
  }
  fs.mkdirSync(dir)
  const file = path.join(dir, 'workspace.json')
  fs.writeFileSync(
    file,
    JSON.stringify({
      Schema: 2,
      Workflows: [
        {
          ID: 'demo',
          YAML: fs.readFileSync(sample('success'), 'utf8'),
          Project: 'Alpha',
          Revision: 1,
          History: [],
        },
      ],
    }),
  )
  const before = fs.readFileSync(file)
  const app = spawn(binary, ['-data', dir, '-no-browser', '-port', '0'], {
    env: env('editor'),
    stdio: ['ignore', 'pipe', 'ignore'],
  })
  let browser
  try {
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
    const page = await browser.newPage({ locale: 'en-US', timezoneId: 'UTC' })
    let denied = 0
    await page.route('**/*', (r) => {
      if (r.request().url().startsWith(base)) return r.continue()
      denied++
      return r.abort()
    })
    await page.goto(base + '#editor/demo')
    for (const name of ['success', 'cycle']) {
      await page.locator('textarea').fill(fs.readFileSync(sample(name), 'utf8'))
      const r = page.waitForResponse((resp) =>
        resp.url().startsWith(base + 'api/v2/validate'),
      )
      await page.getByRole('button', { name: 'Validate', exact: true }).click()
      assert.deepEqual((await (await r).json()).validation, expected[name])
      assert.deepEqual(fs.readFileSync(file), before)
    }
    assert.equal(denied, 0)
    report.unapprovedBrowserRequests = denied
  } finally {
    if (browser) await browser.close()
    if (app.exitCode === null) {
      const exited = once(app, 'exit')
      app.kill('SIGTERM')
      await exited
    }
  }
  assert.equal(app.exitCode, 0)
  assert.deepEqual(fs.readFileSync(file), before)
  verify('editor')
  report.status = 'PASS'
}
run()
  .catch((e) => {
    report.status = 'FAIL'
    report.failureCode = 'EFFECT_CHECK_FAILED'
    console.log(
      e.name,
      e.stack
        ?.split('\n')
        .find((l) => l.includes('effects.cjs'))
        ?.split('effects.cjs:')
        .pop(),
    )
    process.exitCode = 1
  })
  .finally(() => {
    fs.rmSync(temp, { recursive: true, force: true })
    fs.writeFileSync(
      'artifacts/effects.json',
      JSON.stringify(report, null, 2) + '\n',
    )
    console.log(report.status, report.cases.length)
  })
