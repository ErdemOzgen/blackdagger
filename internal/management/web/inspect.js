import { api } from './api.js'
import { element, icon } from './workspace.js'

export function duration(ns) {
  if (ns === undefined || ns === null) return '—'
  if (ns < 1000) return ns + ' ns'
  if (ns < 1e6) return (ns / 1000).toFixed(1) + ' µs'
  if (ns < 1e9) return (ns / 1e6).toFixed(2) + ' ms'
  return (ns / 1e9).toFixed(2) + ' s'
}

const errorHints = {
  NOT_FOUND:
    'The requested state or artifact key was not written earlier in this run or workspace.',
  MISSING: 'The requested JSON key does not exist in the provided object.',
  INPUT: 'Verify that the step JSON input is valid and matches the action schema.',
  LIMIT: 'Storage limit reached (maximum 100 keys in state or artifacts).',
  REJECTED: 'An operator rejected this human approval gate.',
  EMPTY_ARRAY: 'Minimum and maximum calculations require at least one integer item.',
  OVERFLOW: 'The integer sum exceeded signed 64-bit bounds.',
  UNSUPPORTED_ACTION: 'Use one of the 16 supported portable offline actions.',
}

const raw = (text, cls = '') => element('span', cls, text)
const svg = (kind, attrs) => {
  const s = document.createElementNS('http://www.w3.org/2000/svg', kind)
  for (const [k, v] of Object.entries(attrs)) s.setAttribute(k, String(v))
  return s
}

// Dependency levels come from the server's topologically sorted plan. Each
// level can contain several siblings even though portable execution is serial.
export function diagram(steps, select, compact = false) {
  const pane = element('div', 'dag-scroll')
  const stage = element('div', 'dag-canvas')
  pane.append(stage)
  const byName = new Map(),
    layers = []
  for (const step of steps) {
    const level = Math.max(
      0,
      ...(step.depends || []).map((d) => (byName.get(d)?.level ?? -1) + 1),
    )
    const node = { step, level }
    byName.set(step.name, node)
    ;(layers[level] ??= []).push(node)
  }
  const widest = Math.max(1, ...layers.map((x) => x.length))
  const width = compact ? 182 * layers.length + 12 : widest * 212 + 16
  const height = compact
    ? widest * 88 + 10
    : Math.max(1, layers.length) * 102 + 4
  stage.style.width = width + 'px'
  stage.style.height = height + 'px'
  const edges = svg('svg', { width, height, 'aria-hidden': 'true' })
  stage.append(edges)
  const buttons = new Map()
  function highlight(key) {
    for (const [name, b] of buttons)
      b.setAttribute('aria-pressed', String(name === key))
  }
  let zoom = 1
  function setZoom(next) {
    zoom = Math.max(0.6, Math.min(1.5, Math.round(next * 10) / 10))
    if (zoom === 1) {
      stage.style.transform = ''
      stage.style.transformOrigin = ''
    } else {
      stage.style.transformOrigin = 'top left'
      stage.style.transform = `scale(${zoom})`
    }
    return zoom
  }
  for (const layer of layers) {
    layer.forEach(({ step, level }, i) => {
      const x = compact
        ? 97 + level * 182
        : (width - layer.length * 212) / 2 + 106 + i * 212
      const y = compact
        ? (height - layer.length * 88) / 2 + 12 + i * 88
        : 16 + level * 102
      Object.assign(byName.get(step.name), { x, y })
      for (const name of step.depends || []) {
        const from = byName.get(name)
        if (!from) continue
        if (compact) {
          const start = from.x + 72,
            end = x - 72,
            r = from.y + 32,
            c = y + 32
          edges.append(
            svg('path', {
              d: [
                'M',
                start,
                r,
                'C',
                start + 19,
                r,
                end - 19,
                c,
                end,
                c,
                'm-6 -4 5 4 -5 4',
              ].join(' '),
            }),
          )
          continue
        }
        const top = from.y + 70
        edges.append(
          svg('path', {
            d:
              'M' +
              from.x +
              ' ' +
              top +
              ' C' +
              from.x +
              ' ' +
              (top + 16) +
              ' ' +
              x +
              ' ' +
              (y - 16) +
              ' ' +
              x +
              ' ' +
              y,
            class: from.step.state || '',
          }),
          svg('path', {
            d: 'M' + (x - 4) + ' ' + (y - 6) + ' l4 5 4 -5',
            class: from.step.state || '',
          }),
        )
      }
      const b = element('button', 'dag-step ' + (step.state || ''))
      b.type = 'button'
      b.style.left = x - (compact ? 72 : 95) + 'px'
      b.style.top = y + 'px'
      const title = element('b', '', step.name)
      title.title = step.name
      b.append(title, raw(step.action || 'jq.filter', 'step-type'))
      if (step.state)
        b.append(
          raw(
            step.state === 'succeeded' ? duration(step.durationNs) : step.state,
            'step-status',
          ),
        )
      b.title = [step.name, step.state, ...(step.depends || [])]
        .filter(Boolean)
        .join(' · ')
      b.onclick = () => {
        highlight(step.name)
        select(step)
      }
      b.setAttribute('aria-pressed', 'false')
      buttons.set(step.name, b)
      stage.append(b)
    })
  }
  if (compact) pane.classList.add('compact')
  return { pane, highlight, setZoom, getZoom: () => zoom }
}

