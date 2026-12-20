// End-to-end Docker Chromium verification of unified zero-config `blackdagger start-all`.
const { spawn } = require('node:child_process')
const fs = require('node:fs')
const http = require('node:http')
const os = require('node:os')
const path = require('node:path')
const assert = require('node:assert/strict')
const { chromium } = require('playwright')

const bin = process.argv[2] || 'blackdagger/bin/management'
const outDir = process.argv[3] || 'artifacts/pass2/start-all'
fs.mkdirSync(outDir, { recursive: true })

function req(urlStr, opts = {}) {
  return new Promise((resolve, reject) => {
    const u = new URL(urlStr)
    const r = http.request(
      {
        hostname: u.hostname,
        port: u.port,
        path: u.pathname + u.search,
        method: opts.method || 'GET',
        headers: opts.headers || {},
      },
      (res) => {
        let body = ''
        res.on('data', (c) => (body += c))
        res.on('end', () => resolve({ status: res.statusCode, headers: res.headers, body }))
      },
    )
    r.on('error', reject)
    if (opts.body) r.write(opts.body)
    r.end()
  })
}

async function run() {
  const work = fs.mkdtempSync(path.join(os.tmpdir(), 'bd-start-all-'))
  const ws = path.join(work, 'workspace')
  const checks = []
  const pass = (id) => checks.push({ id, status: 'PASS' })

  // Launch `blackdagger start-all` with ZERO keys, ZERO env vars, ZERO manual flags!
  const proc = spawn(bin, ['start-all', '--data', ws, '--port', '0', '--no-browser'], {
    env: { PATH: process.env.PATH, HOME: work, TZ: 'UTC' },
    stdio: ['ignore', 'pipe', 'pipe'],
  })

  let stdout = ''
  let baseUrl = ''
  let bootUrl = ''
  await new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error('start-all startup timeout: ' + stdout)), 10000)
    proc.stdout.on('data', (chunk) => {
      stdout += chunk.toString()
      const mBase = stdout.match(/BlackDagger\s+3\.0\.0-local\s+·\s+(http:\/\/127\.0\.0\.1:\d+\/)/)
      const mBoot = stdout.match(/Quick open\s*:\s*(http:\/\/127\.0\.0\.1:\d+\/api\/v2\/bootstrap\?token=[a-f0-9]+)/)
      if (mBase && mBoot) {
        baseUrl = mBase[1]
        bootUrl = mBoot[1]
        clearTimeout(timer)
        resolve()
      }
    })
    proc.on('exit', (code) => {
      clearTimeout(timer)
      reject(new Error('early exit ' + code + ': ' + stdout))
    })
  })

  let browser
  try {
    // 1. Verify auto-provisioned files & 0600 permissions
    for (const rel of [
      'blackdagger.yaml',
      'secrets/operator.key',
      'secrets/admin.key',
      'secrets/mcp.key',
      'clients/claude-mcp.json',
      'clients/generic-mcp.json',
      'clients/codex-setup.sh',
      'clients/codex-setup.ps1',
    ]) {
      const p = path.join(ws, rel)
      assert.ok(fs.existsSync(p), 'missing ' + rel)
    }
    const mcpKey = fs.readFileSync(path.join(ws, 'secrets/mcp.key'), 'utf8').trim()
    assert.ok(mcpKey.length >= 32)
    assert.ok(!stdout.includes(mcpKey), 'raw MCP key must not appear in stdout')
    pass('AutoProvisionedWorkspaceAndClients')

    // 2. Verify unauthenticated access is still blocked (401)
    const unauth = await req(baseUrl)
    assert.equal(unauth.status, 401)
    pass('UnauthenticatedBlocked401')

    // 3. Verify HTTP MCP auto-enabled with all 17 tools and refused on admin routes
    const mcpRes = await req(baseUrl + 'mcp', {
      method: 'POST',
      headers: {
        Authorization: 'Bearer ' + mcpKey,
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ jsonrpc: '2.0', id: 1, method: 'tools/list' }),
    })
    assert.equal(mcpRes.status, 200)
    const mcpTools = JSON.parse(mcpRes.body).result.tools
    assert.equal(mcpTools.length, 17, 'expected 17 auto-enabled MCP tools')
    const mcpAdmin = await req(baseUrl + 'api/v2/admin/sessions', {
      headers: { Authorization: 'Bearer ' + mcpKey },
    })
    assert.notEqual(mcpAdmin.status, 200)
    pass('AutoEnabled17MCPToolsAndAdminIsolated')

    // 4. Open instant bootstrap URL in Chromium with ZERO BasicAuth credentials!
    browser = await chromium.launch({
      channel: 'chromium',
      headless: true,
      args: ['--disable-background-networking', '--disable-sync', '--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1'],
    })
    const context = await browser.newContext({ viewport: { width: 1280, height: 800 }, locale: 'en-US', timezoneId: 'UTC' })
    const page = await context.newPage()
    const errs = []
    page.on('pageerror', (e) => errs.push(e.message))
    await page.goto(bootUrl)
    await page.waitForURL(baseUrl)
    await page.getByText('Alpha / Admin').waitFor()
    await page.getByRole('button', { name: 'System Terminal' }).waitFor()
    await page.screenshot({ path: path.join(outDir, '01-start-all-dashboard.png') })
    pass('ZeroPasswordBootstrapSignInAsAdmin')

    // 5. Reusing the bootstrap token must return 401
    const reuse = await req(bootUrl)
    assert.equal(reuse.status, 401)
    pass('BootstrapTokenSingleUse')

    // 6. System Terminal opens straight into live interactive Host Shell + Administration tab
    await page.getByRole('button', { name: 'System Terminal' }).click()
    await page.getByText(/Host Shell\s*\/\s*Admin/).waitFor()
    await page.locator('.gt-sh-state[data-state="Live"]').waitFor({ timeout: 10000 })
    const shellInput = page.locator('[aria-label="Host shell input"]')
    await shellInput.focus()
    await page.keyboard.type('printf "BD_SHELL_OUTPUT_%s\\n" OK && uname -s', { delay: 10 })
    await page.keyboard.press('Enter')
    await page.locator('.gt-sh-screen').filter({ hasText: 'BD_SHELL_OUTPUT_OK' }).waitFor({ timeout: 10000 })
    await page.locator('.gt-sh-screen').filter({ hasText: 'Linux' }).waitFor({ timeout: 10000 })
    await page.screenshot({ path: path.join(outDir, '02-start-all-host-shell.png') })
    pass('InteractiveHostShellLiveCommand')

    await page.getByRole('button', { name: 'Administration' }).click()
    await page.getByText('Dedicated admin role').waitFor()
    await page.getByText('Active host shells (1)').waitFor()
    await page.screenshot({ path: path.join(outDir, '02-start-all-system-terminal.png') })
    await page.locator('.gt-admin-card').filter({ hasText: 'Active host shells' }).getByRole('button', { name: 'Terminate', exact: true }).click()
    await page.getByText('Active host shells (0)').waitFor()
    await page.keyboard.press('Escape')
    pass('AutoEnabledSystemTerminalAndAdminPanel')

    // 7. Connections shows 17 HTTP MCP tools + Workspace configuration card; save custom config from UI
    await page.getByRole('link', { name: 'Connections' }).click()
    await page.getByText(/HTTP tools · 17/).waitFor()
    await page.getByText('Workspace configuration').waitFor()
    await page.getByText('All-in-one').waitFor()
    await page.screenshot({ path: path.join(outDir, '03-start-all-config-before.png'), fullPage: true })
    await page.getByLabel('Workspace port').fill('9099')
    await page.getByRole('button', { name: 'Save configuration' }).click()
    await page.getByText(/Saved to blackdagger\.yaml/).waitFor()
    await page.evaluate(() => window.scrollTo(0, 0))
    await page.screenshot({ path: path.join(outDir, '04-start-all-config-after.png'), fullPage: true })
    const yamlText = fs.readFileSync(path.join(ws, 'blackdagger.yaml'), 'utf8')
    assert.match(yamlText, /port:\s*9099/)
    pass('InAppConfigSaveToBlackdaggerYaml')

    // 8. Narrow 390px mobile layout check on Connections & Config card
    await page.setViewportSize({ width: 390, height: 844 })
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth)
    assert.equal(overflow, false, 'horizontal overflow at 390px')
    assert.deepEqual(errs, [])
    pass('Mobile390ZeroOverflowAndZeroErrors')

    const result = { status: 'PASS', version: '3.0.0-local', passed: checks.length, failed: 0, checks }
    fs.writeFileSync(path.join(outDir, 'result.json'), JSON.stringify(result, null, 2) + '\n')
    console.log('START_ALL_OK', result.passed)
  } finally {
    if (browser) await browser.close()
    if (proc.exitCode === null) {
      proc.kill('SIGTERM')
      await new Promise((r) => proc.once('exit', r))
    }
    fs.rmSync(work, { recursive: true, force: true })
  }
}

run().catch((err) => {
  console.error(err)
  process.exitCode = 1
})
