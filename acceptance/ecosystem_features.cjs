// End-to-end browser verification for BlackDagger ecosystem improvements:
// dedicated admin role & session termination, 15 offline templates, editor version history,
// graph zoom, human approval metadata, 105+ attempt history pagination, cross-page masked
// log navigation & safe search, multi-page folder Wiki, and scoped MCP Connections UI.
const assert = require('node:assert/strict')
const { once } = require('node:events')
const { spawn } = require('node:child_process')
const { randomBytes, createHash } = require('node:crypto')
const fs = require('node:fs')
const os = require('node:os')
const path = require('node:path')
const { chromium } = require('playwright')

const binary = path.resolve('blackdagger/bin/management')
const output = path.resolve(process.argv[2] || 'artifacts/pass2/features')
const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'bd-eco-'))
const sha = (bytes) => createHash('sha256').update(bytes).digest('hex')

const opPass = randomBytes(32).toString('hex')
const adminPass = randomBytes(32).toString('hex')
const mcpKey = randomBytes(32).toString('hex')

for (const [file, value] of [
  ['op.key', opPass],
  ['admin.key', adminPass],
  ['mcp.key', mcpKey],
])
  fs.writeFileSync(path.join(dir, file), value, { mode: 0o600 })

// Seed a workspace with a 105-attempt workflow + retry lineage + 250-line masked log
// and two synthetic reports for scoped compare_reports testing.
const dataDir = path.join(dir, 'data')
fs.mkdirSync(dataDir, { mode: 0o700 })
const longLines = Array.from({ length: 250 }, (_, i) => `step_${i} = ok item ${i}`)
longLines[180] = 'secret_step = token=hidden-val QA_PRIVATE_47'
longLines[220] = 'finish = ok-marker-220'
const nowMs = Date.UTC(2026, 11, 19, 12, 0, 0)
const attempts = Array.from({ length: 105 }, (_, idx) => {
  const n = idx + 1
  const rec = {
    ID: `RUN-${String(n).padStart(3, '0')}`,
    Attempt: n,
    Revision: 1,
    State: n === 104 ? 'failed' : 'succeeded',
    At: new Date(nowMs + n * 1000).toISOString(),
    Output: n === 105 ? longLines : [`count = ${n}`],
  }
  if (n === 105) rec.Parent = 'RUN-104'
  return rec
})
const sampleYaml = fs.readFileSync(
  path.resolve('plan/fixtures/success.yaml'),
  'utf8',
)
fs.writeFileSync(
  path.join(dataDir, 'workspace.json'),
  JSON.stringify({
    Schema: 2,
    Workflows: [
      {
        ID: 'demo',
        Project: 'Alpha',
        Revision: 1,
        YAML: sampleYaml,
        History: [],
      },
      {
        ID: 'batch-history',
        Project: 'Alpha',
        Revision: 1,
        YAML: sampleYaml,
        History: attempts,
      },
    ],
    Reports: {
      Alpha: [
        {
          id: 'B-01',
          partial: false,
          items: [
            { id: 'F-01', rule: 'R1', location: 'svc-a' },
            { id: 'F-02', rule: 'R2', location: 'svc-b' },
          ],
        },
        {
          id: 'C-01',
          partial: true,
          items: [
            { id: 'F-02', rule: 'R2', location: 'svc-b' },
            { id: 'F-03', rule: 'R3', location: 'svc-c' },
          ],
        },
      ],
    },
    Tasks: {},
  }),
)

const app = spawn(
  binary,
  [
    '-data',
    dataDir,
    '-base',
    '/local/',
    '-port',
    '0',
    '-no-browser',
    '-access-file',
    'op.key',
    '-admin-access-file',
    'admin.key',
    '-admin-user',
    'admin',
    '-mcp-key-file',
    'mcp.key',
    '-mcp-review',
    '-mcp-scopes',
    'evidence,inventory,docs',
  ],
  {
    cwd: dir,
    env: { HOME: dir, TZ: 'UTC', BLACKDAGGER_GOTTY_ENABLED: 'true' },
    stdio: ['ignore', 'pipe', 'ignore'],
  },
)

