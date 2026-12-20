import { api } from './api.js'
function markdown(c) {
  return [
    '# Evidence review',
    c.Baseline + ' → ' + c.Current,
    'Partial: ' + c.Partial,
    ...['New', 'Continuing', 'Unresolved', 'Closed'].map(
      (k) => k + ' (' + c[k].length + '): ' + c[k].join(', '),
    ),
  ].join('\n\n')
}
export async function evidence(
  root,
  { group, el, box, row, link, button, add, tag, render },
  page,
  selected,
) {
  if (page === 'sources') {
    const { sources } = await api('sources')
    root.append(
      el('h1', 'Sources'),
      el('p', 'Local metadata only · no provider connection'),
      row(button('Refresh', render)),
    )
    for (const [k, v] of Object.entries(sources))
      root.append(row(el('p', k), tag(String(v))))
    return
  }
  const { comparison: c } = await api('reports')
  const file = el('input')
  file.type = 'file'
  file.accept = '.json,.sarif'
  root.append(
    el('h1', 'Evidence'),
    row(
      add(el('label', 'Local report'), file),
      button(
        'Import',
        async () => {
          if (!file.files[0] || file.files[0].size > 900000)
            throw Error('Choose a report under 900 KB')
          const report = JSON.parse(await file.files[0].text())
          await api('import', { report })
          await render()
        },
        'primary',
      ),
    ),
  )
  if (!c.Current) {
    root.append(
      el('p', 'Add a baseline and a current report to compare findings.'),
    )
    return
  }
  root.append(
    row(
      el('h2', c.Baseline + ' → ' + c.Current),
      tag(c.Partial ? 'partial' : 'complete'),
    ),
  )
  const groups = ['New', 'Continuing', 'Unresolved', 'Closed']
  const findings = box(el('h2', 'Findings'))
  root.append(
    group(
      'filters',
      link('All', 'reports'),
      ...groups.map((k) => link(k + ' (' + c[k].length + ')', 'reports/' + k)),
    ),
  )
  for (const a of root.querySelectorAll('.filters a'))
    if (a.hash === '#reports' + (selected ? '/' + selected : ''))
      a.setAttribute('aria-current', 'page')
  for (const k of groups) {
    if (selected && k !== selected && !c[k].includes(selected)) continue
    for (const id of c[k]) {
      if (selected && selected.startsWith('F-') && id !== selected) continue
      findings.append(
        row(
          link(id, 'reports/' + id),
          tag(k),
          el(
            'span',
            'Source · ' + (k === 'Unresolved' ? c.Baseline : c.Current),
          ),
        ),
      )
    }
  }
  if (findings.children.length === 1)
    findings.append(el('p', 'No findings in this group.'))
  const preview = el('pre', markdown(c))
  const download = (kind, text) => {
    const a = el('a')
    a.href = URL.createObjectURL(new Blob([text], { type: 'text/plain' }))
    a.download = 'review.' + kind
    a.click()
    setTimeout(() => URL.revokeObjectURL(a.href), 1000)
  }
  root.append(
    group(
      'split',
      findings,
      box(
        el('h2', 'Export preview'),
        preview,
        row(
          button('Markdown', () => download('md', markdown(c))),
          button('JSON', () => download('json', JSON.stringify(c))),
          button('Print', () => window.print()),
        ),
      ),
    ),
  )
}
export async function assistant(
  root,
  { group, icon, el, row, box, link, button, add, tag, render },
  poll,
) {
  const { task } = await api('analysis')
  root.append(
    el('h1', 'Assistant'),
    el('p', 'Local analysis · summaries and evidence only · no external model'),
  )
  const budget = el('input')
  budget.type = 'number'
  budget.value = '100'
  budget.min = '0'
  budget.max = '100'
  const control = (name, op) =>
    button(name, async () => {
      await api('steer', { task: task.ID, op, instruction: 'new-only' })
      await render()
    })
  if (!['running', 'paused'].includes(task.State)) {
    root.append(
      row(
        add(el('label', 'Budget (units)'), budget),
        button(
          'Analyze comparison',
          async () => {
            await api('analyze', { budget: +budget.value })
            await render()
          },
          'primary',
        ),
      ),
    )
  }
  if (!task.ID) {
    const roles = group('grid')
    for (const [role, purpose] of [
      ['Summarizer', 'Group changes between two local reports.'],
      ['Evidence reviewer', 'Check the sources behind each finding.'],
      ['Report drafter', 'Prepare a draft for human review.'],
    ]) {
      roles.append(
        box(
          group('symbol', icon('analysis')),
          el('h2', role),
          el('p', purpose),
        ),
      )
    }
    root.append(roles)
    return
  }
  const progress = el('progress')
  progress.value = task.Spent
  progress.max = task.Budget || 1
  progress.setAttribute('aria-label', 'Budget spent')
  root.append(progress)
  root.append(
    row(
      tag(task.State),
      el('strong', task.Spent + ' / ' + task.Budget + ' units'),
      el('span', 'Scope · ' + task.Scope),
    ),
  )
  if (['running', 'paused'].includes(task.State))
    root.append(
      row(
        task.State === 'running'
          ? control('Pause', 'pause')
          : control('Resume', 'resume'),
        control('New findings only', 'new'),
        control('Cancel', 'cancel'),
      ),
    )
  for (const node of task.Nodes || []) {
    const card = box(
      row(
        el('strong', node.Role),
        tag(node.State),
        el('span', node.Cost + ' units'),
      ),
      el('span', 'Evidence · ' + node.Evidence.join(' / '), 'muted'),
    )
    card.dataset.task = node.ID
    root.append(card)
  }
  for (const id of task.Draft || [])
    root.append(
      box(
        el('h2', 'Draft for human review'),
        row(
          el('span', 'Review the new finding and verify its scope.'),
          link(id, 'reports/' + id),
        ),
      ),
    )
  if (task.State === 'running') poll()
}
