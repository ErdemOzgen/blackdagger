// Launch the real management service with fresh credentials in an isolated workspace.
const fs = require('node:fs'),
  path = require('node:path'),
  os = require('node:os')
const { spawn } = require('node:child_process'),
  { once } = require('node:events')
const { randomBytes, createHash } = require('node:crypto'),
  assert = require('node:assert/strict')
const { chromium } = require('playwright')
const binary = path.resolve('blackdagger/bin/management')
const output = path.resolve(process.argv[2] || 'artifacts/operations')
const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'bd-ops-'))
const sha = (bytes) => createHash('sha256').update(bytes).digest('hex')
const key = randomBytes(32).toString('hex'),
  password = randomBytes(32).toString('hex')
for (const [file, value] of [
  ['auth', password],
  ['key', key],
])
  fs.writeFileSync(path.join(dir, file), value, { mode: 0o600 })
const app = spawn(
  binary,
  [
    '-data',
    'data',
    '-base',
    '/local/',
    '-port',
    '0',
    '-no-browser',
    '-access-file',
    'auth',
    '-mcp-key-file',
    'key',
    '-mcp-review',
  ],
  {
    cwd: dir,
    env: { HOME: dir, TZ: 'UTC' },
    stdio: ['ignore', 'pipe', 'ignore'],
  },
)
let browser
const data = {
  status: 'FAIL',
  candidate: sha(fs.readFileSync(binary)),
  platform: process.platform + '-' + process.arch,
  checks: [],
  captures: {},
}
const yaml = `name: nightly-etl
actions:
  notify.local:
    input_schema:
      type: object
      additionalProperties: false
      required: [text]
      properties:
        text: {type: string}
    template:
      action: log.write
      with: {message: 'Report {{ .input.text }}'}
steps:
  - name: orders
    action: jq.filter
    with: {expression: '.items | length', json: '{"items":[12,15,17,22]}'}
  - name: customers
    action: jq.filter
    with: {expression: '.items | unique | length', json: '{"items":[8,9,9]}'}
  - name: validate
    depends: [orders, customers]
    action: notify.local
    with: {text: checked}
  - name: release
    depends: [validate]
    action: human.task
    with: {message: Approve the reviewed report}
  - name: publish
    depends: [release]
    action: artifact.write
    with: {key: summary, value: 'Reviewed'}
`
const notes = `# Nightly ETL runbook
Check the two input counts and confirm the review before saving the local report.

## Owners
| Area | Role | Handoff |
| --- | --- | --- |
| Source data | Data operations | Validate the counts |
| Review | Analyst | Inspect the approval step |
| Reporting | Publisher | Verify the summary artifact |

## If a step fails
1. Select the failed step and inspect its masked output.
2. Check the revision and the input count before retrying.
3. Review the report before approving release.`
async function test() {
  fs.mkdirSync(output, { recursive: true })
  assert.ok(
    !fs.existsSync(path.join(output, 'result.json')),
    'Use a fresh destination',
  )
  const [line] = await once(app.stdout, 'data', {
    signal: AbortSignal.timeout(15000),
  })
  const base = line.toString().match(/http:\/\/127\.0\.0\.1:\d+\/local\//)[0]
  const check = (id, value) => {
    assert.ok(value, id)
    data.checks.push(id)
  }
  const rpc = async (method, params = {}) => {
    const res = await fetch(base + 'mcp', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Accept: 'application/json, text/event-stream',
        Authorization: 'Bearer ' + key,
      },
      body: JSON.stringify({ jsonrpc: '2.0', id: 1, method, params }),
    })
    assert.equal(res.status, 200)
    return (await res.json()).result
  }
  const tool = async (name, args = {}) => {
    const res = await rpc('tools/call', { name, arguments: args })
    return JSON.parse(res.content[0].text)
  }
  const request = async (name, args) =>
    tool(name, { workflowId: 'demo', ...args })
  check('Unauthenticated', (await fetch(base + 'mcp')).status === 401)
  const init = await rpc('initialize', { protocolVersion: '2025-11-25' })
  check('Initialize', init.serverInfo.name === 'blackdagger')
  const tools = (await rpc('tools/list')).tools
  check(
    'Tools',
    tools.length === 12 &&
      tools.filter((t) => !t.annotations.readOnlyHint).length === 3,
  )
  browser = await chromium.launch({
    channel: 'chromium',
    args: [
      '--disable-background-networking',
      '--disable-sync',
      '--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1',
    ],
  })
  data.browser = browser.version()
  const p = await browser.newPage({
    viewport: { width: 1540, height: 1040 },
    locale: 'en-US',
    timezoneId: 'UTC',
    httpCredentials: { username: 'local', password },
  })
  const errors = []
  p.on('pageerror', (e) => errors.push(e.name))
  await p.route('**/*', (r) => {
    if (r.request().url().startsWith(base)) return r.continue()
    errors.push('EXTERNAL')
    return r.abort()
  })
  p.setDefaultTimeout(5000)
  const go = async (route) => {
    await p.goto(base + '#' + route)
    await p.locator('#view[data-page="' + route.split('/')[0] + '"]').waitFor()
  }
  const button = (name) => p.getByRole('button', { name, exact: true })
  const capture = async (name) => {
    await p.evaluate(async () => {
      await document.fonts.ready
      scrollTo(0, 0)
    })
    const body = await p.locator('body').innerText()
    assert.doesNotMatch(
      body,
      /QA_PRIVATE|127\.0|localhost|https?:|@|\/Users\/|\/private\/|chrome-extension|BEGIN PRIVATE|[a-zA-Z]:\\/,
    )
    assert.ok(!body.includes(password) && !body.includes(key))
    assert.ok(
      await p.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    )
    await p.mouse.move(0, 0)
    data.captures[name] = sha(
      await p.screenshot({
        path: path.join(output, name + '.png'),
        fullPage: true,
        animations: 'disabled',
      }),
    )
  }
  const proposal = await request('preview_change', {
    target: 'workflow',
    revision: 1,
    text: yaml,
  })
  const apply = () => tool('apply_change', { reviewId: proposal.reviewId })
  check(
    'PreviewNoWrite',
    proposal.reviewId &&
      (await request('get_workflow_steps')).revision === 1 &&
      (await apply()).error,
  )
  await go('connections')
  await p.locator('.proposal-diff').waitFor()
  await button('Approve').focus()
  await capture('mcp-preview')
  await button('Approve').click()
  await p.getByText('Approved · waiting for client to apply').waitFor()
  check(
    'HumanApproval',
    (await apply()).revision === 2 && (await apply()).error,
  )
  await button('Refresh proposals').click()
  await p.getByText('No pending proposals.').waitFor()
  await capture('mcp-applied')
  await go('editor/demo')
  await p.locator('.dag-step').filter({ hasText: 'validate' }).click()
  check(
    'SelectStep',
    await p
      .locator('textarea')
      .evaluate((e) =>
        e.value.slice(e.selectionStart, e.selectionEnd).includes('validate'),
      ),
  )
  check(
    'VisibleEdges',
    await p
      .locator('.dag-canvas svg')
      .evaluate(
        (svg) =>
          svg.clientWidth === svg.parentElement.clientWidth &&
          svg.clientHeight === svg.parentElement.clientHeight &&
          svg.querySelectorAll('path').length === 8,
      ),
  )
  await capture('editor')
  await go('wiki/demo')
  await button('Edit').click()
  const book = p.getByLabel('Runbook text')
  await book.fill(notes)
  await button('Preview').click()
  await p.locator('.wiki-body table').waitFor()
  await capture('wiki-preview')
  await button('Save').click()
  await p.getByText('Saved · revision 1').waitFor()
  await capture('wiki-saved')
  check(
    'WikiRead',
    (await request('get_wiki')).text === notes &&
      (await tool('search_wiki', { search: 'ETL' })).workflowIds.join() ===
        'demo',
  )
  await button('Edit').click()
  await book.fill(notes + '\n4. Check the local history.')
  await button('Save').click()
  await p.getByText('Saved · revision 2').waitFor()
  await p.getByLabel('Page history').selectOption('1')
  check(
    'WikiHistory',
    !(await p.locator('.wiki-body').innerText()).includes('local history'),
  )
  await go('terminal/demo')
  const prompt = p.getByLabel('Workflow command')
  const command = async (line) => {
    await prompt.fill(line)
    await prompt.press('Enter')
    await p.waitForFunction(
      () => !document.querySelector('.cmd-line input').disabled,
    )
  }
  await command('system')
  await command('validate')
  await command('steps')
  await prompt.fill('start')
  await capture('terminal-start')
  await prompt.press('Enter')
  await p.getByText('Inspect attempt ↗').waitFor()
  await command('timing')
  check(
    'Terminal',
    (await p.locator('.cmd-buffer').innerText()).includes('waiting'),
  )
  await capture('terminal-result')
  await p.getByText('Inspect attempt ↗').click()
  await button('Approve').waitFor()
  const runId = p.url().split('/').at(-1)
  check(
    'AwaitingOperator',
    (await request('get_run_steps', { runId })).steps[4].state === 'pending',
  )
  await button('Approve').focus()
  await capture('run-waiting')
  await button('Approve').click()
  await p.locator('.dag-step.succeeded').nth(4).waitFor()
  check(
    'MeasuredSteps',
    (await request('get_run_steps', { runId })).steps.every(
      (s) => s.state === 'succeeded' && s.durationNs >= 0,
    ),
  )
  await button('YAML').click()
  check(
    'GraphFits',
    await p
      .locator('.dag-scroll')
      .evaluate((el) => el.clientHeight >= el.scrollHeight),
  )
  await capture('run-source')
  await p.locator('.dag-step').filter({ hasText: 'validate' }).click()
  check(
    'IsolatedLog',
    (await p.locator('#view pre').innerText()) === 'validate = Report checked',
  )
  await capture('step-log')
  await button('Run summary').click()
  check(
    'RestoredLog',
    (await p.locator('#view pre').innerText()).includes(
      'publish = stored summary',
    ),
  )
  await go('editor/demo')
  await p
    .locator('textarea')
    .fill(
      yaml
        .replace('artifact.write', 'artifact.read')
        .replace(", value: 'Reviewed'", '')
        .replace('human.task', 'log.write'),
    )
  await button('Save').click()
  await p.getByText('Revision 3').waitFor()
  await button('Start').click()
  await p.locator('.dag-step.failed').waitFor()
  check(
    'FailureLog',
    (await p.locator('#view pre').innerText()) === 'publish = NOT_FOUND',
  )
  await capture('run-error')
  await button('Retry').click()
  await p.getByText(/Attempt 2 · history/).waitFor()
  check('RetryParent', await p.getByText(/Previous attempt/).isVisible())
  await go('run/demo/' + runId)
  await button('YAML').click()
  check(
    'PinnedSource',
    (await p.locator('.source-lines').innerText()).includes('artifact.write'),
  )
  for (const route of [
    'run/demo/' + runId,
    'editor/demo',
    'wiki/demo',
    'terminal/demo',
    'connections',
  ]) {
    await p.setViewportSize({ width: 390, height: 844 })
    await go(route)
    check(
      'Narrow-' + route.split('/')[0],
      await p.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    )
  }
  await go('library')
  await button('New review workflow').click()
  await p.getByText('Valid · 5 steps').waitFor()
  check(
    'CreateReview',
    (await p.locator('textarea').inputValue()).trim() === yaml.trim() &&
      p.url().split('/').at(-1) !== 'demo',
  )
  await go('terminal/demo')
  await command('system; invalid')
  check(
    'RejectFreeText',
    (await p.locator('.cmd-buffer').innerText()).includes(
      'single workflow command',
    ),
  )
  check('Local', errors.length === 0)
  data.status = 'PASS'
  const results = await browser.newPage({
    viewport: { width: 1000, height: 820 },
  })
  await results.setContent(
    '<style>body{background:#171617;color:white;font:16px/1.5 system-ui;margin:38px}li{padding:4px 8px;border-bottom:1px solid #444}strong{float:right;color:#7ad69b}</style><h1>BlackDagger · Workflow inspection</h1><p>' +
      data.platform +
      ' · ' +
      data.candidate.slice(0, 12) +
      '</p><ol>' +
      data.checks
        .map((test) => '<li>' + test + '<strong>PASS</strong></li>')
        .join('') +
      '</ol>',
  )
  data.captures.results = sha(
    await results.screenshot({
      path: path.join(output, 'results.png'),
      fullPage: true,
    }),
  )
  fs.writeFileSync(
    path.join(output, 'result.json'),
    JSON.stringify(data, null, 2) + '\n',
  )
  console.log('PASS', data.checks.length, Object.keys(data.captures).length)
}
test()
  .catch((e) => {
    console.error(
      data.checks.at(-1),
      e.name,
      e.message
        .replaceAll(key, '[redacted]')
        .replaceAll(password, '[redacted]')
        .slice(0, 350),
    )
    process.exitCode = 1
  })
  .finally(async () => {
    await browser?.close()
    if (app.exitCode === null) {
      app.kill()
      await once(app, 'exit')
    }
    fs.rmSync(dir, { recursive: true, force: true })
  })