const result = {
  status: 'FAIL',
  candidate: sha(fs.readFileSync(binary)),
  platform: process.platform + '-' + process.arch,
  checks: [],
  captures: {},
}
let browser

async function run() {
  fs.mkdirSync(output, { recursive: true })
  const [line] = await once(app.stdout, 'data', {
    signal: AbortSignal.timeout(15000),
  })
  const base = line.toString().match(/http:\/\/127\.0\.0\.1:\d+\/local\//)[0]
  const origin = new URL(base).origin
  const check = (id, ok) => {
    assert.ok(ok, id)
    result.checks.push(id)
  }

  // Verify scoped HTTP MCP (17 tools) and strict AI-vs-admin separation first.
  const mcpRpc = async (method, params = {}, proto = '2025-11-25') => {
    const r = await fetch(base + 'mcp', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: 'Bearer ' + mcpKey,
        'MCP-Protocol-Version': proto,
      },
      body: JSON.stringify({ jsonrpc: '2.0', id: 1, method, params }),
    })
    assert.equal(r.status, 200)
    return (await r.json()).result
  }
  const init2024 = await mcpRpc(
    'initialize',
    { protocolVersion: '2024-11-05' },
    '2024-11-05',
  )
  check('MCPProtocol2024Interop', init2024.protocolVersion === '2024-11-05')
  const tools = (await mcpRpc('tools/list')).tools
  check(
    'MCPScoped17Tools',
    tools.length === 17 &&
      tools.some((t) => t.name === 'compare_reports') &&
      tools.some((t) => t.name === 'get_tool_inventory') &&
      tools.some((t) => t.name === 'validate_workflow') &&
      tools.some((t) => t.name === 'list_wiki_pages'),
  )
  const cmpRes = await mcpRpc('tools/call', {
    name: 'compare_reports',
    arguments: {},
  })
  check(
    'MCPCompareReports',
    !cmpRes.isError && cmpRes.content[0].text.includes('F-03'),
  )
  const invRes = await mcpRpc('tools/call', {
    name: 'get_tool_inventory',
    arguments: {},
  })
  check(
    'MCPToolInventory',
    !invRes.isError && invRes.content[0].text.includes('Blackcart'),
  )
  for (const deniedRoute of [
    'api/v2/system-terminal',
    'api/v2/admin/sessions',
    'api/v2/admin/audit',
  ]) {
    const r = await fetch(base + deniedRoute, {
      headers: {
        Authorization: 'Bearer ' + mcpKey,
        Accept: 'text/event-stream',
      },
    })
    assert.ok([401, 403, 404].includes(r.status), deniedRoute)
  }
  check('MCPDeniedAdminRoutes', true)

  browser = await chromium.launch({
    channel: 'chromium',
    args: [
      '--disable-background-networking',
      '--disable-sync',
      '--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1',
    ],
  })
  result.browser = browser.version()

  const errors = []
  const newContext = async (username, password, viewport = { width: 1440, height: 940 }) => {
    const ctx = await browser.newContext({
      viewport,
      locale: 'en-US',
      timezoneId: 'UTC',
      serviceWorkers: 'block',
      httpCredentials: { origin, username, password },
    })
    await ctx.route('**/*', (r) => {
      if (r.request().url().startsWith(base)) return r.continue()
      errors.push('EXTERNAL:' + r.request().url())
      return r.abort()
    })
    return ctx
  }

  const capture = async (page, name, fullPage = true) => {
    await page.evaluate(async () => {
      await document.fonts.ready
      scrollTo(0, 0)
    })
    const body = await page.locator('body').innerText()
    assert.doesNotMatch(
      body,
      /QA_PRIVATE|127\.0|localhost|https?:|@|\/Users\/|\/private\/|chrome-extension|BEGIN PRIVATE|[a-zA-Z]:\\/,
    )
    assert.ok(
      !body.includes(opPass) && !body.includes(adminPass) && !body.includes(mcpKey),
    )
    assert.ok(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
      'overflow:' + name,
    )
    await page.mouse.move(0, 0)
    result.captures[name] = sha(
      await page.screenshot({
        path: path.join(output, name + '.png'),
        fullPage,
        animations: 'disabled',
      }),
    )
  }

  // 1. Operator context: verify role separation (no System Terminal, admin routes denied).
  const opCtx = await newContext('operator', opPass)
  const opPage = await opCtx.newPage()
  opPage.on('pageerror', (e) => errors.push('op:' + e.message))
  opPage.setDefaultTimeout(7500)
  await opPage.goto(base)
  await opPage.locator('#ready').filter({ hasText: 'API ready' }).waitFor()
  check(
    'OperatorNoSystemTerminal',
    (await opPage.getByRole('button', { name: 'System Terminal', exact: true }).count()) === 0,
  )
  const opAdminStatus = await opPage.evaluate(async () =>
    (await fetch('api/v2/admin/sessions')).status,
  )
  check('OperatorDeniedAdminAPI', opAdminStatus === 404)
  await capture(opPage, '01-operator-no-admin', false)

  // 2. Dedicated Admin context: System Terminal + integrated Administration + session revocation.
  const adminCtx = await newContext('admin', adminPass)
  const page = await adminCtx.newPage()
  page.on('pageerror', (e) => errors.push('admin:' + e.message))
  page.setDefaultTimeout(7500)
  await page.goto(base)
  await page.locator('#ready').filter({ hasText: 'API ready' }).waitFor()
  check(
    'AdminBadgeVisible',
    (await page.locator('#project').innerText()).includes('Admin'),
  )
  const stBtn = page.getByRole('button', { name: 'System Terminal', exact: true })
  await stBtn.click()
  const panel = page.locator('#system-stream')
  await panel.getByText('Live', { exact: true }).waitFor()
  await panel.locator('.gt-output').getByText(/GC cycles/).nth(1).waitFor()
  check(
    'AdminSystemTerminalStrictDOM',
    (await panel.locator('iframe,input,textarea,[contenteditable=true],a').count()) === 0 &&
      (await panel.locator('.gt-label').innerText()).includes('Admin'),
  )
  await capture(page, '02-admin-system-terminal', false)

  await panel.getByRole('button', { name: 'Administration', exact: true }).click()
  await panel.getByText('Dedicated admin role').waitFor()
  await panel.getByText('Active sessions (2)').waitFor()
  await capture(page, '03-admin-panel-before-revoke', false)

  // Terminate operator's session from Administration UI.
  await panel.getByRole('button', { name: 'Terminate', exact: true }).click()
  await panel.getByText('Active sessions (1)').waitFor()
  const opAfterRevoke = await opPage.evaluate(async () =>
    (await fetch('api/v2/workflows')).status,
  )
  check('AdminRevokedOperatorSession', opAfterRevoke === 404)
  await capture(page, '04-admin-panel-after-revoke', false)

  // Jump directly from System Terminal Administration to a run's masked output.
  await panel.getByRole('button', { name: 'Masked output', exact: true }).first().click()
  await panel.waitFor({ state: 'detached' })
  await page.locator('#view[data-page="run"]').waitFor()
  check('SystemTerminalJumpToMaskedOutput', page.url().includes('#run/batch-history/'))

  // 3. 105+ attempt History pagination + retry lineage + cross-page masked log search.
  await page.goto(base + '#workflow/batch-history')
  await page.locator('#view[data-page="workflow"]').waitFor()
  await page.getByText('105 attempts', { exact: true }).waitFor()
  check('History105FirstPage', (await page.locator('.list > a').count()) === 100)
  await page.getByRole('link', { name: 'Next page' }).click()
  await page.waitForFunction(() => document.querySelectorAll('.list > a').length === 5)
  check('History105SecondPage', (await page.locator('.list > a').count()) === 5)
  await capture(page, '09-history-105-paginated', false)

  // Verify forward & backward retry lineage (RUN-104 <-> RUN-105).
  await page.goto(base + '#run/batch-history/RUN-104')
  await page.getByRole('button', { name: /Next retry · RUN-105/ }).waitFor()
  await page.getByRole('button', { name: /Next retry · RUN-105/ }).click()
  await page.getByRole('link', { name: /Previous attempt · RUN-104/ }).waitFor()
  check('BidirectionalRetryLineage', true)

  // Verify 250-line masked output pagination & zero-secret cross-page search.
  await page.getByText('Lines 1–100 of 250').waitFor()
  await page.getByRole('link', { name: 'Next 100 lines' }).click()
  await page.getByText('Lines 101–200 of 250').waitFor()
  await page.getByRole('link', { name: 'Previous 100 lines' }).waitFor()
  const filterInput = page.getByLabel('Filter output')
  await filterInput.fill('QA_PRIVATE_47')
  await page.getByRole('button', { name: 'Search all pages' }).click()
  await page.getByText('0 matching lines').waitFor()
  check('CrossPageSearchZeroSecretOracle', true)
  await filterInput.fill('ok-marker-220')
  await page.getByRole('button', { name: 'Search all pages' }).click()
  await page.getByText('1 matching line').waitFor()
  check(
    'CrossPageSearchPublicMatch',
    (await page.locator('#view pre').innerText()).includes('finish = ok-marker-220'),
  )
  await capture(page, '10-masked-log-search', false)

  // 4. 30 offline templates + Change approval workflow + Editor version history + Graph zoom + Human approval note.
  await page.goto(base + '#library')
  await page.locator('#view[data-page="library"]').waitFor()
  check('Library30Templates', (await page.locator('[data-template]').count()) === 30)
  await capture(page, '05-library-15-templates', true)
  await page.locator('[data-template="change-approval"] button').click()
  await page.locator('#view[data-page="editor"]').waitFor()
  await page.getByText('Valid · 5 steps').waitFor()
  const editorArea = page.locator('#view textarea')
  const origYaml = await editorArea.inputValue()
  await editorArea.fill(origYaml.replace('4-services-staged', '5-services-staged'))
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  await page.getByText('Revision 2').waitFor()
  const revSel = page.getByLabel('Workflow version history')
  await revSel.selectOption('1')
  await page.getByText('Selected revision 1').waitFor()
  await page.locator('details summary').filter({ hasText: 'Portable action reference' }).click()
  check('EditorVersionHistoryAndActionRef', true)
  await capture(page, '06-editor-version-history', true)
  await page.getByRole('button', { name: 'Close history preview' }).click()

  await page.getByRole('button', { name: 'Start', exact: true }).click()
  await page.locator('#view[data-page="run"]').waitFor()
  await page.getByRole('button', { name: 'Approve', exact: true }).waitFor()
  await page.getByLabel('Decision note').fill('Verified staged plan offline')
  await capture(page, '07-human-approval-waiting', true)
  await page.getByRole('button', { name: 'Approve', exact: true }).click()
  await page.locator('.dag-step.succeeded').nth(4).waitFor()
  await page.locator('.dag-step').filter({ hasText: 'operator_approval' }).click()
  await page.getByText('approved by admin').waitFor()
  await page.getByText('Verified staged plan offline').waitFor()
  await page.getByLabel('Zoom in graph').click()
  await page.getByText('120%').waitFor()
  check('HumanApprovalMetadataAndGraphZoom', true)
  await capture(page, '08-human-approval-decided', true)

  // 5. Multi-page folder-organized Project Wiki.
  await page.goto(base + '#wiki/new')
  await page.locator('#view[data-page="wiki"]').waitFor()
  await page.getByLabel('Runbook folder').fill('operations/incident')
  await page.getByLabel('Runbook title').fill('Recovery runbook')
  await page
    .getByLabel('Runbook text')
    .fill('# Recovery runbook\n\n## Steps\n1. Inspect masked output.\n2. Confirm session audit log.')
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  await page.getByText('operations/incident').waitFor()
  await page.getByRole('button', { name: 'Edit', exact: true }).click()
  await page
    .getByLabel('Runbook text')
    .fill('# Recovery runbook\n\n## Steps\n1. Inspect masked output.\n2. Confirm session audit log.\n3. Verify backup digest.')
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  await page.getByText('Saved · revision 2').waitFor()
  check('MultiPageFolderWiki', true)
  await capture(page, '11-wiki-project-runbooks', true)

  // 6. Connections UI with Generic MCP JSON + Scoped 17-tool HTTP MCP + Mobile layout check.
  await page.goto(base + '#connections')
  await page.locator('#view[data-page="connections"]').waitFor()
  await page.locator('#view select').selectOption('Generic MCP (JSON)')
  await page.locator('details summary').filter({ hasText: 'HTTP tools · 17' }).click()
  await page.getByText('compare_reports').waitFor()
  check('ConnectionsScopedMCPAndGenericJSON', true)
  await capture(page, '12-connections-scoped-mcp', true)

  // Mobile 390px layout check on Admin System Terminal.
  await page.setViewportSize({ width: 390, height: 844 })
  await page.getByRole('button', { name: 'Expand navigation' }).click()
  await stBtn.click()
  await panel.getByText('Live', { exact: true }).waitFor()
  await panel.getByRole('button', { name: 'Administration', exact: true }).click()
  await panel.getByText('Dedicated admin role').waitFor()
  await capture(page, '13-mobile-admin', false)
  check('MobileAdminNoOverflow', true)

  // Self-termination from Administration UI ends session and closes stream.
  await panel.getByRole('button', { name: 'End my session', exact: true }).click()
  await panel.getByText('Disconnected', { exact: true }).waitFor()
  check('AdminSelfSessionTermination', true)

  assert.deepEqual(errors, [])
  result.status = 'PASS'

  const summaryPage = await browser.newPage({
    viewport: { width: 1080, height: 920 },
  })
  await summaryPage.setContent(
    '<style>body{background:#171617;color:#fffefe;font:16px/1.5 system-ui;margin:38px}li{padding:5px 8px;border-bottom:1px solid #424242}strong{float:right;color:#7ad69b}</style><h1>BlackDagger · Ecosystem Verification</h1><p>' +
      result.platform +
      ' · Chromium ' +
      result.browser +
      ' · ' +
      result.candidate.slice(0, 12) +
      '</p><ol>' +
      result.checks
        .map((c) => '<li>' + c + '<strong>PASS</strong></li>')
        .join('') +
      '</ol>',
  )
  result.captures.results = sha(
    await summaryPage.screenshot({
      path: path.join(output, 'results.png'),
      fullPage: true,
    }),
  )
  fs.writeFileSync(
    path.join(output, 'result.json'),
    JSON.stringify(result, null, 2) + '\n',
  )
  await opCtx.close()
  await adminCtx.close()
  console.log('PASS', result.checks.length, Object.keys(result.captures).length)
}

run()
  .catch((e) => {
    console.error(
      result.checks.at(-1),
      e.name,
      String(e.message)
        .replaceAll(opPass, '[redacted]')
        .replaceAll(adminPass, '[redacted]')
        .replaceAll(mcpKey, '[redacted]')
        .slice(0, 400),
    )
    process.exitCode = 1
  })
  .finally(async () => {
    await browser?.close()
    if (app.exitCode === null) {
      app.kill('SIGTERM')
      await once(app, 'exit')
    }
    fs.rmSync(dir, { recursive: true, force: true })
  })
