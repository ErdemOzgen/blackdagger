import { element, icon } from './workspace.js'

const button = (label, action, cls = '') => {
  const node = element('button', cls, label)
  node.type = 'button'
  node.onclick = action
  return node
}

function elapsed(seconds) {
  const pair = (n) => String(n).padStart(2, '0')
  return [
    Math.floor(seconds / 3600),
    Math.floor(seconds / 60) % 60,
    seconds % 60,
  ]
    .map(pair)
    .join(':')
}

async function adminApi(route, body) {
  const res = await fetch('api/v2/' + route, {
    method: body ? 'POST' : 'GET',
    mode: 'same-origin',
    credentials: 'same-origin',
    redirect: 'error',
    cache: 'no-store',
    headers: body ? { 'Content-Type': 'application/json' } : {},
    body: body ? JSON.stringify(body) : undefined,
    signal: AbortSignal.timeout(5000),
  })
  if (!res.ok) throw Error('Unavailable')
  return res.json()
}

// The endpoint sends only complete GoTTY Output frames, one per SSE event.
// Fetch lets us reject redirects before following them, including same-origin ones.
async function readStream(endpoint, signal, receive) {
  const response = await fetch(endpoint, {
    signal,
    mode: 'same-origin',
    credentials: 'same-origin',
    redirect: 'error',
    cache: 'no-store',
    headers: { Accept: 'text/event-stream' },
  })
  if (
    !response.ok ||
    response.headers.get('Content-Type')?.split(';')[0] !== 'text/event-stream'
  )
    throw Error()
  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  while (!signal.aborted) {
    const { done, value } = await reader.read()
    if (done) return
    buffer += decoder.decode(value, { stream: true })
    const events = buffer.split('\n\n')
    buffer = events.pop()
    if (buffer.length > 2048) throw Error()
    for (const event of events) {
      if (!event.startsWith('data: 1') || event.length > 2048) throw Error()
      const sample = JSON.parse(atob(event.slice(7)))
      if (
        !/^\d\d:\d\d:\d\d$/.test(sample.UTC) ||
        !/^[a-z0-9]+\/[a-z0-9]+$/.test(sample.Platform) ||
        ![
          sample.HeapBytes,
          sample.Goroutines,
          sample.Uptime,
          sample.Collections,
        ].every(Number.isSafeInteger)
      )
        throw Error()
      if (!signal.aborted) receive(sample)
    }
  }
}

