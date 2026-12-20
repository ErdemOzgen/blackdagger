// From the common root: node blackdagger/acceptance/run.cjs <fresh-run-id>
const { chromium } = require('playwright')
const fs = require('node:fs'),
  path = require('node:path'),
  os = require('node:os'),
  crypto = require('node:crypto')
const { spawn, execFileSync } = require('node:child_process'),
  { pathToFileURL } = require('node:url')
const run = process.argv[2]
if (!/^QA-[0-9]+$/.test(run)) throw Error('Fresh run ID required')
const probe = process.env.PROBE === '1'
const root = path.resolve('artifacts/evidence', run)
const binary = path.resolve('blackdagger/bin/management')
const archive = path.resolve('blackdagger-web-kit/dist/companion.zip')
const read = (p) => fs.readFileSync(p, 'utf8'),
  json = (p) => JSON.parse(read(p)),
  write = (p, x) => fs.writeFileSync(p, JSON.stringify(x, null, 2) + '\n')
const sha = (p) =>
  crypto.createHash('sha256').update(fs.readFileSync(p)).digest('hex')
const helper = (op, p, ...args) =>
  execFileSync('python3', ['-B', 'plan/tools/evidence.py', op, p, ...args])
const manifest = {
  host: sha(binary),
  extension: sha(archive),
  platform: process.platform + '-' + process.arch,
  playwright: require('playwright/package.json').version,
  browser: sha(chromium.executablePath()),
}
const seed = JSON.parse(
  execFileSync('python3', ['-B', 'plan/fixtures/overview.py']),
)
const reports = json('plan/fixtures/reports.json')
const sample = read('plan/fixtures/success.yaml'),
  cycle = read('plan/fixtures/cycle.yaml')
