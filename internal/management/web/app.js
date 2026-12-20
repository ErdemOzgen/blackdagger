import { diagram, inspect, activity } from './inspect.js'
import { wiki } from './wiki.js'
import { terminal } from './terminal.js'
import { addSystemTerminal } from './system-terminal.js'
import { connections } from './connections.js'
import { api, eventAction } from './api.js'
import { evidence, assistant } from './reports.js'
import { mountWorkspace, icon } from './workspace.js'
import { renderOverview, replaceContent } from './overview.js'

const shell = mountWorkspace(document.querySelector('#workspace'), {
  edition: 'Local edition',
  navigation: [
    { group: 'Workspace' },
    { key: 'overview', label: 'Dashboard', href: '#overview' },
    { key: 'library', label: 'Library', href: '#library' },
    { key: 'wiki', label: 'Wiki', href: '#wiki' },
    { key: 'terminal', label: 'Terminal', href: '#terminal' },
    { key: 'inventory', label: 'Inventory', href: '#inventory' },
    { group: 'Review' },
    { key: 'reports', label: 'Evidence', href: '#reports' },
    { key: 'sources', label: 'Sources', href: '#sources' },
    { key: 'analysis', label: 'Assistant', href: '#analysis' },
    { group: 'Settings' },
    { key: 'connections', label: 'Connections', href: '#connections' },
  ],
})
const $ = (s) => document.querySelector(s),
  view = $('#view'),
  notice = $('#notice')
let canManage = false
function group(cls, ...items) {
  return add(el('div', '', cls), ...items)
}
let epoch = 0,
  sequence,
  timer
function el(tag, text = '', cls = '') {
  const e = document.createElement(tag)
  e.className = cls
  e.textContent = text
  return e
}
function add(parent, ...items) {
  parent.append(...items)
  return parent
}
function box(...items) {
  return add(el('div', '', 'card'), ...items)
}
function row(...items) {
  return add(el('div', '', 'row'), ...items)
}
function tag(s) {
  return el('span', s, 'tag ' + s)
}
function link(label, hash) {
  const e = el('a', label)
  e.href = '#' + hash
  return e
}
function warn(e) {
  notice.textContent = e.message
}
function button(label, fn, cls = '') {
  const e = el('button', label, cls)
  e.onclick = async () => {
    notice.textContent = ''
    e.disabled = true
    try {
      await fn(e)
    } catch (err) {
      warn(err)
    } finally {
      e.disabled = false
    }
  }
  return e
}
const ctx = { group, icon, el, box, row, link, button, add, tag, render, warn }
const fmt = (s) =>
  s.observedAt && !s.observedAt.startsWith('0001')
    ? s.observedAt.slice(0, 19).replace('T', ' ') + ' UTC'
    : 'No run yet'
const query = (wf, run) =>
  '?workflowId=' +
  encodeURIComponent(wf) +
  (run ? '&runId=' + encodeURIComponent(run) : '')