function openTerminal(view, close, endpoint, options = {}) {
  const panel = element('section', 'bd gt-panel')
  panel.id = 'system-stream'
  panel.setAttribute('aria-label', 'System Terminal')
  const heading = element('div', 'gt-heading')
  const back = button('Close', close)
  back.prepend(icon('close'))
  const roleTag =
    options.role === 'admin'
      ? 'GoTTY  /  Read only  ·  Admin'
      : options.canAdmin
        ? 'GoTTY  /  Read only  ·  Operator'
        : 'GoTTY  /  Read only'
  const label = element('span', 'gt-label', roleTag)
  heading.append(element('h1', '', 'System Terminal'), label, back)
  const box = element('div', 'gt-box')
  const stats = element('div', 'gt-stats')
  const values = ['Platform', 'App uptime', 'Go heap', 'Goroutines'].map(
    (name) => {
      const field = element('div')
      const value = element('strong', '', '—')
      field.append(element('span', '', name), value)
      stats.append(field)
      return value
    },
  )
  const bar = element('div', 'gt-tools')
  const filters = element('div', 'gt-filters')
  const output = element('div', 'gt-output')
  output.tabIndex = 0
  output.setAttribute('role', 'region')
  output.setAttribute('aria-label', 'GoTTY output')
  const adminPane = element('div', 'gt-admin')
  adminPane.hidden = true
  adminPane.setAttribute('role', 'region')
  adminPane.setAttribute('aria-label', 'Administration')
  const footer = element('div', 'gt-footer')
  const status = element('strong')
  status.setAttribute('role', 'status')
  const lines = element('span')
  const follow = button('Follow', () => {
    follow.setAttribute('aria-pressed', String(!following()))
    scroll()
  })
  const following = () => follow.getAttribute('aria-pressed') === 'true'
  follow.setAttribute('aria-pressed', 'true')
  const scroll = () => {
    if (following()) output.scrollTop = output.scrollHeight
  }
  const pause = button('Pause', () => {
    if (request) {
      stop('Paused')
    } else connect()
  })
  const clear = button('Clear', () => {
    output.replaceChildren()
    updateCount()
  })
  footer.append(
    status,
    element('span', 'gt-rate', 'UTC  ·  2 s interval'),
    lines,
    follow,
  )
  bar.append(filters, pause, clear)
  box.append(stats, bar, output, adminPane, footer)
  panel.append(heading, box)
  view.before(panel)
  let request,
    timeout,
    filter = 'All output',
    adminActive = false
  const updateCount = () => {
    const count = output.querySelectorAll('div:not([hidden])').length
    lines.textContent = count + ' ' + (count === 1 ? 'line' : 'lines')
    clear.disabled = !output.childElementCount
  }

  async function renderAdmin() {
    if (!options.canAdmin) return
    adminPane.replaceChildren(element('p', 'muted', 'Loading administration state…'))
    try {
      const [sessData, auditData] = await Promise.all([
        adminApi('admin/sessions'),
        adminApi('admin/audit?limit=25'),
      ])
      if (!panel.isConnected) return
      const refreshBtn = button('Refresh', () => renderAdmin())
      const revokeOthersBtn = button('Revoke other sessions', async () => {
        await adminApi('admin/sessions/revoke', { op: 'revoke-others' })
        await renderAdmin()
      })
      const signOutBtn = button('End my session', async () => {
        await adminApi('admin/sessions/revoke', { op: 'revoke-self' })
        stop('Disconnected')
        adminActive = false
        tabs[0].click()
      })
      const posture = element('div', 'gt-admin-card')
      const postureHead = element('div', 'row spread')
      postureHead.append(
        element('h2', '', 'Access & security boundary'),
        element(
          'span',
          'tag ' + (sessData.adminSeparated ? 'succeeded' : 'unknown'),
          sessData.adminSeparated
            ? 'Dedicated admin role'
            : 'Single local credential',
        ),
      )
      const permsRow = element('div', 'gt-perms')
      for (const perm of options.permissions || [])
        permsRow.append(element('code', '', perm))
      posture.append(
        postureHead,
        element(
          'p',
          'muted',
          'Interactive host OS shell execution is disabled by security policy. This interface provides read-only process telemetry, session isolation, audit visibility and direct navigation to masked run output.',
        ),
        element(
          'div',
          'gt-admin-meta',
          'Role: ' +
            (options.role || 'operator') +
            '  ·  Subject: ' +
            (options.subject || options.role || 'operator') +
            '  ·  Admin session policy: ' +
            Math.round((sessData.maxAdminLifetimeSec || 1800) / 60) +
            'm max / ' +
            Math.round((sessData.idleTimeoutSec || 300) / 60) +
            'm idle',
        ),
        permsRow,
      )

      const sessionsCard = element('div', 'gt-admin-card')
      const sessActions = element('div', 'row')
      sessActions.append(refreshBtn, revokeOthersBtn, signOutBtn)
      const sessHead = element('div', 'row spread')
      sessHead.append(
        element(
          'h2',
          '',
          'Active sessions (' + (sessData.sessions?.length || 0) + ')',
        ),
        sessActions,
      )
      const sessList = element('div', 'gt-admin-table')
      for (const s of sessData.sessions || []) {
        const line = element('div', 'gt-admin-row')
        line.append(
          element('code', '', s.id),
          element('span', '', s.subject + ' (' + s.role + ')'),
          element(
            'span',
            'muted',
            'Expires ' + (s.expiresAt || '').slice(11, 19) + ' UTC',
          ),
          s.current
            ? element('span', 'tag succeeded', 'Current')
            : button('Terminate', async () => {
                await adminApi('admin/sessions/revoke', { sessionId: s.id })
                await renderAdmin()
              }),
        )
        sessList.append(line)
      }
      if (!sessData.sessions?.length)
        sessList.append(element('p', 'muted', 'No active sessions.'))
      sessionsCard.append(sessHead, sessList)

      const runsCard = element('div', 'gt-admin-card')
      runsCard.append(element('h2', '', 'Inspect masked run output'))
      const runsList = element('div', 'gt-admin-table')
      for (const r of sessData.recentRuns || []) {
        const line = element('div', 'gt-admin-row')
        line.append(
          element('code', '', r.workflowId),
          element('span', 'muted', r.runId + ' · attempt ' + r.attempt),
          element('span', 'tag ' + r.state, r.state),
          button('Masked output', () => {
            close()
            if (options.navigate)
              options.navigate('#run/' + r.workflowId + '/' + r.runId)
            else location.hash = 'run/' + r.workflowId + '/' + r.runId
          }),
        )
        runsList.append(line)
      }
      if (!sessData.recentRuns?.length)
        runsList.append(
          element('p', 'muted', 'No workflow runs recorded in this project yet.'),
        )
      runsCard.append(runsList)

      const auditCard = element('div', 'gt-admin-card')
      auditCard.append(
        element(
          'h2',
          '',
          'Administrative audit log (' + (auditData.entries?.length || 0) + ')',
        ),
      )
      const auditList = element('div', 'gt-admin-table gt-audit-list')
      for (const entry of auditData.entries || []) {
        const line = element('div', 'gt-admin-row')
        line.append(
          element('time', 'muted', String(entry.time || '').slice(11, 19)),
          element(
            'span',
            '',
            (entry.subject || entry.role || 'anonymous') +
              ' · ' +
              (entry.role || 'anonymous'),
          ),
          element('code', '', String(entry.action || '')),
          element(
            'span',
            'tag ' + (entry.allowed ? 'succeeded' : 'failed'),
            entry.allowed ? 'allow' : 'deny',
          ),
        )
        auditList.append(line)
      }
      if (!auditData.entries?.length)
        auditList.append(element('p', 'muted', 'No audit events recorded yet.'))
      auditCard.append(auditList)

      adminPane.replaceChildren(posture, sessionsCard, runsCard, auditCard)
    } catch {
      if (panel.isConnected)
        adminPane.replaceChildren(
          element(
            'p',
            'problem',
            'Administration controls unavailable. Verify your session and reconnect.',
          ),
        )
    }
  }

  const tabNames = ['All output', 'Runtime', 'Workflows']
  if (options.canAdmin) tabNames.push('Administration')
  const tabs = tabNames.map((name) => {
    const tab = button(name, () => {
      filter = name
      adminActive = name === 'Administration'
      for (const t of tabs) t.setAttribute('aria-pressed', String(t === tab))
      output.hidden = adminActive
      adminPane.hidden = !adminActive
      if (adminActive) {
        renderAdmin()
        return
      }
      for (const line of output.children)
        line.hidden = filter !== 'All output' && line.dataset.source !== filter
      updateCount()
      scroll()
    })
    tab.setAttribute('aria-pressed', String(name === filter))
    filters.append(tab)
    return tab
  })
  tabs[2].hidden = true
  function write(time, source, message) {
    const row = element('div')
    row.hidden = filter !== 'All output' && filter !== source
    row.dataset.source = source
    row.append(
      element('time', '', time),
      element('b', '', source),
      element('span', '', message),
    )
    output.append(row)
    while (output.childElementCount > 200) output.firstElementChild.remove()
  }
  function state(name) {
    status.textContent = name
    status.dataset.state = name
    if (name === 'Connecting' && document.activeElement === pause)
      output.focus({ preventScroll: true })
    pause.disabled = name === 'Connecting'
    pause.textContent =
      name === 'Paused'
        ? 'Resume'
        : name === 'Disconnected'
          ? 'Reconnect'
          : 'Pause'
  }
  function stop(name) {
    request?.abort()
    request = undefined
    clearTimeout(timeout)
    if (name === 'Disconnected') {
      clear.click()
      for (const v of values) v.textContent = '—'
      write('—', 'Runtime', 'Stream closed. Check access and reconnect.')
      tabs[0].click()
    }
    state(name)
  }
  function connect() {
    if (status.textContent === 'Disconnected') clear.click()
    state('Connecting')
    const current = (request = new AbortController())
    function watchdog() {
      clearTimeout(timeout)
      timeout = setTimeout(() => stop('Disconnected'), 9000)
    }
    watchdog()
    let first = true
    readStream(endpoint, current.signal, (sample) => {
      watchdog()
      const {
        Platform,
        Uptime,
        HeapBytes,
        Goroutines,
        Collections,
        UTC,
        Workflows: w,
      } = sample
      const heap = (HeapBytes / 1048576).toFixed(2) + ' MiB'
      const metrics = [Platform, elapsed(Uptime), heap, Goroutines]
      metrics.forEach((v, i) => {
        values[i].textContent = v
      })
      if (first)
        write(
          UTC,
          'Session',
          'BlackDagger on ' +
            Platform +
            '  ·  Read-only GoTTY telemetry connected (host OS shell disabled)',
        )
      first = false
      write(
        UTC,
        'Runtime',
        `heap ${heap}    goroutines ${Goroutines}    GC cycles ${Collections}`,
      )
      tabs[2].hidden = !w
      if (w) {
        const counts = [
          'Running',
          'Waiting',
          'Succeeded',
          'Failed',
          'Cancelled',
          'Idle',
          'Unknown',
        ]
          .filter((k) => w[k] > 0)
          .map((k) => w[k] + ' ' + k.toLowerCase())
        write(
          UTC,
          'Workflows',
          [w.Total + ' total', ...counts, w.Partial ? 'partial' : '']
            .filter(Boolean)
            .join('    '),
        )
      }
      state('Live')
      updateCount()
      scroll()
    })
      .catch(() => {})
      .finally(() => {
        if (request === current) stop('Disconnected')
      })
  }
  updateCount()
  connect()
  output.focus({ preventScroll: true })
  return () => {
    stop('Closed')
    panel.remove()
  }
}

