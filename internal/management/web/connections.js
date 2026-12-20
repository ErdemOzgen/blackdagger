import { api } from './api.js'

const commands = {
  Codex: 'codex mcp add blackdagger -- "$BD_BIN" -data "$BD_DATA" mcp',
  'Claude Code':
    'claude mcp add --scope local --transport stdio blackdagger -- "$BD_BIN" -data "$BD_DATA" mcp',
  'Generic MCP (JSON)': JSON.stringify(
    {
      mcpServers: {
        blackdagger: {
          command: '$BD_BIN',
          args: ['-data', '$BD_DATA', 'mcp'],
        },
      },
    },
    null,
    2,
  ),
}

export async function connections(root, ctx, current) {
  const { add, el, box, row, group, button, icon, warn } = ctx
  const initial = await api('connections')
  if (!current()) return
  const { mcp } = initial
  const heading = (symbol, title, status) =>
    group(
      'row spread',
      row(group('symbol', icon(symbol)), el('h2', title)),
      status,
    )
  const badge = el('span')
  badge.setAttribute('role', 'status')
  const code = el('output')
  const grants = el('strong')
  const note = el('span', '', 'muted')
  let handle,
    watch,
    expiry,
    sequence = 0
  function clearCode() {
    handle = undefined
    code.textContent = ''
    clearTimeout(expiry)
  }
  function show(data) {
    clearTimeout(watch)
    if (!data.pendingId || data.pendingId !== handle) clearCode()
    const { pending, grants: count } = data.webKit
    grants.textContent = String(count)
    badge.className = 'tag ' + (pending ? 'running' : count ? 'verified' : '')
    badge.textContent = pending
      ? 'Code pending'
      : count
        ? 'Access granted'
        : 'No grants'
    note.textContent = 'Active read grants'
    if (pending)
      watch = setTimeout(
        () =>
          refresh().catch((e) => {
            if (current()) warn(e)
          }),
        1500,
      )
  }
  async function refresh() {
    if (!current()) {
      clearCode()
      return
    }
    const ticket = ++sequence
    try {
      const data = await api('connections')
      if (current() && ticket === sequence) show(data)
    } catch (e) {
      if (!current() || ticket !== sequence) return
      clearCode()
      badge.textContent = 'Unknown'
      badge.className = 'tag unknown'
      grants.textContent = '—'
      throw e
    }
  }
  const create = button(
    'Create code',
    async () => {
      clearCode()
      const result = await api('code', {})
      if (!current()) return
      handle = result.pendingId
      code.textContent = result.code
      expiry = setTimeout(clearCode, 120000)
      await refresh()
    },
    'primary',
  )
  const revoke = button('Revoke access', async () => {
    clearCode()
    await api('revoke', {})
    await refresh()
  })
  function copy(label, getText, status, cls = '') {
    status.setAttribute('role', 'status')
    return button(
      label,
      async () => {
        status.textContent = ''
        try {
          await navigator.clipboard.writeText(getText())
          status.textContent = 'Copied'
        } catch {
          status.textContent = 'Clipboard unavailable'
        }
      },
      cls,
    )
  }
  const baseStatus = el('span', '', 'muted')
  const address = copy(
    'Copy address',
    () => new URL('.', location.href).href,
    baseStatus,
  )
  const steps = add(
    el('ol'),
    el('li', 'Open Local pairing in Web Kit and paste this workspace address.'),
    el(
      'li',
      'Create a single-use code. Enter it within two minutes and select Pair.',
    ),
  )
  const web = box(
    heading('pair', 'Web Kit', badge),
    el('p', 'Check workflows in your browser and open their results here.'),
    group('grant-count', grants, note),
    steps,
    row(address, baseStatus),
    code,
    group('row controls', create, revoke),
  )
  const client = el('select')
  for (const name of Object.keys(commands)) client.append(el('option', name))
  const snippet = el('pre')
  const copyStatus = el('span', '', 'muted')
  client.onchange = () => {
    snippet.textContent = commands[client.value]
    copyStatus.textContent = ''
  }
  client.onchange()
  const cmd = copy(
    'Copy command',
    () => snippet.textContent,
    copyStatus,
    'primary',
  )
  const tools = add(
    el('details'),
    el('summary', 'Read tools' + ' · ' + mcp.tools.length),
    group('tool-names', ...mcp.tools.map((name) => el('code', name))),
  )
  const model = box(
    heading('terminal', 'MCP', el('span', mcp.transport, 'tag default')),
    el(
      'p',
      'Your client starts the local server. Check connection status in the client.',
    ),
    add(el('label', 'Client'), client),
    el(
      'p',
      'First set $BD_BIN to the executable and $BD_DATA to this workspace. Use absolute paths.',
    ),
    snippet,
    tools,
    group('row controls', cmd, copyStatus),
  )
  root.append(
    group('row spread', el('h1', 'Connections'), button('Refresh', refresh)),
    el('p', 'Pair the browser companion or connect a local MCP client.'),
    group('connections', web, model),
  )
  const http = initial.httpMcp
  const httpBox = box(
    heading(
      'connections',
      'HTTP MCP',
      el(
        'span',
        http?.enabled
          ? http.review
            ? 'Review required'
            : 'Read only'
          : 'Disabled',
        'tag',
      ),
    ),
  )
  const addressStatus = el('span', '', 'muted')
  httpBox.append(
    row(
      el('code', 'POST · ' + new URL('mcp', location.href).pathname),
      copy(
        'Copy endpoint',
        () => new URL('mcp', location.href).href,
        addressStatus,
      ),
      addressStatus,
    ),
  )
  httpBox.append(
    el(
      'p',
      http?.enabled
        ? 'Use the dedicated bearer key in your client. Browser cookies and admin routes are refused.'
        : 'Start the local server with -mcp-key-file to enable read tools. Add -mcp-scopes evidence,inventory,docs for scoped analysis or -access-file and -mcp-review for proposals.',
    ),
  )
  if (http?.enabled && http?.tools?.length) {
    httpBox.append(
      add(
        el('details'),
        el(
          'summary',
          'HTTP tools · ' +
            http.tools.length +
            (http.scopes?.length ? ' · scopes: ' + http.scopes.join(', ') : ''),
        ),
        group('tool-names', ...http.tools.map((name) => el('code', name))),
      ),
    )
  }
  root.append(httpBox)
  if (http?.review) {
    const queue = group('review-queue')
    const update = async (route = 'reviews', args) => {
      const data = await api(route, args)
      if (!current()) return
      queue.replaceChildren()
      if (!data.reviews.length) queue.append(el('p', 'No pending proposals.'))
      for (const proposal of data.reviews) {
        const {
          id,
          workflowId,
          op,
          revision,
          approved,
          expires,
          before,
          after,
          lastRunId,
          step,
        } = proposal
        const review = box(
          group(
            'row spread',
            el('h2', op + ' · ' + workflowId),
            el(
              'span',
              'Revision ' +
                revision +
                ' · expires ' +
                expires.slice(11, 19) +
                ' UTC',
              'muted',
            ),
          ),
        )
        if (lastRunId)
          review.append(
            el('p', 'Run ' + lastRunId + (step ? ' · ' + step : '')),
          )
        const source = (title, text) =>
          group('proposal-source', el('strong', title), el('pre', text))
        review.append(
          group(
            'proposal-diff',
            source('Current', before || 'Empty'),
            ...(after ? [source('Proposed', after)] : []),
          ),
        )
        const act = (op) => update('review', { reviewId: id, op })
        review.append(
          row(
            approved
              ? el(
                  'span',
                  'Approved · waiting for client to apply',
                  'tag succeeded',
                )
              : button('Approve', () => act('approve'), 'primary'),
            button('Reject', () => act('reject')),
          ),
        )
        queue.append(review)
      }
    }
    root.append(
      group(
        'row spread',
        el('h2', 'MCP proposals'),
        button('Refresh proposals', () => update()),
      ),
      queue,
    )
    await update()
  }
  try {
    const cfgResp = await api('config')
    if (current() && cfgResp?.config) {
      const cfg = cfgResp.config
      const cfgBadge = el(
        'span',
        cfg.mode === 'all-in-one' ? 'All-in-one' : 'Standard',
        'tag ' + (cfg.mode === 'all-in-one' ? 'succeeded' : 'default'),
      )
      const cfgBox = box(
        heading('connections', 'Workspace configuration', cfgBadge),
        el(
          'p',
          'Launch all features with zero setup via blackdagger start-all, or customize defaults in ' +
            cfg.configFile +
            ' below. Credentials remain in local 0600 files and are never shown here.',
        ),
      )
      const portInput = el('input')
      portInput.type = 'number'
      portInput.min = '0'
      portInput.max = '65535'
      portInput.value = String(cfg.port ?? 8080)
      portInput.setAttribute('aria-label', 'Workspace port')
      const baseInput = el('input')
      baseInput.type = 'text'
      baseInput.value = cfg.base || '/'
      baseInput.setAttribute('aria-label', 'Base path')
      const toggle = (label, checked) => {
        const input = el('input')
        input.type = 'checkbox'
        input.checked = Boolean(checked)
        input.disabled = !cfg.canEdit
        const wrap = el('label', '', 'cfg-toggle')
        wrap.append(input, el('span', label))
        return { input, wrap }
      }
      portInput.disabled = !cfg.canEdit
      baseInput.disabled = !cfg.canEdit
      const scopes = new Set(cfg.mcpScopes || [])
      const sysToggle = toggle(
        'System Terminal (GoTTY telemetry & admin controls)',
        cfg.systemTerminal,
      )
      const shellToggle = toggle(
        cfg.container
          ? 'Interactive host shell (unavailable in scratch container)'
          : 'Interactive host shell (Admin-only PTY/ConPTY)',
        cfg.hostShell,
      )
      if (cfg.container) shellToggle.input.disabled = true
      const mcpToggle = toggle('HTTP MCP endpoint', cfg.mcpEnabled)
      const revToggle = toggle('Human-reviewed MCP proposals', cfg.mcpReview)
      const evToggle = toggle('MCP scope: evidence', scopes.has('evidence'))
      const invToggle = toggle('MCP scope: inventory', scopes.has('inventory'))
      const docsToggle = toggle('MCP scope: docs', scopes.has('docs'))
      const cfgStatus = el('span', '', 'muted')
      cfgStatus.setAttribute('role', 'status')
      const fields = group(
        'cfg-grid',
        add(el('label', 'Port'), portInput),
        add(el('label', 'Base path'), baseInput),
      )
      const checks = group(
        'cfg-checks',
        sysToggle.wrap,
        shellToggle.wrap,
        mcpToggle.wrap,
        revToggle.wrap,
        evToggle.wrap,
        invToggle.wrap,
        docsToggle.wrap,
      )
      cfgBox.append(fields, checks)
      if (cfg.canEdit) {
        const saveBtn = button(
          'Save configuration',
          async () => {
            cfgStatus.textContent = ''
            const chosenScopes = []
            if (evToggle.input.checked) chosenScopes.push('evidence')
            if (invToggle.input.checked) chosenScopes.push('inventory')
            if (docsToggle.input.checked) chosenScopes.push('docs')
            const p = Number.parseInt(portInput.value, 10)
            if (!Number.isInteger(p) || p < 0 || p > 65535) {
              cfgStatus.textContent = 'Port must be between 0 and 65535.'
              return
            }
            const res = await api('config', {
              port: p,
              base: baseInput.value.trim() || '/',
              systemTerminal: sysToggle.input.checked,
              hostShell: shellToggle.input.checked,
              mcpEnabled: mcpToggle.input.checked,
              mcpReview: revToggle.input.checked,
              mcpScopes: chosenScopes,
            })
            if (current() && res?.saved) {
              if (ctx.setHostShell && res.config?.active) {
                ctx.setHostShell(Boolean(res.config.active.hostShell))
              }
              cfgStatus.textContent =
                'Saved to ' +
                cfg.configFile +
                (res.restartRequired
                  ? ' · host shell applied live; restart BlackDagger for port/MCP changes.'
                  : ' · applied live.')
            }
          },
          'primary',
        )
        cfgBox.append(group('row controls', saveBtn, cfgStatus))
      } else {
        cfgBox.append(
          el(
            'p',
            'Sign in with the dedicated administrator account to save workspace configuration changes.',
            'muted',
          ),
        )
      }
      root.append(cfgBox)
    }
  } catch {
    // Keep Connections usable even if config endpoint is unavailable.
  }
  show(initial)
}
