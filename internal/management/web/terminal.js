import { api } from './api.js'
import { element } from './workspace.js'
import { duration } from './inspect.js'
const help = [
  ['system', 'Platform, project and server uptime'],
  ['new', 'Create a five-step review workflow'],
  ['ls', 'List local workflows'],
  ['use ID', 'Select a workflow'],
  ['show', 'View the current YAML'],
  ['steps', 'Inspect the validated dependency order'],
  ['validate', 'Check the saved definition'],
  ['edit', 'Open the visual editor'],
  ['start', 'Start the current revision'],
  ['history', 'List recent attempts'],
  ['logs [RUN]', 'Read masked output'],
  ['timing [RUN]', 'Show measured steps'],
  ['retry RUN', 'Retry the latest failed attempt'],
  ['wiki', 'Open this workflow’s runbook'],
  ['actions', 'List built-in actions and inputs'],
  ['clear', 'Clear this buffer'],
]

export async function terminal(root, ctx, initial, current) {
  const { el, group, button, link, row } = ctx
  const sys = await api('system')
  let id = '',
    history = [],
    position = 0,
    last = Date.now(),
    opened = last
  const input = el('input')
  input.setAttribute('aria-label', 'Workflow command')
  input.autocomplete = 'off'
  input.spellcheck = false
  input.placeholder = 'Type help for commands'
  const prefix = el('span', '', 'prompt')
  const form = el('form', '', 'cmd-line')
  form.append(prefix, input)
  const buffer = el('div', '', 'cmd-buffer')
  buffer.setAttribute('role', 'log')
  buffer.tabIndex = 0
  const context = row()
  const commandList = group('cmd-reference')
  const title = group(
    'row spread',
    el('h1', 'Terminal'),
    row(
      ctx.tag(sys.platform),
      el('span', 'BlackDagger ' + sys.version, 'muted'),
    ),
  )
  const shell = group(
    'terminal-shell',
    group('row spread', el('strong', 'Workflow console'), context),
    buffer,
    form,
  )
  function write(text, cls = '') {
    if (!current()) return
    for (const line of String(text).split('\n').slice(-200))
      buffer.append(element('div', cls, line || ' '))
    while (buffer.childElementCount > 200) buffer.firstChild.remove()
    buffer.scrollTop = buffer.scrollHeight
  }
  function select(value) {
    id = value
    prefix.textContent = sys.project + (id ? '/' + id : '') + ' ›'
    context.replaceChildren(
      ...(id
        ? [
            link('Editor', 'editor/' + id),
            link('History', 'workflow/' + id),
            link('Wiki', 'wiki/' + id),
          ]
        : [link('Library', 'library')]),
    )
  }
  const path = () => '?workflowId=' + encodeURIComponent(id)
  async function execute(line) {
    const [op, arg, ...other] = line.split(/\s+/)
    if (
      other.length ||
      (arg && !/^[a-zA-Z0-9_-]{1,63}$/.test(arg)) ||
      (!['logs', 'timing', 'retry', 'use'].includes(op) && arg)
    )
      throw Error('Use a single workflow command. Type help.')
    if (op === 'help')
      return write(help.map(([cmd, doc]) => cmd.padEnd(17) + doc).join('\n'))
    if (op === 'clear') {
      buffer.replaceChildren()
      history = []
      position = 0
      return
    }
    if (op === 'system') {
      const data = await api('system')
      return write(
        data.platform +
          ' · ' +
          data.project +
          ' · ' +
          data.version +
          ' · up ' +
          data.uptime +
          's',
      )
    }
    if (op === 'actions')
      return write(
        Object.entries(sys.actions)
          .map(([name, keys]) => name.padEnd(20) + keys.join(', '))
          .join('\n'),
      )
    if (op === 'new') {
      const created = await api('new-review', {})
      select(created.workflowId)
      write(
        'Created ' +
          id +
          ' · revision 1. Use edit to inspect or change the workflow.',
      )
      return
    }
    if (op === 'ls') {
      const p = await api('workflows')
      write(
        p.items
          .map(
            (w) =>
              w.workflowId.padEnd(29) +
              w.state.padEnd(14) +
              'rev ' +
              w.revision,
          )
          .join('\n'),
      )
      if (p.next)
        write('First 100 workflows. Use Dashboard to page through results.')
      return
    }
    if (op === 'use' && arg) {
      await api('definition?workflowId=' + encodeURIComponent(arg))
      select(arg)
      write('Selected ' + id)
      return
    }
    if (!id) throw Error('Select a workflow with use ID.')
    if (op === 'edit' || op === 'wiki') {
      location.hash = (op === 'edit' ? 'editor' : 'wiki') + '/' + id
      return
    }
    if (['show', 'steps', 'validate', 'start', 'retry'].includes(op)) {
      const d = await api('definition' + path())
      if (op === 'show') return write(d.yaml)
      const v = d.validation
      if (v.code !== 'OK') throw Error(v.code + ' · ' + v.field)
      if (op === 'validate')
        return write(
          'Valid · revision ' + d.revision + ' · ' + v.steps.length + ' steps',
          'good',
        )
      if (op === 'steps')
        return write(
          v.steps
            .map(
              (s) =>
                s.name.padEnd(20) +
                (s.action || 'jq.filter').padEnd(20) +
                (s.depends?.length ? 'after ' + s.depends.join(', ') : 'entry'),
            )
            .join('\n'),
        )
      if (
        op === 'retry' &&
        (!arg || !(await api('run' + path() + '&runId=' + arg)).canRetry)
      )
        throw Error('Choose the latest failed run.')
      const { item } = await api('start' + path(), {
        revision: d.revision,
        parent: arg || '',
      })
      write(
        item.state + ' · ' + item.runId + ' · attempt ' + item.attempt,
        item.state === 'succeeded' ? 'good' : '',
      )
      buffer.append(link('Inspect attempt ↗', 'run/' + id + '/' + item.runId))
      return
    }
    if (['history', 'logs', 'timing'].includes(op)) {
      const { items } = await api('history' + path())
      if (op === 'history')
        return write(
          items
            .map((r) => r.runId.padEnd(29) + r.state.padEnd(13) + r.observedAt)
            .join('\n') || 'No runs',
        )
      const run = arg || items[0]?.runId
      if (!run) throw Error('No runs')
      const query = path() + '&runId=' + encodeURIComponent(run)
      if (op === 'logs')
        return write(
          (await api('output' + query)).lines.join('\n') || 'No output',
        )
      const { steps } = await api('inspect' + query)
      return write(
        steps
          .map(
            (s) =>
              s.name.padEnd(22) +
              s.state.padEnd(13) +
              (['pending', 'waiting'].includes(s.state)
                ? '—'
                : duration(s.durationNs)),
          )
          .join('\n') || 'No step timings recorded',
      )
    }
    throw Error('Unsupported workflow command. Type help.')
  }
  function expire() {
    if (!current()) {
      clearInterval(timer)
      return true
    }
    if (Date.now() - last < 300000 && Date.now() - opened < 1800000)
      return false
    clearInterval(timer)
    history = []
    input.value = ''
    input.disabled = true
    buffer.replaceChildren()
    write('Console expired. Reopen Terminal to start a new session.')
    return true
  }
  const timer = setInterval(expire, 1000)
  form.onsubmit = async (e) => {
    e.preventDefault()
    const line = input.value.trim()
    if (!line || input.disabled || expire()) return
    last = Date.now()
    input.disabled = true
    input.value = ''
    const known =
      help.some(([cmd]) => line.split(/\s+/)[0] === cmd.split(' ')[0]) ||
      line === 'help'
    if (known && /^[a-zA-Z0-9 _-]{1,90}$/.test(line)) {
      write(prefix.textContent + ' ' + line, 'echo')
      history.push(line)
      history = history.slice(-50)
      position = history.length
    }
    try {
      await execute(line)
    } catch (e) {
      write(e.message, 'problem')
    } finally {
      if (current() && !expire()) {
        input.disabled = false
        input.focus()
        buffer.scrollTop = buffer.scrollHeight
      }
    }
  }
  input.onkeydown = (e) => {
    if (['ArrowDown', 'ArrowUp'].includes(e.key)) {
      e.preventDefault()
      position = Math.max(
        0,
        Math.min(history.length, position + (e.key === 'ArrowUp' ? -1 : 1)),
      )
      input.value = history[position] || ''
    }
    if (e.ctrlKey && e.key === 'l') {
      e.preventDefault()
      buffer.replaceChildren()
    }
  }
  for (const [cmd, doc] of help) {
    const b = button(cmd, () => {
      input.value = cmd.split(' ')[0] + (cmd.includes(' ') ? ' ' : '')
      input.focus()
    })
    b.title = doc
    commandList.append(b)
  }
  const aside = group(
    'terminal-tools',
    el('h2', 'Commands'),
    el('p', 'Select a command, then press Enter. Use ↑ and ↓ for history.'),
    commandList,
  )
  root.append(
    title,
    group('terminal-layout', shell, aside),
    el(
      'p',
      'Local workflow commands only. No shell, external services or terminal port. History clears when you leave this page.',
      'muted',
    ),
  )
  select('')
  write('BlackDagger · ' + sys.project + '   /   ' + sys.platform, 'echo')
  write(
    'Use ls to list workflows, then use ID to select one. Type help for all commands.',
  )
  if (initial) await execute('use ' + initial)
  else await execute('ls')
  setTimeout(() => {
    if (current()) input.focus({ preventScroll: true })
  }, 0)
}