// Keep the original route and editor mounted. The same panel serves both UIs.
export function addSystemTerminal(after, endpoint, options = {}) {
  const nav = after.closest('nav')
  const root = nav.closest('.bd-workspace')
  const view = root.querySelector('#view')
  const toggle = root.querySelector('.menu-toggle')
  const trigger = button('', () => {
    if (dispose) close()
    else open()
  })
  trigger.className = 'system-terminal'
  trigger.title = 'System Terminal'
  trigger.setAttribute('aria-label', trigger.title)
  trigger.setAttribute('aria-expanded', 'false')
  const monitor = icon('terminal')
  monitor
    .querySelector('path')
    .setAttribute('d', 'M2 4h20v13H2z M8 21h8 M12 17v4 M5 11h3l2-4 3 7 2-4h4')
  trigger.append(monitor, element('span', '', trigger.title))
  after.after(trigger)
  let dispose, top
  function close() {
    if (!dispose) return
    dispose()
    dispose = undefined
    trigger.setAttribute('aria-expanded', 'false')
    root.classList.remove('gt-open')
    window.scrollTo(0, top)
    const target = trigger.offsetWidth ? trigger : toggle
    target.focus({ preventScroll: true })
  }
  function open() {
    top = window.scrollY
    if (
      matchMedia('(max-width:930px)').matches &&
      toggle.getAttribute('aria-expanded') === 'true'
    )
      toggle.click()
    root.classList.add('gt-open')
    trigger.setAttribute('aria-expanded', 'true')
    dispose = openTerminal(view, close, endpoint, options)
    window.scrollTo(0, 0)
  }
  const events = new AbortController()
  const optionsEv = { signal: events.signal }
  for (const name of ['pagehide', 'hashchange', 'popstate'])
    window.addEventListener(name, close, optionsEv)
  nav.addEventListener(
    'click',
    (e) => {
      if (e.target.closest('a')) close()
    },
    optionsEv,
  )
  document.addEventListener(
    'keydown',
    (e) => {
      if (e.key === 'Escape' && dispose) {
        e.stopPropagation()
        close()
      }
    },
    { ...optionsEv, capture: true },
  )
  return () => {
    events.abort()
    close()
    trigger.remove()
  }
}