function fixture(dir, n) {
  const At = '2026-01-10T10:00:00Z'
  const record = (ID, State) => ({
    ID,
    State,
    At,
    Attempt: 1,
    Revision: 1,
    Output: ['count = 3', 'total = 6'],
  })
  const demo = {
    ID: 'demo',
    Project: 'Alpha',
    YAML: sample,
    Revision: 1,
    History: [],
  }
  let Workflows = [demo]
  if (n === 0) {
    Workflows = [
      'artifact-versions',
      'build-durations',
      'daily-volume',
      'inventory-totals',
      'package-sizes',
      'response-times',
      'review-backlog',
      'test-coverage',
      'unique-visits',
    ].map((ID, i) => ({
      ...demo,
      ID,
      History: Array.from({ length: i === 1 ? 6 : 1 }, (_, j) => ({
        ...record(
          'run-' + String(100 + i * 10 + j),
          i === 1 && j === 5 ? 'failed' : i === 3 ? 'running' : 'succeeded',
        ),
        At: new Date(
          Date.parse(At) - (i * 2340 + (5 - j) * 7200) * 1000,
        ).toISOString(),
        Output:
          i === 1 && j === 5
            ? ['Calculation stopped', 'Incomplete input']
            : ['count = 3', 'total = 6'],
      })),
    }))
  }
  if ([3, 4, 6, 8].includes(n)) {
    Workflows = seed.workflows.map((w) => ({
      ...demo,
      ID: w.id,
      Project: w.project,
      History: [record('history-' + w.id, w.lastKnownState || w.state)],
    }))
    Workflows[0].History = seed.history.map((h) => ({
      ...record(h.runId, h.state),
      Parent: h.parentRunId,
      Attempt: h.attempt,
    }))
  }
  if ([1, 9, 11, 12, 19].includes(n))
    demo.History = [record('run-001', 'succeeded')]
  if (n === 11) demo.Suspended = true
  if (n === 1)
    demo.History[0].Output = [
      'other hidden line',
      'token=QA_PRIVATE_47',
      'public <b>literal</b>',
    ]
  const Reports = n >= 19 ? { Alpha: [reports.baseline, reports.current] } : {}
  write(path.join(dir, 'workspace.json'), {
    Schema: 2,
    Workflows,
    Reports,
    Tasks: {},
  })
  if (n === 0)
    fs.copyFileSync(
      'blackcart/inventory.json',
      path.join(dir, 'inventory.json'),
    )
  if (n === 18 || n === 0)
    write(path.join(dir, 'sources.json'), {
      selected: 'fixture',
      runs: [{ repo: 'fixture', expired: true }],
      before: { components: [{ name: 'a' }, { name: 'b' }] },
      after: { packages: [{ name: 'a', licenseDeclared: 'NOASSERTION' }] },
      API: { paths: { '/local': { get: {} } } },
      dropped: 2,
    })
}
function start(dir) {
  const app = spawn(
    binary,
    ['-data', dir, '-no-browser', '-port', '0', '-base', '/local/'],
    { env: { TZ: 'UTC', HOME: dir }, stdio: ['ignore', 'pipe', 'ignore'] },
  )
  const stop = async () => {
    if (app.exitCode === null) {
      app.kill('SIGTERM')
      await new Promise((r) => app.once('exit', r))
    }
  }
  return new Promise((resolve, reject) => {
    const alarm = setTimeout(() => {
      stop()
      reject(Error('Readiness'))
    }, 60000)
    app.once('exit', () => {
      clearTimeout(alarm)
      reject(Error('Startup'))
    })
    app.stdout.on('data', (data) => {
      const url = data
        .toString()
        .match(/http:\/\/127\.0\.0\.1:\d+\/local\//)?.[0]
      if (url) {
        clearTimeout(alarm)
        resolve({ url, stop })
      }
    })
  })
}
function stdio(dir, workflowId, runId) {
  const calls =
    [
      { method: 'initialize' },
      { method: 'tools/list' },
      ...[
        'get_health',
        'list_workflows',
        'get_run_summary',
        'list_run_history',
        'execute',
      ].map((name) => ({
        method: 'tools/call',
        params: {
          name,
          arguments:
            name === 'get_run_summary'
              ? { workflowId, runId }
              : name === 'list_run_history'
                ? { workflowId }
                : {},
        },
      })),
    ]
      .map((c, i) => JSON.stringify({ id: i + 1, jsonrpc: '2.0', ...c }))
      .join('\n') + '\n'
  return execFileSync(binary, ['-data', dir, 'mcp'], { input: calls })
    .toString()
    .trim()
    .split('\n')
    .map((s) => JSON.parse(s))
}
function mcp(dir) {
  const a = stdio(dir, 'demo', 'run-001')
  const b = JSON.parse(
    execFileSync('python3', [
      '-B',
      'blackdagger/acceptance/client.py',
      binary,
      dir,
    ]),
  )
  return (
    a.length === 7 &&
    a[1].result.tools.length === 4 &&
    a.slice(2, 6).every((r) => r.result) &&
    a[6].error &&
    JSON.stringify(a) === JSON.stringify(b)
  )
}
async function workflow(n, folder, out) {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'bd-case-')),
    dir = path.join(tmp, 'workspace')
  fs.mkdirSync(dir)
  fixture(dir, n)
  const store = path.join(dir, 'workspace.json')
  const extension = path.join(tmp, 'package')
  execFileSync('python3', ['-B', '-m', 'zipfile', '-e', archive, extension])
  let ctx,
    service,
    page,
    stub,
    unapproved = 0,
    assertions = [],
    captures = {},
    extra
  const check = (ok, id) => {
    assertions.push({ id, ok: !!ok })
    if (!ok) throw Error(id)
  }
  const shot = async (which, target = page) => {
    if (probe) return
    const body = await target.locator('body').innerText()
    if (
      /QA_PRIVATE|127\.0\.|localhost|https?:|@|\/Users\/|\/private\/|chrome-extension|BEGIN PRIVATE|[a-zA-Z]:\\/.test(
        body,
      )
    )
      throw Error('Privacy')
    if (
      await target
        .locator('input:visible,textarea:visible')
        .evaluateAll((nodes) =>
          nodes.some((x) =>
            /QA_PRIVATE|127\.0\.|localhost|https?:|@|chrome-extension/.test(
              x.value,
            ),
          ),
        )
    )
      throw Error('Privacy')
    if (await target.locator('.connections output:not(:empty)').count())
      throw Error('Privacy')
    await target.evaluate(async () => {
      if (
        document.documentElement.lang !== 'en' ||
        document.querySelector('#lang, [aria-label="Change language"]')
      )
        throw Error('Expected English interface')
      await document.fonts.ready
      const mark = document.querySelector('.brand img')
      if (!mark) throw Error('Missing original logo')
      await mark.decode()
      if (mark.naturalWidth !== 500) throw Error('Wrong original logo')
      if (getComputedStyle(document.documentElement).colorScheme !== 'dark')
        throw Error('Expected dark appearance')
    })
    const data = await target.screenshot({
      animations: 'disabled',
      fullPage: [0, 5, 7, 13, 14, 15, 16, 17, 18, 19, 20, 21].includes(n),
    })
    captures[which] = data
  }
  const act = (p) => shot('action', p),
    done = (p) => shot('outcome', p)
  const button = (name) => page.getByRole('button', { name, exact: true })
  const txt = (name) => page.getByText(name, { exact: true })
  const visible = async (name) => txt(name).first().waitFor()
  const goto = async (hash) => {
    await page.goto(service.url + '#' + hash)
    await page.locator('#ready').filter({ hasText: 'API ready' }).waitFor()
  }
  const link = (label) => page.getByRole('link', { name: label })
  const state = () => json(store)
  const outcome = async () => page.locator('body').innerText()
  const click = async (name) => button(name).click()
  const open = async (hash) => {
    await goto(hash)
    await page.locator('#view h1').waitFor()
  }
  const countActions = () => page.locator('#count').innerText()
  const paired = async (endpoint = service.url, supplied) => {
    const code =
      supplied ??
      (await page.evaluate(async () => {
        let r = await fetch('api/v2/code', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: '{}',
        })
        return (await r.json()).code
      }))
    const target = await ctx.newPage()
    await target.setViewportSize({ width: 540, height: 560 })
    await target.goto(extra + 'panel.html')
    await target.getByText('Pair first').waitFor()
    await target.locator('summary').click()
    await target.locator('#base').fill(endpoint)
    await target.locator('#code').fill(code)
    await target.locator('#pair').click()
    await target.locator('section a').first().waitFor()
    return { target, code }
  }
  try {
    service = await start(dir)
    ctx = await chromium.launchPersistentContext(path.join(tmp, 'profile'), {
      channel: 'chromium',
      headless: true,
      locale: n === 3 || n === 0 || n === 13 ? 'tr-TR' : 'en-US',
      timezoneId: 'UTC',
      viewport: { width: 1400, height: 900 },
      deviceScaleFactor: 1,
      acceptDownloads: true,
      args: [
        '--disable-background-networking',
        '--disable-sync',
        '--disable-breakpad',
        '--disable-crash-reporter',
        '--no-default-browser-check',
        '--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1',
        '--disable-extensions-except=' + extension,
        '--load-extension=' + extension,
      ],
    })
    ctx.setDefaultTimeout(10000)
    await ctx.route('**/*', (r) => {
      const u = new URL(r.request().url())
      if (
        ['chrome-extension:', 'file:'].includes(u.protocol) ||
        u.origin === new URL(service.url).origin ||
        (stub && u.origin === 'http://127.0.0.1:' + stub.address().port)
      )
        return r.continue()
      unapproved++
      return r.abort()
    })
    await ctx.addInitScript(() => {
      if (location.protocol !== 'chrome-extension:') return
      window.privacyReads = 0
      for (const [obj, key] of [
        [window, 'localStorage'],
        [window, 'sessionStorage'],
        [document, 'cookie'],
      ])
        Object.defineProperty(obj, key, {
          configurable: false,
          get() {
            window.privacyReads++
            throw Error('Storage disabled')
          },
        })
    })
    page = ctx.pages()[0]
    page.on('pageerror', (err) => {
      if (probe) console.log('page error', err.name)
    })
    await open('overview')
    check(
      (await page.locator('h1').innerText()) === 'Workflows' &&
        (await page.evaluate(() => document.styleSheets.length > 0)),
      'AuthenticatedReady',
    )
    if ([0, 2, 12, 13, 14, 15, 16].includes(n)) {
      const worker =
        ctx.serviceWorkers()[0] || (await ctx.waitForEvent('serviceworker'))
      extra = new URL(worker.url()).href.replace(/worker\.js$/, '')
    }
    switch (n) {
      case 0: {
        check(
          (
            await page.locator('.stats b, .breakdown a b').allTextContents()
          ).join() === '7,1,0,0,9,1',
          'Overview',
        )
        await shot('overview')
        await link('build-durations').click()
        await link('run-115').waitFor()
        check((await page.locator('.list>a').count()) === 6, 'History')
        await shot('history')
        await link('run-115').click()
        await button('Retry').waitFor()
        await shot('retry')
        await click('Retry')
        await visible('Previous attempt · run-115')
        check(
          state().Workflows[1].History.at(-1).Attempt === 2 &&
            (await button('Retry').count()) === 0,
          'SecondAttempt',
        )
        await shot('attempt')
        await page.locator('nav a[href="#library"]').click()
        await visible('Daily volume')
        check(
          (await page.locator('[data-template]').count()) === 30,
          'ReviewedTemplates',
        )
        await shot('library')
        await page.locator('a[href="#library/cart"]').click()
        await page.locator('a[href="#library/cart"][aria-current]').waitFor()
        await visible('Inventory totals')
        check(
          (await page.locator('[data-template]').count()) === 10,
          'CategoryFilter',
        )
        await page.locator('a[href="#library/"]').click()
        await page.locator('[data-template=response-times] button').click()
        await visible('Valid · 3 steps')
        const created = state().Workflows.at(-1)
        check(
          !created.History?.length &&
            created.YAML.includes('response-times') &&
            created.Revision === 1 &&
            (await page.locator('#view textarea').evaluate((area) => {
              const line = parseFloat(getComputedStyle(area).lineHeight)
              return area.clientHeight >= line * 12
            })),
          'CopyWithoutExecution',
        )
        await shot('editor')
        await click('Start')
        await page.locator('pre').filter({ hasText: 'maximum = 112' }).waitFor()
        check(
          state().Workflows.at(-1).History.length === 1 &&
            (await page.locator('#view pre').innerText()).includes(
              'minimum = 73',
            ),
          'TemplateOutput',
        )
        await shot('output')
        const result = state().Workflows.at(-1).History[0]
        const workflowId = created.ID,
          runId = result.ID
        const url = '#run/' + workflowId + '/' + runId
        const item = (
          await page.evaluate(
            ([w, r]) =>
              fetch('api/v2/run?workflowId=' + w + '&runId=' + r).then((r) =>
                r.json(),
              ),
            [workflowId, runId],
          )
        ).item
        check(
          page.url() === service.url + url &&
            item.runId === runId &&
            item.workflowId === workflowId &&
            item.projectId === 'Alpha' &&
            item.attempt === 1 &&
            item.revision === 1 &&
            item.state === 'succeeded',
          'RunIdentity',
        )
        await link('Connections').click()
        await button('Create code').waitFor()
        check(!(await page.locator('output').innerText()), 'NoCodeOnLoad')
        await ctx.grantPermissions(['clipboard-write', 'clipboard-read'], {
          origin: service.url,
        })
        await click('Copy command')
        await visible('Copied')
        check(
          (await page.evaluate(() => navigator.clipboard.readText())) ===
            'codex mcp add blackdagger -- "$BD_BIN" -data "$BD_DATA" mcp',
          'CodexCommand',
        )
        await page.locator('#view details summary').click()
        await shot('companion')
        await page.getByLabel('Client').selectOption({ label: 'Claude Code' })
        check(
          (await page.locator('#view pre').innerText()) ===
            'claude mcp add --scope local --transport stdio blackdagger -- "$BD_BIN" -data "$BD_DATA" mcp',
          'ClaudeCommand',
        )
        await shot('claude')
        await page.setViewportSize({ width: 390, height: 844 })
        await page
          .getByRole('heading', { name: 'Connections', exact: true })
          .waitFor()
        if (await page.locator('#lang, [aria-label="Change language"]').count())
          throw Error('LanguageToggle')
        await shot('connections-compact')
        await page.setViewportSize({ width: 1400, height: 900 })
        await page.getByLabel('Client').selectOption({ label: 'Codex' })
        await page.locator('#view details summary').click()
        await click('Copy address')
        await visible('Copied')
        const address = await page.evaluate(() =>
          navigator.clipboard.readText(),
        )
        check(address === service.url, 'PrefixPreserved')
        await click('Create code')
        await visible('Code pending')
        const code = await page.locator('output').innerText()
        check(!!code, 'UserIssuedCode')
        const { target } = await paired(address, code)
        await visible('Access granted')
        check(
          (await page.locator('.grant-count strong').innerText()) === '1' &&
            !(await page.locator('output').innerText()),
          'CodeConsumed',
        )
        await shot('connected')
        const deeplink = target
          .locator('section a')
          .filter({ hasText: workflowId })
        check(
          (await deeplink.getAttribute('href')) === service.url + url &&
            (await deeplink.innerText()).includes(item.state) &&
            (await deeplink.locator('.tag').evaluate((tag) => {
              const range = document.createRange()
              range.selectNodeContents(tag)
              return (
                range.getClientRects().length === 1 &&
                tag.getBoundingClientRect().right <=
                  tag.closest('section').getBoundingClientRect().right
              )
            })),
          'WebKitMatches',
        )
        await deeplink.focus()
        await shot('linked-status', target)
        const next = ctx.waitForEvent('page')
        await deeplink.click()
        const linked = await next
        await linked.locator('#view pre').waitFor()
        check(
          (await linked.locator('h1').innerText()) === runId &&
            (await linked.locator('#view pre').innerText()) ===
              result.Output.join('\n'),
          'WebKitOpensSameRun',
        )
        await linked.close()
        const nextHub = ctx.waitForEvent('page')
        await target.locator('#manage').click()
        const hub = await nextHub
        await hub.getByText('Access granted').waitFor()
        check(hub.url() === service.url + '#connections', 'ReturnToConnections')
        await hub.close()
        const bytes = sha(store)
        const calls = stdio(dir, workflowId, runId)
        const get = (i) => JSON.parse(calls[i].result.content[0].text)
        const same = (x) =>
          x && Object.keys(item).every((k) => item[k] === x[k])
        const match = (x) => x.items.find((i) => i.workflowId === workflowId)
        check(
          get(2).ready &&
            calls[1].result.tools.map((t) => t.name).join() ===
              (await page.locator('.tool-names code').allTextContents()).join(),
          'RealMCPToolSet',
        )
        check(
          same(match(get(3))) &&
            same(get(4)) &&
            same(match(get(5))) &&
            calls[6].error?.code === -32601,
          'MCPMatchesAndDeniesExecution',
        )
        const cli = JSON.parse(execFileSync(binary, ['-data', dir, 'summary']))
        check(same(match(cli)) && bytes === sha(store), 'CLIAndMCPReadOnly')
        out.observation = {
          projectId: item.projectId,
          workflowId,
          runId,
          state: item.state,
          attempt: item.attempt,
          revision: item.revision,
          source: item.source,
        }
        const fields = (x) =>
          Object.fromEntries(Object.keys(out.observation).map((k) => [k, x[k]]))
        out.channels = {
          api: fields(item),
          mcp: fields(get(4)),
          cli: fields(match(cli)),
          webKit: {
            workflowId: new URL(await deeplink.getAttribute('href')).hash.split(
              '/',
            )[1],
            runId: new URL(await deeplink.getAttribute('href')).hash.split(
              '/',
            )[2],
            state: await deeplink.locator('.tag').innerText(),
          },
        }
        await click('Revoke access')
        await visible('No grants')
        await target.locator('#refresh').click()
        await target.getByText('Unavailable', { exact: true }).waitFor()
        check(
          (await target.locator('#manage').isHidden()) &&
            !(await target.locator('section a').count()) &&
            (await page.locator('.grant-count strong').innerText()) === '0',
          'RevokeClearsWebKit',
        )
        await shot('revoked', target)
        check(
          same(
            JSON.parse(stdio(dir, workflowId, runId)[4].result.content[0].text),
          ),
          'IndependentMCP',
        )
        await target.close()
        await link('Inventory').click()
        await click('Blackcart')
        await page
          .getByText('Optional package is absent', { exact: false })
          .waitFor()
        check(
          (await outcome()).includes('missing') &&
            json(path.join(dir, 'inventory.json')).schema === 1,
          'OptionalBlackcartAbsent',
        )
        await link('Sources').click()
        await visible('degraded')
        check((await outcome()).includes('expired'), 'OfflineSourceMetadata')
        await link('Evidence').click()
        for (const report of [reports.baseline, reports.current]) {
          await page.locator('input[type=file]').setInputFiles({
            name: 'report.json',
            mimeType: 'application/json',
            buffer: Buffer.from(JSON.stringify(report)),
          })
          const response = page.waitForResponse((r) =>
            r.url().endsWith('/import'),
          )
          await click('Import')
          check((await response).ok(), 'Import' + report.id)
          await page.waitForFunction(
            () => !document.querySelector('input[type=file]')?.value,
          )
        }
        await link('F-03').waitFor()
        await link('Assistant').click()
        await click('Analyze comparison')
        await link('F-03').waitFor()
        const task = state().Tasks.Alpha
        check(
          task.Nodes.length === 3 &&
            task.Draft.includes('F-03') &&
            task.Spent <= task.Budget,
          'EvidenceToDraft',
        )
        await link('F-03').click()
        await visible('Findings')
        check(
          page.url().endsWith('#reports/F-03') &&
            (await page.locator('.split .card a').count()) === 1,
          'HumanEvidenceReview',
        )
        await shot('review-source')
        const saved = sha(store)
        await service.stop()
        service = await start(dir)
        await open('pair')
        await visible('No grants')
        check(
          page.url().endsWith('#connections') &&
            saved === sha(store) &&
            task.ID === state().Tasks.Alpha.ID,
          'RestartKeepsWorkAndPairAlias',
        )
        await open('workflow/' + workflowId)
        await link(runId).waitFor()
        check(
          (await page.locator('#view h1').innerText()) === workflowId &&
            (await page.locator('#view .list a').count()) === 1,
          'RestartHistory',
        )
        await shot('restored')
        await link(runId).click()
        await page.getByRole('heading', { name: runId, exact: true }).waitFor()
        await page.locator('#view[data-page=run] pre').waitFor()
        check(
          (await page.locator('#view pre').innerText()) ===
            result.Output.join('\n') &&
            state().Workflows.at(-1).History.length === 1,
          'RestartSameResult',
        )
        break
      }
      case 1: {
        await open('run/demo/run-001')
        await ctx.grantPermissions(['clipboard-write', 'clipboard-read'], {
          origin: service.url,
        })
        const log = page.locator('#view pre')
        await log.getByText('[masked]', { exact: false }).waitFor()
        check(
          !(await outcome()).includes('QA_PRIVATE') &&
            (await log.locator('b').count()) === 0,
          'LiteralMasked',
        )
        await page.getByLabel('Filter output').fill('public')
        await log.selectText()
        await act()
        await click('Copy visible lines')
        await visible('Copied')
        const text = 'public <b>literal</b>'
        check(
          (await log.textContent()) === text &&
            (await page.evaluate(() => navigator.clipboard.readText())) ===
              text,
          'ClipboardOnlyPublic',
        )
        await done()
        break
      }
      case 2: {
        let status = 200,
          body = JSON.stringify({
            schema: 2,
            items: [
              {
                projectId: 'Alpha',
                workflowId: 'sample-01',
                state: 'succeeded',
              },
            ],
          })
        stub = require('node:http').createServer((req, res) => {
          res.setHeader('Access-Control-Allow-Origin', '*')
          res.setHeader(
            'Access-Control-Allow-Headers',
            'Authorization, Content-Type',
          )
          res.setHeader('Access-Control-Allow-Methods', 'GET, POST')
          if (req.method === 'OPTIONS') return res.end()
          if (req.url.endsWith('pair'))
            return res.end(
              JSON.stringify({
                schema: 2,
                token: 'temporary',
                projectId: 'Alpha',
              }),
            )
          res.writeHead(status)
          res.end(body)
        })
        await new Promise((resolve) => stub.listen(0, '127.0.0.1', resolve))
        const { target } = await paired(
          'http://127.0.0.1:' + stub.address().port + '/local/',
        )
        await target.locator('#refresh').focus()
        await act(target)
        for (const [code, value, error] of [
          [403, '', 'Forbidden'],
          [401, '', 'Unauthorized'],
          [429, '', 'RateLimited'],
          [500, '', 'ServerError'],
          [200, '', 'Empty'],
          [200, '{', 'Malformed'],
        ]) {
          status = code
          body = value
          await target.locator('#refresh').click()
          await target.getByText(error, { exact: true }).waitFor()
          check(
            (await target.locator('section').textContent()) === error &&
              (await target.locator('section a').count()) === 0,
            error,
          )
          if (code === 403) await done(target)
          check(
            await target.evaluate(() => window.privacyReads === 0),
            'NoPageStorage',
          )
        }
        status = 200
        body = JSON.stringify({
          schema: 2,
          items: [
            { projectId: 'Alpha', workflowId: 'demo', state: 'succeeded' },
          ],
        })
        const demo = await ctx.newPage()
        await demo.goto(extra + 'demo.html')
        await demo.bringToFront()
        const grantActive = () =>
          demo.evaluate(async () =>
            Boolean(await chrome.runtime.sendMessage({ kind: 'consent' })),
          )
        for (const phase of ['Denied', 'Granted', 'Revoked']) {
          if (phase === 'Granted') {
            await demo.locator('#record').click()
            await demo.getByText('● Recording this tab').waitFor()
          }
          if (phase === 'Revoked') {
            await demo.locator('#revoke').click()
            await demo.getByText('Demo access revoked').waitFor()
          }
          check(
            (await grantActive()) === (phase === 'Granted'),
            'DemoAccess' + phase,
          )
          await target.evaluate(() =>
            document.querySelector('#refresh').click(),
          )
          await target.locator('section a').first().waitFor()
          check(
            (await target.evaluate(() => window.privacyReads)) === 0 &&
              (await demo.evaluate(() => window.privacyReads)) === 0 &&
              (await target.locator('section').innerText()).includes(
                'succeeded',
              ),
            'StatusNoStorage' + phase,
          )
        }
        break
      }
      case 3: {
        const counts = async () => {
          const text = await page
            .locator('.stats b, .breakdown a b')
            .allTextContents()
          check(
            text.join() === '99,1,0,0,101,1' &&
              !(await outcome()).includes('Beta'),
            'AuthorizedCounts',
          )
        }
        await counts()
        const observations = page.locator('.observation-plot')
        check(
          (await observations.locator('text').allTextContents()).join() ===
            '100' &&
            (await observations.locator('title').textContent()).includes('99'),
          'GroupedObservations',
        )
        await link('Failed').focus()
        await act()
        await link('Failed').click()
        await link('WF-101').waitFor()
        check((await page.locator('.list>a').count()) === 1, 'FailedOnly')
        await done()
        await page.goBack()
        await link('WF-001').waitFor()
        await counts()
        await link('Next page').click()
        await link('WF-101').waitFor()
        check(
          (await page.locator('.list>a').count()) === 1 &&
            !(await outcome()).includes('WF-999'),
          'LastPage',
        )
        await page
          .locator('.breakdown')
          .getByText('Unknown', { exact: false })
          .click()
        await link('WF-100').waitFor()
        check((await page.locator('.list>a').count()) === 1, 'UnknownOnly')
        break
      }
      case 4: {
        const before = sha(store)
        await page
          .locator('.breakdown')
          .getByText('Unknown', { exact: false })
          .click()
        await link('WF-100').click()
        await link('history-WF-100').focus()
        await act()
        await link('history-WF-100').click()
        await visible('Last known running · live source unavailable')
        check(
          (await outcome()).includes('history · 2026') &&
            (await outcome()).includes('unknown'),
          'UnknownHistory',
        )
        await done()
        write(path.join(dir, 'observation.json'), {
          projectId: 'Alpha',
          workflowId: 'WF-100',
          runId: 'history-WF-100',
          observedAt: new Date(),
          state: 'running',
        })
        await click('Refresh')
        await visible('running')
        check(
          (await outcome()).includes('live ·') && sha(store) === before,
          'Recovery',
        )
        break
      }
      case 5: {
        const before = sha(store)
        await open('editor/demo')
        await visible('Valid · 2 steps')
        await page.locator('textarea').fill(cycle)
        await button('Save').focus()
        await act()
        await click('Save')
        await visible('CYCLE · steps[0].depends')
        check(
          before === sha(store) && state().Workflows[0].History.length === 0,
          'RevisionUnchanged',
        )
        await done()
        break
      }
      case 6: {
        const denials = () =>
          read(path.join(dir, 'audit.jsonl'))
            .split('\n')
            .filter((l) => l.includes('"allowed":false'))
        await page.getByLabel('Workflow ID').fill('WF-999')
        await button('Open workflow').focus()
        await act()
        await click('Open workflow')
        await visible('Unavailable')
        const first = await page.locator('#view').innerText()
        check(
          !first.includes('Beta') &&
            denials().length === 1 &&
            !denials()[0].includes('WF-999'),
          'AuditDeniedOnce',
        )
        await done()
        await open('workflow/absent')
        await visible('Unavailable')
        check(
          first === (await page.locator('#view').innerText()),
          'Indistinguishable',
        )
        break
      }
      case 7: {
        await open('editor/demo')
        await click('Validate')
        await visible('Valid · 2 steps')
        check(
          (await page.locator('.graph b').allTextContents()).join() ===
            'count,total',
          'Graph',
        )
        await button('Start').focus()
        await act()
        await click('Start')
        await page.locator('pre').filter({ hasText: 'total = 6' }).waitFor()
        const run = state().Workflows[0].History[0]
        check(run.Output.join() === 'count = 3,total = 6', 'Calculation')
        await page.reload()
        await visible(run.ID)
        check(
          state().Workflows[0].History.length === 1 &&
            (await page.locator('#view pre').innerText()) ===
              'count = 3\ntotal = 6',
          'SingleRun',
        )
        await done()
        break
      }
      case 8: {
        await open('run/WF-001/RUN-31')
        await link('Previous attempt').focus()
        await act()
        await link('Previous attempt').click()
        await visible('RUN-30')
        await ctx.setOffline(true)
        check(
          await page.evaluate(() =>
            fetch('api/v2/health').then(
              () => false,
              () => true,
            ),
          ),
          'Disconnected',
        )
        await visible('Offline · refresh to reconnect')
        await ctx.setOffline(false)
        await visible('●  API ready')
        check(
          (await outcome()).includes('failed') &&
            (await outcome()).includes('WF-001'),
          'ReconnectedParent',
        )
        await done()
        await link('WF-001').click()
        await link('RUN-31').waitFor()
        check(
          new Set(
            (await page.locator('.list a').allTextContents()).map((x) =>
              x.slice(0, 6),
            ),
          ).size === 31 && (await page.locator('.list a').count()) === 31,
          'DistinctHistory',
        )
        break
      }
      case 9: {
        await open('run/demo/run-001')
        await button('Diagnostics').focus()
        await page.keyboard.press('Enter')
        await click('Help')
        await button('Health').focus()
        await act()
        await click('Health')
        await page
          .locator('dialog pre')
          .filter({ hasText: 'API ready' })
          .waitFor()
        check(
          page.url().startsWith(service.url) && ctx.pages().length === 1,
          'SameOrigin',
        )
        await done()
        await page.evaluate(() =>
          fetch('api/v2/logout', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: '{}',
          }),
        )
        await click('Version')
        await visible('Session unavailable')
        await page.keyboard.press('Escape')
        await page.waitForFunction(
          () => !document.querySelector('dialog pre').textContent,
        )
        check(!(await page.locator('dialog').isVisible()), 'RevokedCleared')
        break
      }
      case 10: {
        await link('Inventory').click()
        await button('Blackcart').focus()
        await act()
        await click('Blackcart')
        await page
          .getByText('Optional package is absent', { exact: false })
          .waitFor()
        check(
          (await outcome()).includes('missing') &&
            (await outcome()).includes('local · unavailable'),
          'MissingReason',
        )
        await done()
        break
      }
      case 11: {
        await open('run/demo/run-001')
        await page.locator('#view pre').waitFor()
        const before = sha(store)
        await act()
        await service.stop()
        service = await start(dir)
        await open('workflow/demo')
        await link('run-001').waitFor()
        check(
          (await page.locator('.list a').count()) === 1 &&
            before === sha(store) &&
            state().Workflows[0].Suspended,
          'Retained',
        )
        await done()
        await link('run-001').click()
        await page.locator('#view pre').waitFor()
        check((await outcome()).includes('total = 6'), 'Output')
        break
      }
      case 12: {
        const { target, code } = await paired()
        const a = target.locator('section a').first()
        check(
          !(await target.locator('#code').inputValue()) &&
            (await a.getAttribute('href')) ===
              service.url + '#run/demo/run-001',
          'CleanLink',
        )
        await a.focus()
        await act(target)
        const next = ctx.waitForEvent('page')
        await a.click()
        const linked = await next
        await linked
          .getByText('run-001', { exact: true })
          .waitFor()
          .catch(async (e) => {
            if (probe)
              console.log(
                'Linked view:',
                (await linked.locator('body').innerText()).slice(0, 170),
              )
            throw e
          })
        await done(linked)
        await target.locator('summary').click()
        await target.locator('#code').fill(code)
        await target.locator('#pair').click()
        await target.getByText('Forbidden').waitFor()
        check(
          (await target.locator('section').innerText()) === 'Forbidden',
          'CodeReuse',
        )
        const again = await paired()
        await page.evaluate(() =>
          fetch('api/v2/revoke', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: '{}',
          }),
        )
        await again.target.locator('#refresh').click()
        await again.target.getByText('Unavailable').waitFor()
        check(
          (await again.target.locator('section a').count()) === 0,
          'Revoked',
        )
        break
      }
      case 13:
      case 14:
      case 15:
      case 16: {
        await page.goto(extra + 'demo.html')
        await page.bringToFront()
        const draft = async (
          text = 'Open Reports, select This month, then wait for Summary',
        ) => {
          await page.locator('#intent').fill(text)
          await click('Preview draft')
          await click('Approve')
          await visible('Approved for one replay')
        }
        if (n === 13) {
          const recordingPage = page.url()
          const recorder = page.locator('nav a[data-key="pair"]')
          await recorder.press('Enter')
          check(
            page.url() === recordingPage &&
              (await recorder.getAttribute('aria-current')) === 'page' &&
              (await page
                .locator('#recorder')
                .evaluate((e) => e === document.activeElement)),
            'RecorderNavigation',
          )
          await click('Record')
          await visible('● Recording this tab')
          await click('Reports')
          await act()
          await click('Pause')
          await click('Reports')
          check((await page.locator('li').count()) === 1, 'PausedExcluded')
          await click('Resume')
          await page.locator('#period').focus()
          await page.keyboard.press('t')
          await page.locator('#summary-table').waitFor()
          await click('Assert Summary visible')
          await click('Stop')
          const steps = await page.locator('li').allTextContents()
          if (probe) console.log(steps)
          check(
            steps.length === 3 &&
              steps[0].includes('openView') &&
              steps[1].includes('selectFilter') &&
              steps[2].includes('expectVisible'),
            'AllowlistedDraft',
          )
          await done()
        } else if (n === 14) {
          await draft()
          const original = await page.locator('li').allTextContents()
          await draft('Raporlar’ı aç, Bu ay’ı seç ve Özet’i bekle')
          check(
            JSON.stringify(original) ===
              JSON.stringify(await page.locator('li').allTextContents()),
            'IntentParity',
          )
          await button('Replay once').focus()
          await act()
          await click('Replay once')
          await visible('Completed once')
          const results = (await page.locator('pre').innerText())
            .split('\n')
            .map((x) => JSON.parse(x))
          check(
            results.length === 3 &&
              results.every(
                (r) =>
                  Object.keys(r).join() === 'stepId,duration,state,errorClass',
              ) &&
              (await countActions()) === 'Reports opened 1 · Filters applied 1',
            'Once',
          )
          await done()
          await click('Replay once')
          check(
            (await countActions()) === 'Reports opened 1 · Filters applied 1',
            'NoRepeat',
          )
        } else if (n === 15) {
          await page
            .locator('#reports-tab')
            .evaluate((b) => b.after(b.cloneNode(true)))
          await draft()
          await act()
          await click('Replay once')
          await visible('Select one of the highlighted controls')
          check(
            (await page.locator('.candidate').count()) === 2 &&
              (await countActions()) === 'No actions yet',
            'ZeroAmbiguous',
          )
          await done()
          await page
            .locator('.candidate')
            .evaluateAll((ns) => ns.forEach((n) => n.remove()))
          await draft()
          await click('Replay once')
          await visible('Missing control')
          check((await countActions()) === 'No actions yet', 'ZeroMissing')
          await page.evaluate(() => {
            const b = document.createElement('button')
            b.id = 'reports-tab'
            b.textContent = 'Reports'
            b.onclick = () =>
              (document.querySelector('#count').textContent = 'unexpected')
            document.querySelector('section').prepend(b)
          })
          await page.waitForTimeout(1250)
          check((await countActions()) === 'No actions yet', 'NoDelayedClick')
        } else {
          await click('Record')
          await visible('● Recording this tab')
          await click('Reports')
          await click('Pause')
          await act()
          const other = await ctx.newPage()
          await other.bringToFront()
          await other.goto('about:blank')
          await page.waitForFunction(
            () =>
              document
                .querySelector('#state')
                .textContent.includes('fresh approval'),
            null,
            { polling: 100 },
          )
          await page.bringToFront()
          await visible('Stopped · fresh approval required')
          check(
            (await page.locator('li').count()) === 1 &&
              (await countActions()) === 'Reports opened 1 · Filters applied 0',
            'TabStopped',
          )
          await done()
          await draft()
          await click('Replay once')
          await page.waitForFunction(() =>
            document.querySelector('pre').textContent.includes('s1'),
          )
          await click('Stop')
          await page.waitForFunction(() =>
            document.querySelector('#state').textContent.startsWith('Stopped'),
          )
          check(
            (await countActions()) === 'Reports opened 2 · Filters applied 0',
            'StopAfterOne',
          )
          await draft()
          await click('Replay once')
          await page.waitForFunction(() =>
            document.querySelector('pre').textContent.includes('s1'),
          )
          await click('Revoke demo access')
          await visible('Demo access revoked')
          await page.waitForTimeout(1150)
          await click('Replay once')
          await visible('Approval required')
          check(
            (await countActions()) === 'Reports opened 3 · Filters applied 0' &&
              !(await page.locator('ol').innerText()) &&
              !(await page.locator('pre').innerText()),
            'ReplayRevoked',
          )
          await draft()
          const cdp = await ctx.newCDPSession(page)
          await cdp.send('ServiceWorker.enable')
          await cdp.send('ServiceWorker.stopAllWorkers')
          await visible('Stopped · fresh approval required')
          await click('Replay once')
          await visible('Approval required')
          check(
            (await countActions()) === 'Reports opened 3 · Filters applied 0',
            'WorkerConsent',
          )
        }
        break
      }
      case 17: {
        await open('reports')
        for (const r of [reports.baseline, reports.baseline, reports.current]) {
          await page.locator('input[type=file]').setInputFiles({
            name: 'report.json',
            mimeType: 'application/json',
            buffer: Buffer.from(JSON.stringify(r)),
          })
          const response = page.waitForResponse((r) =>
            r.url().endsWith('/import'),
          )
          await click('Import')
          check((await response).ok(), 'Import')
          await page.waitForFunction(
            () => !document.querySelector('input[type=file]')?.value,
          )
        }
        await visible('Export preview')
        await act()
        check(
          state().Reports.Alpha.length === 2 &&
            state().Reports.Alpha[0].items.length === 2,
          'Idempotent',
        )
        const formats = []
        for (const k of ['JSON', 'Markdown']) {
          const d = page.waitForEvent('download')
          await click(k)
          formats.push(read(await (await d).path()))
        }
        const c = JSON.parse(formats[0])
        check(
          c.New.join() === 'F-03' &&
            c.Continuing.join() === 'F-02' &&
            c.Unresolved.join() === 'F-01' &&
            !c.Closed.length &&
            c.Partial &&
            formats[1] === (await page.locator('#view pre').innerText()),
          'Comparison',
        )
        await page.emulateMedia({ media: 'print' })
        check(
          (await page.locator('#view pre').isVisible()) &&
            (await page.locator('#view pre').innerText()) === formats[1],
          'PrintParity',
        )
        await page.emulateMedia({ media: 'screen' })
        await link('New (1)').click()
        await page.waitForFunction(
          () => !document.body.innerText.includes('Source · B-01'),
        )
        await done()
        break
      }
      case 18: {
        await link('Sources').focus()
        await act()
        await link('Sources').click()
        await visible('degraded')
        const text = await outcome()
        check(
          [
            'expired',
            'unknownLicenses',
            'operationDelta',
            'apiReady',
            'true',
            'unverified',
          ].every((x) => text.includes(x)),
          'Sources',
        )
        await done()
        break
      }
      case 19:
      case 20:
      case 21: {
        await open('analysis')
        if (n === 20) await page.locator('input').fill('20')
        if (n === 19) {
          await button('Analyze comparison').focus()
          await act()
        }
        await click('Analyze comparison')
        await visible('running')
        if (n === 20) {
          await click('Pause')
          await visible('paused')
          await act()
          await click('New findings only')
          await visible('Scope · new')
          await click('New findings only')
          await click('Resume')
          await visible('budget paused')
          const task = state().Tasks.Alpha
          check(
            task.Instructions.length === 1 &&
              task.Spent === 20 &&
              task.Nodes.filter((n) => n.Cost).length === 1,
            'BudgetAndScope',
          )
          await done()
          await page.reload()
          await visible('budget paused')
          check((await button('Pause').count()) === 0, 'Historical')
        } else {
          await link('F-03').waitFor()
          if (n === 19) {
            check(
              (await page.locator('[data-task]').count()) === 3 && mcp(dir),
              'RolesAndClients',
            )
            await done()
            const ids = await page
              .locator('[data-task]')
              .evaluateAll((nodes) => nodes.map((x) => x.dataset.task))
            await page.reload()
            await link('F-03').waitFor()
            check(
              ids.join() ===
                (
                  await page
                    .locator('[data-task]')
                    .evaluateAll((ns) => ns.map((x) => x.dataset.task))
                ).join(),
              'SavedIDs',
            )
          } else {
            await button('Analyze comparison').focus()
            await page.keyboard.press('Tab')
            check(
              await link('F-03').evaluate(
                (a) =>
                  a === document.activeElement && a.matches(':focus-visible'),
              ),
              'KeyboardReview',
            )
            await act()
            await link('F-03').click()
            await visible('Source · C-01')
            check(
              state().Tasks.Alpha.Draft.join() === 'F-03' &&
                (await outcome()).includes('Alpha'),
              'LinkedDraft',
            )
            await done()
          }
        }
        break
      }
      default:
        throw Error('MissingCase')
    }
    if (n === 3) {
      await page.setViewportSize({ width: 360, height: 720 })
      await page
        .getByRole('button', { name: 'Expand navigation' })
        .press('Enter')
      await page.locator('nav a').first().waitFor()
      for (const width of [360, 390]) {
        await page.setViewportSize({ width, height: 720 })
        await visible('Workflows')
        for (const zoom of [1, 2]) {
          await page.evaluate((zoom) => {
            document.documentElement.style.zoom = zoom
          }, zoom)
          check(
            await page.evaluate(
              () =>
                document.documentElement.scrollWidth <= innerWidth &&
                navigator.language === 'tr-TR' &&
                document.documentElement.lang === 'en' &&
                !document.querySelector('#lang'),
            ),
            'NarrowLayout-' + width + '-' + zoom,
          )
        }
        await page.evaluate(() => (document.documentElement.style.zoom = '1'))
        await page.locator('nav a').first().focus()
        for (let i = 0; i < 5; i++) {
          await page.keyboard.press('Tab')
          check(
            await page.evaluate(() => document.activeElement.tagName === 'A'),
            'KeyboardNavigation',
          )
        }
      }
    }
    check(unapproved === 0, 'LocalOnly')
    if (!probe && n !== 0 && (!captures.action || !captures.outcome))
      throw Error('Missing images')
    if (!probe && (n === 0 || (captures.action && captures.outcome)))
      for (const [name, data] of Object.entries(captures))
        fs.writeFileSync(path.join(folder, name + '.png'), data)
    return { status: 'PASS', passed: assertions.length, failed: 0 }
  } catch (e) {
    console.log(
      'Issue',
      n,
      e.name,
      e.message.split('\n')[0].slice(0, 70),
      probe
        ? e.message
            .split('\n')
            .find((x) => x.includes('waiting for'))
            ?.slice(0, 120)
        : '',
      e.stack
        ?.split('\n')
        .find((l) => l.includes('run.cjs'))
        ?.split('run.cjs:')
        .pop(),
    )
    if (probe && page && !page.isClosed())
      console.log(
        (await outcome())
          .slice(0, 160)
          .replaceAll(/127\.0\.\d+\.\d+/g, '[local]'),
      )
    out.code =
      e.message === 'Privacy' ? 'PRIVACY_BLOCKED' : 'ASSERTION_OR_TIMEOUT'
    return {
      status: 'FAIL',
      passed: assertions.filter((x) => x.ok).length,
      failed: 1,
    }
  } finally {
    out.assertions = assertions
    stub?.close()
    await ctx?.close()
    await service?.stop()
    fs.rmSync(tmp, { recursive: true, force: true })
  }
}
async function runAll() {
  fs.mkdirSync(path.dirname(root), { recursive: true })
  fs.mkdirSync(root)
  write(path.join(root, 'builds.json'), manifest)
  const digest = sha(path.join(root, 'builds.json'))
  write(path.join(root, 'execution.json'), {
    probe,
    platform: manifest.platform,
    browser: 'Chromium',
    digest,
  })
  let failed = false
  const log = {}
  for (let stage = 0; stage <= 4; stage++) {
    const dir = path.join(root, 'S' + stage)
    helper('init', dir, '--stage', 'S' + stage)
    const file = path.join(dir, 'run.json'),
      results = json(file)
    results.candidateSha256 = digest
    for (const cid of Object.keys(results.cases)) {
      const n = Number(cid.slice(-2))
      if (
        process.env.CASES &&
        !process.env.CASES.split(',').includes(String(n))
      )
        continue
      const out = (log[cid] = {})
      const t = Date.now()
      const r = await workflow(n, path.join(dir, cid), out)
      out.elapsedMs = Date.now() - t
      out.status = r.status
      results.cases[cid] = r
      console.log(cid, r.status, r.passed)
      if (r.status !== 'PASS') failed = true
      write(path.join(root, 'assertions.json'), log)
      write(file, results)
    }
    write(file, results)
    if (probe) continue
    helper('render', dir)
    const browser = await chromium.launch({
      channel: 'chromium',
      headless: true,
      args: [
        '--disable-background-networking',
        '--disable-sync',
        '--host-resolver-rules=MAP * ~NOTFOUND',
      ],
    })
    try {
      const report = await browser.newPage({
        viewport: { width: 1000, height: 500 },
        locale: 'en-US',
        timezoneId: 'UTC',
      })
      await report.goto(pathToFileURL(path.join(dir, 'results.html')).href)
      await report.screenshot({
        path: path.join(dir, 'results.png'),
        fullPage: true,
      })
    } finally {
      await browser.close()
    }
    try {
      helper('index', dir)
    } catch {
      failed = true
    }
  }
  if (
    (!probe && !process.env.CASES) ||
    (probe && process.env.CASES?.split(',').includes('0'))
  ) {
    const folder = path.join(root, 'supplement')
    fs.mkdirSync(folder)
    const out = {}
    const result = await workflow(0, folder, out)
    write(path.join(folder, 'result.json'), {
      ...result,
      ...out,
      candidateSha256: digest,
    })
    console.log('Integrated workspace', result.status, result.passed)
    if (result.status !== 'PASS') failed = true
  }
  if (failed || probe || process.env.CASES) process.exitCode = 1
}
runAll().catch((e) => {
  console.error(e.name, e.message.split('\n')[0])
  process.exitCode = 1
})