async function overview(root, state, cursor) {
  const p = await api(
    'workflows?limit=100&state=' +
      encodeURIComponent(state || '') +
      '&cursor=' +
      encodeURIComponent(cursor || ''),
  )
  renderOverview(
    root,
    {
      ...p,
      items: p.items.map((w) => ({
        ...w,
        observed:
          !w.observedAt || w.observedAt.startsWith('0001') ? '' : fmt(w),
      })),
      next: p.next && '#overview/' + (state || '') + '/' + p.next,
    },
    {
      state,
      refresh: render,
      action: canManage ? { label: 'Library', href: '#library' } : null,
      filter: (key) => '#overview/' + key,
      workflow: (id) =>
        /^[a-zA-Z0-9_-]+$/.test(id) ? '#workflow/' + id : null,
    },
  )
}
async function library(root, cat) {
  const { templates } = await api('library')
  root.append(
    group(
      'row spread',
      el('h1', 'Library'),
      button('New review workflow', async () => {
        const created = await api('new-review', {})
        location.hash = 'editor/' + created.workflowId
      }),
    ),
    el('p', 'Create a local copy, review the steps and start it when ready.'),
  )
  const filters = group('filters'),
    grid = group('grid')
  for (const key of ['', ...new Set(templates.map((x) => x.category))]) {
    const a = link(key || 'All', 'library/' + key)
    if ((cat || '') === key) a.setAttribute('aria-current', 'page')
    filters.append(a)
  }
  root.append(filters, grid)
  for (const item of templates.filter((x) => !cat || x.category === cat)) {
    const create = button('Use template', async () => {
      const p = await api('create', { template: item.id, digest: item.sha256 })
      location.hash = 'editor/' + p.workflowId
    })
    const card = box(
      group(
        'row spread',
        group(
          'symbol',
          icon(
            { default: 'flow', cart: 'inventory', devsecops: 'reports' }[
              item.category
            ],
          ),
        ),
        tag(item.category),
      ),
      el('h2', item.title),
      el('p', item.description),
      group('row spread', el('span', item.steps + ' steps', 'muted'), create),
    )
    card.dataset.template = item.id
    grid.append(card)
  }
}
async function workflow(root, id, state, cursor) {
  const qs =
    query(id) +
    '&limit=100&state=' +
    encodeURIComponent(state || '') +
    '&cursor=' +
    encodeURIComponent(cursor || '')
  const p = await api('history' + qs)
  const total = Object.values(p.counts || {}).reduce((a, b) => a + b, 0)
  const editor = link('Editor', 'editor/' + id)
  editor.className = 'button'
  const filters = group('row breakdown')
  for (const [key, label] of [
    ['', 'All'],
    ['succeeded', 'Successful'],
    ['failed', 'Failed'],
    ['waiting', 'Waiting'],
    ['cancelled', 'Canceled'],
    ['unknown', 'Unknown'],
  ]) {
    const count = key ? p.counts?.[key] || 0 : total
    if (key && !count && state !== key) continue
    const a = link(label + ' · ' + count, 'workflow/' + id + (key ? '/' + key : ''))
    if ((state || '') === key) a.setAttribute('aria-current', 'page')
    filters.append(a)
  }
  root.append(
    link('Dashboard', 'overview'),
    el('h1', id),
    row(
      ...(canManage
        ? [
            editor,
            link('Wiki', 'wiki/' + id),
            link('Terminal', 'terminal/' + id),
          ]
        : []),
      button('Refresh', render),
    ),
    ...(p.items.length ? [activity(p.items, ctx, id, p.counts)] : []),
    group(
      'row spread',
      el('h2', 'History'),
      el(
        'span',
        total +
          ' ' +
          (total === 1 ? 'attempt' : 'attempts') +
          (cursor ? ' · paged view' : ''),
        'muted',
      ),
    ),
    ...(total ? [filters] : []),
  )
  const history = el('div', '', 'card list')
  for (const item of p.items) {
    const a = link(item.runId, 'run/' + id + '/' + item.runId)
    a.append(
      el(
        'span',
        'Attempt ' +
          item.attempt +
          (item.parentRunId ? ' · Retry of ' + item.parentRunId : ''),
        'muted',
      ),
      el('span', fmt(item), 'muted'),
      tag(item.state),
    )
    history.append(a)
  }
  if (!p.items.length)
    history.append(
      el(
        'p',
        state
          ? 'No attempts match this filter.'
          : 'Open the editor to validate and run the local calculation.',
        'line',
      ),
    )
  root.append(history)
  if (cursor || p.next) {
    const pager = row()
    if (cursor)
      pager.append(
        link('First page', 'workflow/' + id + (state ? '/' + state : '')),
      )
    if (p.next)
      pager.append(
        link(
          'Next page',
          'workflow/' + id + '/' + (state || '') + '/' + p.next,
        ),
      )
    root.append(pager)
  }
}
const validationHints = {
  CYCLE: 'Remove the circular dependency between the listed steps.',
  MISSING: 'Check that every step listed in depends matches an existing step name.',
  YAML: 'Check YAML syntax and ensure only supported top-level and step fields are used.',
  FIELD: 'Verify that workflow and step names use letters, digits, hyphens, or underscores.',
  ACTION: 'Verify the action name and required string inputs under with:.',
  SCHEMA: 'Check custom action input_schema (object, additionalProperties: false) and template refs.',
  IMPORT: 'Imports must stay inside the local definitions directory with no cycles.',
  UNSUPPORTED_EXECUTOR: 'Portable mode supports executor: jq or the 16 built-in offline actions.',
  INPUT: 'Check that JSON input data matches the expected structure.',
}
async function edit(root, id) {
  const path = query(id),
    [data, sys] = await Promise.all([api('definition' + path), api('system')])
  let rev = data.revision,
    revisions = data.revisions || []
  const area = el('textarea'),
    label = el('label', 'Workflow YAML'),
    graph = el('div', '', 'graph'),
    status = el('strong'),
    hint = el('span', '', 'muted'),
    heading = el('span', 'Revision ' + rev, 'tag')
  area.spellcheck = false
  area.value = data.yaml
  label.append(area)
  const name = el('input')
  name.value = area.value.match(/^name: (.*)$/m)?.[1] || ''
  name.oninput = () => {
    area.value = area.value.replace(/^name: .*$/m, () => 'name: ' + name.value)
    dirty()
  }
  const revSelect = el('select')
  revSelect.setAttribute('aria-label', 'Workflow version history')
  const revDiff = box()
  revDiff.hidden = true
  function renderRevisionSelect() {
    revSelect.replaceChildren()
    if (!revisions.length) {
      revSelect.hidden = true
      return
    }
    revSelect.hidden = false
    revSelect.append(el('option', 'Version history (' + revisions.length + ')'))
    for (const r of [...revisions].reverse()) {
      const opt = el(
        'option',
        'Rev ' +
          r.revision +
          ' · ' +
          String(r.at || '').slice(0, 10) +
          (r.source ? ' · ' + r.source : ''),
      )
      opt.value = String(r.revision)
      revSelect.append(opt)
    }
  }
  revSelect.onchange = () => {
    const picked = revisions.find((r) => String(r.revision) === revSelect.value)
    if (!picked) {
      revDiff.hidden = true
      return
    }
    revDiff.hidden = false
    const loadDraft = button('Load into editor', () => {
      area.value = picked.yaml
      name.value = area.value.match(/^name: (.*)$/m)?.[1] || ''
      dirty()
      revDiff.hidden = true
      revSelect.selectedIndex = 0
    })
    const closeDiff = button('Close history preview', () => {
      revDiff.hidden = true
      revSelect.selectedIndex = 0
    })
    revDiff.replaceChildren(
      group(
        'row spread',
        el(
          'h2',
          'Revision ' +
            picked.revision +
            (picked.actor ? ' · ' + picked.actor : ''),
        ),
        row(loadDraft, closeDiff),
      ),
      group(
        'proposal-diff',
        group(
          'proposal-source',
          el('strong', 'Selected revision ' + picked.revision),
          el('pre', picked.yaml),
        ),
        group(
          'proposal-source',
          el('strong', 'Current editor draft'),
          el('pre', area.value),
        ),
      ),
    )
  }
  const start = button(
    'Start',
    async () => {
      const p = await api('start' + path, { revision: rev })
      location.hash = 'run/' + id + '/' + p.item.runId
    },
    'primary',
  )
  function show(v) {
    graph.replaceChildren()
    if (v.steps?.length) {
      const label = el(
        'span',
        'Select a step to locate its source. Portable execution is sequential.',
        'muted',
      )
      const canvas = diagram(v.steps, (step) => {
        label.textContent =
          step.name +
          ' · ' +
          (step.action || 'jq.filter') +
          ' · ' +
          (step.depends?.length
            ? 'After ' + step.depends.join(', ')
            : 'Entry step')
        const lines = area.value.split('\n')
        const index = lines.findIndex(
          (line) =>
            line
              .trim()
              .replace(/['"]/g, '')
              .match(/^-\s*name:\s*(\S+)/)?.[1] === step.name,
        )
        if (index < 0) return
        const start = lines.slice(0, index).join('\n').length + (index ? 1 : 0)
        area.focus()
        area.setSelectionRange(start, start + lines[index].length)
        area.scrollTop = Math.max(
          0,
          (index - 2) * parseFloat(getComputedStyle(area).lineHeight),
        )
      })
      graph.append(canvas.pane, label)
    }
    status.textContent =
      v.code === 'OK'
        ? 'Valid · ' + v.steps.length + ' steps'
        : v.code + ' · ' + v.field
    status.className = v.code === 'OK' ? 'tag succeeded' : 'tag failed'
    hint.textContent = v.code === 'OK' ? '' : validationHints[v.code] || ''
    start.disabled = v.code !== 'OK' || area.value !== data.yaml
  }
  function dirty() {
    status.className = 'tag'
    status.textContent = 'Unsaved changes'
    hint.textContent = ''
    start.disabled = true
    graph.replaceChildren()
  }
  area.oninput = () => {
    name.value = area.value.match(/^name: (.*)$/m)?.[1] || ''
    dirty()
  }
  const act = async (route) => {
    const candidate = area.value
    const out = await api(route + path, { yaml: candidate, revision: rev })
    if (out.revision) {
      rev = out.revision
      data.yaml = candidate
      heading.textContent = 'Revision ' + rev
      if (out.revisions) {
        revisions = out.revisions
        renderRevisionSelect()
      }
    }
    if (area.value === candidate) show(out.validation)
    else dirty()
  }
  renderRevisionSelect()
  show(data.validation)
  const actionRef = add(
    el('details', '', 'card'),
    el(
      'summary',
      'Portable action reference · ' + Object.keys(sys.actions || {}).length + ' offline actions',
    ),
    group(
      'tool-names',
      ...Object.entries(sys.actions || {})
        .sort(([a], [b]) => a.localeCompare(b))
        .map(([k, fields]) =>
          el('code', k + (fields.length ? ' (' + fields.join(', ') + ')' : '')),
        ),
    ),
  )
  root.append(
    link(id, 'workflow/' + id),
    el('h1', 'Editor'),
    row(
      heading,
      button('Validate', () => act('validate')),
      button('Save', () => act('save')),
      start,
      revSelect,
      status,
    ),
    hint,
    revDiff,
    group(
      'split editor-board',
      box(add(el('label', 'Display name'), name), label),
      box(el('h2', 'Dependency graph'), graph),
    ),
    actionRef,
  )
}
function diagnostics(path, run) {
  const d = $('#console'),
    output = d.querySelector('pre')
  d.querySelector('p').textContent = 'Selected run · ' + run
  const send = async (op) => {
    try {
      const r = await api('console' + path, { op })
      if (d.open) output.textContent = (r.lines || []).join('\n')
    } catch (e) {
      output.textContent = 'Session unavailable'
    }
  }
  d.querySelector('.row').replaceChildren(
    ...['Help', 'Version', 'Health', 'Status', 'Summary', 'Clear'].map((op) =>
      button(op, () => send(op.toLowerCase())),
    ),
  )
  $('#close').onclick = () => d.close()
  d.onclose = () => {
    output.textContent = ''
    api('console' + path, { op: 'clear' }).catch(() => {})
  }
  d.showModal()
}
async function detail(root, id, key, offset) {
  const path = query(id, key),
    { item: s, canRetry, childRunIds, totalAttempts } = await api('run' + path)
  const pageOffset = Math.max(0, Number(offset) || 0)
  root.append(
    link(id + ' · History', 'workflow/' + id),
    el('h1', key),
    row(
      tag(s.state),
      el('span', 'Attempt ' + s.attempt + ' · ' + s.source + ' · ' + fmt(s)),
      ...(totalAttempts > 1
        ? [el('span', totalAttempts + ' total attempts', 'muted')]
        : []),
      ...(canManage
        ? [button('Diagnostics', () => diagnostics(path, key))]
        : []),
      ...(canRetry
        ? [
            button(
              'Retry',
              async () => {
                const p = await api('start' + query(id), {
                  revision: s.revision,
                  parent: key,
                })
                location.hash = 'run/' + id + '/' + p.item.runId
              },
              'primary',
            ),
          ]
        : []),
      button('Refresh', render),
    ),
  )
  if (s.stale)
    root.append(
      el('p', 'Last known ' + s.lastKnownState + ' · live source unavailable'),
    )
  if (s.parentRunId || childRunIds?.length) {
    const lineage = row()
    if (s.parentRunId)
      lineage.append(
        link(
          'Previous attempt · ' + s.parentRunId,
          'run/' + id + '/' + s.parentRunId,
        ),
      )
    for (const childId of childRunIds || [])
      lineage.append(
        button('Next retry · ' + childId, () => {
          location.hash = 'run/' + id + '/' + childId
        }),
      )
    root.append(lineage)
  }
  if (!canManage) return
  const out = await api('output' + path + '&offset=' + pageOffset),
    log = el('pre'),
    search = el('input'),
    result = el('span'),
    focused = el('span', '', 'muted'),
    pageLabel = el('span', '', 'muted')
  search.type = 'search'
  search.placeholder = 'Filter output'
  search.setAttribute('aria-label', 'Filter output')
  let activeLines = out.lines
  let focusedLine = -1
  let remoteMode = false
  const updatePageLabel = (shown, totalCount, startAt) => {
    if (!totalCount) {
      pageLabel.textContent = '0 lines'
      return
    }
    const end = Math.min(startAt + shown, totalCount)
    pageLabel.textContent =
      'Lines ' +
      (startAt + 1) +
      '–' +
      end +
      ' of ' +
      totalCount +
      (remoteMode ? ' (cross-page match)' : '')
  }
  const filter = () => {
    log.textContent = activeLines
      .filter((_, i) => focusedLine < 0 || focusedLine === i)
      .filter((x) => x.toLowerCase().includes(search.value.toLowerCase()))
      .join('\n')
    result.textContent = ''
  }
  search.oninput = () => {
    if (remoteMode && !search.value.trim()) {
      remoteMode = false
      activeLines = out.lines
      updatePageLabel(out.lines.length, out.total, pageOffset)
    }
    filter()
  }
  const searchAll = button('Search all pages', async () => {
    const q = search.value.trim()
    if (!q) {
      remoteMode = false
      activeLines = out.lines
      focusedLine = -1
      focused.textContent = ''
      updatePageLabel(out.lines.length, out.total, pageOffset)
      filter()
      return
    }
    const found = await api('output' + path + '&q=' + encodeURIComponent(q))
    remoteMode = true
    activeLines = found.lines
    focusedLine = -1
    focused.textContent =
      found.matchedTotal + ' matching ' + (found.matchedTotal === 1 ? 'line' : 'lines')
    updatePageLabel(found.lines.length, found.matchedTotal, 0)
    log.textContent = found.lines.join('\n')
  })
  updatePageLabel(out.lines.length, out.total, pageOffset)
  filter()
  const copy = button('Copy visible lines', async () => {
    await navigator.clipboard.writeText(log.textContent)
    result.textContent = 'Copied'
  })
  const panel = box(
    group('row spread', el('h2', 'Masked output'), pageLabel),
    row(search, ...(out.total > 100 ? [searchAll] : []), copy, result, focused),
    log,
  )
  if (pageOffset > 0 || out.total > pageOffset + 100) {
    const pager = row()
    if (pageOffset > 0)
      pager.append(
        link(
          'Previous 100 lines',
          'run/' + id + '/' + key + '/' + Math.max(0, pageOffset - 100),
        ),
      )
    if (out.total > pageOffset + 100)
      pager.append(
        link('Next 100 lines', 'run/' + id + '/' + key + '/' + (pageOffset + 100)),
      )
    panel.append(pager)
  }
  panel.classList.add('output-panel')
  await inspect(root, ctx, path, s, panel, async (line, stepName) => {
    search.value = ''
    if (line < 0) {
      remoteMode = false
      activeLines = out.lines
      focusedLine = -1
      focused.textContent = ''
      updatePageLabel(out.lines.length, out.total, pageOffset)
      filter()
      return
    }
    const localIdx = stepName
      ? out.lines.findIndex((l) => l.startsWith(stepName + ' = '))
      : line - pageOffset
    if (localIdx >= 0 && localIdx < out.lines.length) {
      remoteMode = false
      activeLines = out.lines
      focusedLine = localIdx
      focused.textContent = 'Line ' + (pageOffset + localIdx + 1)
      updatePageLabel(out.lines.length, out.total, pageOffset)
      filter()
      return
    }
    if (stepName) {
      try {
        const res = await api('output' + path + '&step=' + encodeURIComponent(stepName))
        remoteMode = true
        activeLines = res.lines
        focusedLine = -1
        focused.textContent = 'Step ' + stepName
        updatePageLabel(res.lines.length, res.matchedTotal, 0)
        log.textContent = res.lines.join('\n')
      } catch {
        focused.textContent = 'Step output unavailable'
      }
    }
  })
}
async function render() {
  if (location.hash === '#pair') history.replaceState(null, '', '#connections')
  clearTimeout(timer)
  const mine = ++epoch,
    [page = 'overview', a, b, c] = (location.hash.slice(1) || 'overview').split(
      '/',
    )
  notice.textContent = ''
  const root = document.createDocumentFragment()
  shell.select(['run', 'workflow', 'editor'].includes(page) ? 'overview' : page)
  try {
    if (!canManage && !['overview', 'workflow', 'run'].includes(page))
      throw Error('Unavailable')
    if (page === 'wiki') await wiki(root, ctx, a, b)
    else if (page === 'terminal')
      await terminal(root, ctx, a, () => mine === epoch)
    else if (page === 'library') await library(root, a)
    else if (page === 'overview') await overview(root, a, b)
    else if (page === 'workflow') await workflow(root, a, b, c)
    else if (page === 'editor') await edit(root, a)
    else if (page === 'run') await detail(root, a, b, c)
    else if (page === 'inventory') {
      root.append(
        el('h1', 'Inventory'),
        el(
          'p',
          'Select a package to inspect its local version and compatibility.',
        ),
      )
      for (const item of (await api('inventory')).items) {
        const p = el('p')
        root.append(
          box(
            row(
              button(
                item.Name,
                () =>
                  (p.textContent =
                    item.Reason +
                    ' · ' +
                    item.Platform +
                    ' · ' +
                    item.Source +
                    ' · ' +
                    item.Version),
              ),
              tag(item.State),
              el('span', item.Platform + ' · ' + item.Version, 'muted'),
            ),
            p,
          ),
        )
      }
    } else if (page === 'connections') {
      await connections(root, ctx, () => epoch === mine)
    } else if (page === 'analysis')
      await assistant(root, ctx, () => {
        if (epoch === mine) timer = setTimeout(render, 600)
      })
    else if (page === 'reports' || page === 'sources')
      await evidence(root, ctx, page, a)
    else throw Error('Unavailable')
  } catch (e) {
    root.replaceChildren(el('h1', e.message), link('Dashboard', 'overview'))
  }
  if (mine === epoch) {
    view.dataset.page = page
    if (replaceContent(view, root)) return
    window.scrollTo(0, 0)
    if (page !== 'analysis') view.focus({ preventScroll: true })
  }
}
let projectName = ''
let sessionRole = ''
let hostShellEnabled = false
ctx.setHostShell = (v) => {
  hostShellEnabled = Boolean(v)
}
function updateBar() {
  const suffix = !canManage
    ? '  /  Read only'
    : sessionRole === 'admin'
      ? '  /  Admin'
      : ''
  $('#project').textContent = projectName + suffix
  if (!$('#ready').dataset.offline) $('#ready').textContent = '●  API ready'
}
window.onhashchange = render
try {
  const health = await api('health')
  canManage = !!health.canManage
  sessionRole = health.role || ''
  hostShellEnabled = !!health.hostShell
  if (canManage && health.systemTerminal)
    addSystemTerminal(
      $('#workspace-nav [data-key="terminal"]'),
      'api/v2/system-terminal',
      {
        canAdmin: !!health.canAdmin,
        role: health.role,
        subject: health.subject,
        permissions: health.permissions || [],
        adminSeparated: !!health.adminSeparated,
        getHostShell: () => hostShellEnabled,
        navigate: (hash) => {
          location.hash = hash.replace(/^#/, '')
        },
      },
    )
  for (const a of document.querySelectorAll('nav a')) {
    if (!canManage && a.hash !== '#overview') a.remove()
  }
  if (!canManage)
    document.querySelectorAll('nav small').forEach((x) => x.remove())
  $('#version').textContent = health.version
  projectName = health.projectId
  updateBar()
  await render()
  let stream
  const offline = () => {
    $('#ready').dataset.offline = 'true'
    $('#ready').textContent = 'Offline · refresh to reconnect'
    sequence = -1
  }
  const connect = () => {
    stream?.close()
    stream = new EventSource('api/v2/events')
    stream.onerror = offline
    const current = stream
    stream.onmessage = async ({ data }) => {
      if (stream !== current) return
      delete $('#ready').dataset.offline
      const { sequence: next } = JSON.parse(data)
      const action = eventAction(sequence, next)
      const refresh = sequence !== undefined && action !== 'ignore'
      sequence = next
      updateBar()
      const typingNote = $('#view [aria-label="Decision note"]')?.value
      const activeInRun =
        location.hash.startsWith('#run/') &&
        (typingNote || document.activeElement?.closest('#view input'))
      if (
        refresh &&
        /^#?(overview|workflow|run|$)/.test(location.hash) &&
        !$('#console').open &&
        !activeInRun
      )
        await render()
    }
  }
  let checking = false
  async function checkLocal() {
    if (checking) return
    checking = true
    try {
      await api('health')
      if (!stream || stream.readyState === EventSource.CLOSED) connect()
    } catch {
      stream?.close()
      stream = null
      offline()
    } finally {
      checking = false
    }
  }
  window.addEventListener('offline', checkLocal)
  window.addEventListener('online', checkLocal)
  // An isolated browser may report offline even when loopback is reachable.
  setInterval(() => {
    if (
      !navigator.onLine ||
      !stream ||
      stream.readyState === EventSource.CLOSED
    )
      checkLocal()
  }, 2000)
  connect()
} catch (e) {
  warn(e)
  $('#ready').textContent = 'Unavailable'
}