export function activity(items, ctx, id, counts) {
  const { el, group, link } = ctx
  const strip = group('run-strip')
  for (const [index, item] of [...items].reverse().entries()) {
    const linkTo = link('', 'run/' + id + '/' + item.runId)
    linkTo.className = 'tick ' + item.state
    linkTo.title = item.runId + ' · ' + item.state + ' · ' + item.observedAt
    linkTo.setAttribute(
      'aria-label',
      'Activity ' + (index + 1) + ' · ' + item.state,
    )
    strip.append(linkTo)
  }
  const total = counts
    ? Object.values(counts).reduce((a, b) => a + b, 0)
    : items.length
  const caption =
    total === 1
      ? '1 attempt · ' +
        items[0].observedAt.slice(0, 19).replace('T', ' ') +
        ' UTC'
      : total > items.length
        ? 'Showing ' +
          items.length +
          ' of ' +
          total +
          ' attempts · oldest to newest'
        : items.length + ' attempts · oldest to newest'
  return group(
    'activity',
    group('row spread', el('h2', 'Activity'), raw(caption, 'muted')),
    strip,
  )
}

export function codePanel(text) {
  const area = element('div', 'source-lines')
  area.tabIndex = 0
  const lines = text.split('\n')
  const rows = []
  for (const [i, line] of lines.entries()) {
    const row = element('div')
    const field = line.match(/^(\s*(?:-\s*)?[\w.-]+:)(.*)$/)
    row.append(raw(i + 1, 'number'))
    if (field) row.append(raw(field[1], 'field'), raw(field[2]))
    else row.append(raw(line))
    area.append(row)
    rows.push(row)
  }
  area.highlightStep = (stepName) => {
    for (const r of rows) r.classList.remove('active-line')
    if (!stepName) return
    const idx = lines.findIndex(
      (line) =>
        line
          .trim()
          .replace(/['"]/g, '')
          .match(/^-\s*name:\s*(\S+)/)?.[1] === stepName,
    )
    if (idx >= 0 && rows[idx]) {
      rows[idx].classList.add('active-line')
      rows[idx].scrollIntoView({ block: 'nearest' })
    }
  }
  return area
}

export async function inspect(root, ctx, path, item, panel, showLine) {
  const { group, el, button, link, row, add, render } = ctx
  const { steps, snapshot, artifacts } = await api('inspect' + path)
  if (!steps.length) {
    root.append(
      panel,
      el(
        'p',
        'Step timings and source were not recorded for this attempt.',
        'muted',
      ),
    )
    return
  }
  const id = item.workflowId
  const history = await api('history?workflowId=' + encodeURIComponent(id))
  const tabs = group('row')
  const side = group('inspector-side')
  const info = group('step-info')
  const graph = diagram(steps, choose)
  const total = steps.reduce((n, x) => n + x.durationNs, 0)
  const excludesWait = steps.some((s) => s.action === 'human.task')
  const active = steps.reduce(
    (n, s) => n + (s.action === 'human.task' ? 0 : s.durationNs),
    0,
  )
  const track = group('durations')
  const buttons = []
  const yaml = codePanel(snapshot)
  const zoomLabel = raw('100%', 'muted')
  const updateZoom = (next) => {
    const z = graph.setZoom(next)
    zoomLabel.textContent = Math.round(z * 100) + '%'
  }
  const zoomControls = group(
    'row zoom-controls',
    button('−', () => updateZoom(graph.getZoom() - 0.2)),
    zoomLabel,
    button('+', () => updateZoom(graph.getZoom() + 0.2)),
    button('Reset', () => updateZoom(1)),
  )
  zoomControls.children[0].setAttribute('aria-label', 'Zoom out graph')
  zoomControls.children[2].setAttribute('aria-label', 'Zoom in graph')
  zoomControls.children[3].setAttribute('aria-label', 'Reset graph zoom')
  const top = group(
    'row spread',
    group(
      'row',
      el('h2', 'Dependency graph'),
      raw(
        'Revision ' +
          item.revision +
          ' · ' +
          steps.length +
          ' steps · sequential execution',
        'muted',
      ),
    ),
    zoomControls,
  )
  const runInfo = group(
    'run-tools',
    link('Editor', 'editor/' + id),
    link('Wiki', 'wiki/' + id),
    link('Terminal', 'terminal/' + id),
  )
  const board = group('run-board', group('dag-pane', top, graph.pane), side)
  let currentStep = null
  function tab(source) {
    summary.setAttribute('aria-pressed', String(!source))
    sourceBtn.setAttribute('aria-pressed', String(source))
    yaml.hidden = !source
    info.hidden = source
    if (source && currentStep) yaml.highlightStep(currentStep.name)
  }
  const summary = button('Step details', () => tab(false))
  const sourceBtn = button('YAML', () => tab(true))
  tabs.append(summary, sourceBtn)
  side.append(tabs, info, yaml)
  function choose(step) {
    currentStep = step || null
    const i = steps.indexOf(step)
    graph.highlight(step?.name)
    for (const [j, b] of buttons.entries())
      b.setAttribute('aria-pressed', String(i === j))
    if (!step) {
      info.replaceChildren(
        el('h2', 'Run summary'),
        raw(
          steps.filter((s) => s.state === 'succeeded').length +
            ' of ' +
            steps.length +
            ' successful',
        ),
        raw('Measured steps · ' + duration(total)),
        raw('Artifacts · ' + (artifacts?.join(', ') || 'None')),
        runInfo,
      )
    } else {
      const detail = (label, value) =>
        group('row spread', el('span', label, 'muted'), raw(value))
      info.replaceChildren(
        group('row spread', element('h2', '', step.name), ctx.tag(step.state)),
        detail('Action', step.action),
        detail('Depends on', step.depends?.join(', ') || 'None'),
        detail(
          'Started',
          step.state === 'pending'
            ? '—'
            : step.startedAt.replace('T', ' ').replace('Z', ' UTC'),
        ),
        detail(
          'Duration',
          ['waiting', 'pending'].includes(step.state)
            ? '—'
            : duration(step.durationNs),
        ),
      )
      if (step.decision)
        info.append(
          detail(
            'Human decision',
            step.decision + (step.actor ? ' by ' + step.actor : ''),
          ),
        )
      if (step.decidedAt && !step.decidedAt.startsWith('0001'))
        info.append(
          detail(
            'Decided at',
            step.decidedAt.replace('T', ' ').replace('Z', ' UTC'),
          ),
        )
      if (step.note) info.append(detail('Note', step.note))
      if (step.error) {
        info.append(raw(step.error, 'step-error'))
        if (errorHints[step.error])
          info.append(el('p', errorHints[step.error], 'muted'))
        info.append(button('Locate step in YAML', () => tab(true)))
      }
      info.append(runInfo)
    }
    showLine(i, step?.name || '')
    tab(false)
  }
  const all = button('Run summary', () => choose(null))
  const frame = group('timing')
  let elapsed = 0
  for (const [i, s] of steps.entries()) {
    const btn = button('', () => choose(s), 'time-label')
    btn.append(raw(s.name))
    const bar = element('span', 'measure ' + s.state)
    if (
      s.action !== 'human.task' &&
      s.state !== 'pending' &&
      s.state !== 'waiting'
    ) {
      const fill = element('span')
      fill.style.left = (elapsed / (active || 1)) * 100 + '%'
      fill.style.width = (s.durationNs / (active || 1)) * 100 + '%'
      bar.append(fill)
    }
    btn.prepend(raw('', 'dot ' + s.state))
    btn.append(
      bar,
      raw(
        ['waiting', 'pending'].includes(s.state)
          ? s.state
          : duration(s.durationNs),
      ),
    )
    if (s.action !== 'human.task') elapsed += s.durationNs
    else bar.classList.add('manual')
    buttons.push(btn)
    track.append(btn)
  }
  frame.append(
    group(
      'row spread',
      el('h2', 'Step timing'),
      raw(
        (excludesWait ? 'Active time · ' : 'Measured time · ') +
          duration(active) +
          (excludesWait ? ' · operator wait excluded from bars' : ''),
        'muted',
      ),
      all,
    ),
    track,
  )
  const wait = steps.find((s) => s.state === 'waiting')
  if (wait) {
    const noteInput = el('input')
    noteInput.placeholder = 'Optional decision note'
    noteInput.setAttribute('aria-label', 'Decision note')
    noteInput.maxLength = 240
    const controls = row(raw('Operator decision · ' + wait.name), noteInput)
    for (const op of ['Approve', 'Reject', 'Stop'])
      controls.append(
        button(
          op,
          async () => {
            await api('decision' + path, {
              op: op.toLowerCase(),
              step: wait.name,
              note: noteInput.value.trim(),
            })
            await render()
          },
          op === 'Approve' ? 'primary' : '',
        ),
      )
    root.append(controls)
  }
  root.append(
    board,
    activity(history.items, ctx, id, history.counts),
    frame,
    panel,
  )
  choose(wait || steps.find((s) => s.state === 'failed'))
}
