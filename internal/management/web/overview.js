import { anchor, element } from './workspace.js'

// Counts always describe the entire authorized collection, independent of the page.
export function renderOverview(root, page, options) {
  const link = (text, href) => anchor(text, href, options.follow)
  const top = element('div', 'row spread')
  const actions = element('div', 'row')
  const refresh = element('button', '', 'Refresh')
  refresh.onclick = async () => {
    refresh.disabled = true
    try {
      await options.refresh()
    } finally {
      refresh.disabled = false
    }
  }
  actions.append(refresh)
  if (options.action) {
    const create = link(options.action.label, options.action.href)
    create.className = 'button primary'
    actions.append(create)
  }
  top.append(element('h1', '', 'Workflows'), actions)
  const cards = element('div', 'stats')
  const total = Object.values(page.counts).reduce((a, b) => a + b, 0)
  function metric(key, name) {
    const a = link('', options.filter(key))
    a.className = key || 'all'
    a.append(
      element('span', '', name),
      element('b', '', String(key ? page.counts[key] || 0 : total)),
    )
    if ((options.state || '') === key) a.setAttribute('aria-current', 'page')
    return a
  }
  cards.append(
    metric('succeeded', 'Successful'),
    metric('failed', 'Failed'),
    metric('running', 'Running'),
    metric('cancelled', 'Canceled'),
  )
  const summary = element('div', 'row breakdown')
  summary.append(metric('', 'All'), metric('unknown', 'Unknown'))
  if (page.counts.waiting) summary.append(metric('waiting', 'Waiting'))
  if (page.counts.idle)
    summary.append(element('span', '', page.counts.idle + ' ' + 'not started'))
  if (page.counts.skipped)
    summary.append(element('span', '', page.counts.skipped + ' ' + 'skipped'))
  const timeline = element('section', 'timeline')
  timeline.id = 'timeline'
  const heading = element('div', 'row')
  heading.append(
    element('h2', '', 'Timeline'),
    element(
      'span',
      'muted',
      total + ' ' + (total === 1 ? 'workflow' : 'workflows'),
    ),
  )
  timeline.append(heading)
  if (options.chart) timeline.append(options.chart)
  else timeline.append(observations(page.items))
  if (page.partial) summary.append(element('span', 'tag partial', 'partial'))
  const form = element('form', 'row lookup')
  const input = document.createElement('input')
  input.placeholder = 'Workflow ID'
  input.setAttribute('aria-label', input.placeholder)
  input.required = true
  input.autocomplete = 'off'
  input.oninput = () => input.setCustomValidity('')
  form.onsubmit = (e) => {
    e.preventDefault()
    const href = options.workflow(input.value.trim())
    if (!href) {
      input.setCustomValidity('Workflow ID is invalid')
      input.reportValidity()
      return
    }
    if (options.follow) options.follow(href)
    else location.assign(href)
  }
  form.append(input, element('button', '', 'Open workflow'))
  const list = element('div', 'card list'),
    head = element('div', 'head')
  for (const name of ['Workflow ID', 'Last observed', 'Source', 'State'])
    head.append(element('span', '', name))
  list.append(head)
  for (const w of page.items) {
    const a = link('', options.workflow(w.workflowId))
    const title = element('strong', '', w.workflowId)
    a.append(
      title,
      element('span', 'muted', w.observed || 'No run yet'),
      element('span', 'muted', w.source),
      element('span', 'tag ' + w.state, w.state),
    )
    list.append(a)
  }
  if (!page.items.length)
    list.append(element('p', 'line', 'No workflows match this view.'))
  const content = element('div', 'bd bd-overview')
  content.append(cards, timeline, top, summary, form, list)
  if (page.next || page.previous) {
    const pager = element('div', 'row')
    if (page.previous) pager.append(link('Previous page', page.previous))
    if (page.next) pager.append(link('Next page', page.next))
    content.append(pager)
  }
  replaceContent(root, content)
}

// The portable API exposes observation times, not execution durations.
// Draw only those points that are on the current authorized page.
function observations(items) {
  const records = items.filter(
    (w) => w.observed && Number.isFinite(Date.parse(w.observedAt)),
  )
  if (!records.length)
    return element(
      'p',
      'no-runs',
      items.length && items.every((w) => w.state === 'idle')
        ? 'No runs to display today.'
        : 'No observations on this page.',
    )
  const range = element('div', 'observation-range')
  const times = records.map((w) => Date.parse(w.observedAt))
  const first = Math.min(...times),
    last = Math.max(...times)
  const labels = element('div', 'row spread')
  const format = (n) =>
    new Date(n).toISOString().slice(0, 19).replace('T', ' ') + ' UTC'
  labels.append(
    element('span', '', format(first)),
    element('span', '', 'Last observations on this page'),
  )
  if (last !== first) labels.append(element('span', '', format(last)))
  const ns = 'http://www.w3.org/2000/svg'
  const plot = document.createElementNS(ns, 'svg')
  plot.classList.add('observation-plot')
  plot.setAttribute('role', 'img')
  // Group nearby timestamps so simultaneous observations never hide each
  // other. Counts refer to this page only, independent of global filters.
  const buckets = new Map()
  for (const [i, record] of records.entries()) {
    const x =
      first === last
        ? 50
        : 8 + 12 * Math.round((7 * (times[i] - first)) / (last - first))
    if (!buckets.has(x)) buckets.set(x, [])
    buckets.get(x).push(record)
  }
  const descriptions = []
  for (const [x, group] of [...buckets].sort(([a], [b]) => a - b)) {
    const states = new Map()
    for (const { state } of group)
      states.set(state, (states.get(state) || 0) + 1)
    const points = document.createElementNS(ns, 'g')
    const name = document.createElementNS(ns, 'title')
    const dates = group.map((w) => Date.parse(w.observedAt))
    const start = Math.min(...dates),
      end = Math.max(...dates)
    const summary = [...states]
      .map(
        ([key, count]) =>
          count + ' ' + key.charAt(0).toUpperCase() + key.slice(1),
      )
      .join(' · ')
    name.textContent = [
      start === end ? format(start) : format(start) + ' – ' + format(end),
      group.length === 1 ? group[0].workflowId : '',
      summary,
    ]
      .filter(Boolean)
      .join(' · ')
    descriptions.push(name.textContent)
    points.append(name)
    if (group.length > 1) {
      const count = document.createElementNS(ns, 'text')
      count.setAttribute('x', x + '%')
      count.setAttribute('y', '17')
      count.textContent = String(group.length)
      points.append(count)
    }
    let i = 0
    for (const state of states.keys()) {
      const point = document.createElementNS(ns, 'circle')
      point.setAttribute('cx', x + '%')
      point.setAttribute('cy', '35')
      point.setAttribute(
        'transform',
        'translate(' + (i++ - (states.size - 1) / 2) * 8 + ' 0)',
      )
      point.setAttribute('r', '3.5')
      point.setAttribute('class', state)
      points.append(point)
    }
    plot.append(points)
  }
  plot.setAttribute(
    'aria-label',
    ['Last observations on this page', ...descriptions].join('. '),
  )
  range.append(plot, labels)
  return range
}
export function replaceContent(root, content) {
  const input = content.querySelector('.lookup input')
  // A background update must not erase a partially typed identifier.
  const old = root.querySelector('.lookup input')
  if (old && input) input.value = old.value
  const editing = input && old && old === document.activeElement
  root.replaceChildren(content)
  if (editing) {
    input.focus({ preventScroll: true })
    input.setSelectionRange(old.selectionStart, old.selectionEnd)
  }
  return Boolean(editing)
}
