import { api } from './api.js'
import { element } from './workspace.js'
import { diagram } from './inspect.js'

// Deliberately small Markdown subset. Never put runbook text into HTML or a URL.
function markdown(text) {
  const body = element('article', 'wiki-body')
  let list, table
  for (const raw of text.split('\n')) {
    const line = raw.trim()
    const bullet = line.match(/^([-*]|\d+\.)\s+(.+)/)
    if (bullet) {
      const kind = /^\d/.test(bullet[1]) ? 'ol' : 'ul'
      if (list?.localName !== kind) {
        list = element(kind)
        body.append(list)
      }
      list.append(element('li', '', bullet[2]))
      table = null
      continue
    }
    list = null
    if (line.startsWith('|') && line.endsWith('|')) {
      if (/^[|: -]+$/.test(line)) continue
      const head = !table
      if (head) {
        table = element('table')
        body.append(table)
      }
      const tr = element('tr')
      for (const cell of line.slice(1, -1).split('|'))
        tr.append(element(head ? 'th' : 'td', '', cell.trim()))
      table.append(tr)
      continue
    }
    table = null
    if (!line) continue
    const heading = line.match(/^(#{1,3})\s+(.+)/)
    body.append(
      heading
        ? element('h' + (heading[1].length + 1), '', heading[2])
        : element('p', '', line),
    )
  }
  return body
}

export async function wiki(root, ctx, target, pageId) {
  const { group, el, button, link, row, add } = ctx
  const isProjectPage = target === 'page' && !!pageId
  const isNewPage = target === 'new'
  const workflowId = isProjectPage || isNewPage ? '' : target

  const search = el('input')
  search.type = 'search'
  search.placeholder = 'Find workflow'
  search.setAttribute('aria-label', 'Find workflow')
  const links = group('wiki-list')
  const pageLinks = group('wiki-list')
  const newPageLink = link('New runbook', 'wiki/new')
  newPageLink.className = 'button'
  const index = group(
    'wiki-index',
    group('row spread', el('h2', 'Runbooks'), newPageLink),
    search,
    el('small', 'Workflow runbooks', 'muted'),
    links,
  )
  const main = group('wiki-main')
  const body = group('wiki-preview')
  let cursor = '',
    first
  const load = async () => {
    const data = await api('workflows?cursor=' + encodeURIComponent(cursor))
    for (const w of data.items) {
      first ??= w.workflowId
      const a = link('', 'wiki/' + w.workflowId)
      a.textContent = w.workflowId
      if (!isProjectPage && !isNewPage && w.workflowId === (workflowId || first))
        a.setAttribute('aria-current', 'page')
      links.append(a)
    }
    cursor = data.next
    more.hidden = !cursor
    filterIndex()
  }
  const more = button('More workflows', load)
  index.append(more)

  const projectData = await api('wiki-pages')
  const projectPages = projectData.pages || []
  const folders = new Map()
  for (const p of projectPages) {
    const key = p.folder || 'General'
    if (!folders.has(key)) folders.set(key, [])
    folders.get(key).push(p)
  }
  if (projectPages.length) {
    index.append(el('small', 'Project pages', 'muted'), pageLinks)
    for (const [folder, list] of folders) {
      pageLinks.append(el('div', folder, 'wiki-folder'))
      for (const p of list) {
        const a = link('', 'wiki/page/' + p.id)
        a.textContent = p.title
        a.dataset.search = (folder + ' ' + p.title).toLowerCase()
        if (isProjectPage && p.id === pageId)
          a.setAttribute('aria-current', 'page')
        pageLinks.append(a)
      }
    }
  }

  function filterIndex() {
    const q = search.value.toLowerCase()
    for (const a of links.children)
      a.hidden = !a.textContent.toLowerCase().includes(q)
    for (const child of pageLinks.children) {
      if (child.tagName === 'A')
        child.hidden = !(child.dataset.search || child.textContent.toLowerCase()).includes(q)
    }
  }
  search.oninput = filterIndex
  await load()

  root.append(el('h1', 'Wiki'), group('wiki-layout', index, main))

  if (isNewPage || isProjectPage) {
    let data = {
      meta: { id: '', folder: 'operations', title: '' },
      page: { revision: 0, text: '' },
      history: [],
    }
    if (isProjectPage) {
      data = await api('wiki-page?pageId=' + encodeURIComponent(pageId))
    }
    const folderInput = el('input')
    folderInput.placeholder = 'operations/runbooks'
    folderInput.value = data.meta.folder || ''
    folderInput.setAttribute('aria-label', 'Runbook folder')
    const titleInput = el('input')
    titleInput.placeholder = 'Runbook title'
    titleInput.value = data.meta.title || ''
    titleInput.setAttribute('aria-label', 'Runbook title')
    const input = el('textarea')
    input.setAttribute('aria-label', 'Runbook text')
    const history = el('select')
    history.setAttribute('aria-label', 'Page history')
    const message = el('span', '', 'muted')
    const edit = button('Edit', () => mode(true))
    const preview = button('Preview', () => mode(false))
    const restore = button('Restore draft', () => {
      mode(true)
      dirty()
    })
    const save = button(
      'Save',
      async () => {
        const result = await api('wiki-page-save', {
          pageId: data.meta.id,
          folder: folderInput.value.trim(),
          title: titleInput.value.trim(),
          text: input.value,
          revision: data.page.revision,
        })
        if (!data.meta.id && result.meta?.id) {
          location.hash = 'wiki/page/' + result.meta.id
          return
        }
        init(result)
        message.textContent = 'Saved · revision ' + data.page.revision
      },
      'primary',
    )
    const dirty = () => {
      const unchanged =
        input.value === data.page.text &&
        folderInput.value.trim() === (data.meta.folder || '') &&
        titleInput.value.trim() === (data.meta.title || '')
      save.disabled = unchanged || !input.value.trim() || !titleInput.value.trim()
      history.disabled = !save.disabled
      message.textContent = save.disabled ? '' : 'Unsaved changes'
    }
    input.oninput = folderInput.oninput = titleInput.oninput = dirty
    const mode = (editing) => {
      input.hidden = !editing
      body.hidden = editing
      edit.hidden = editing
      preview.hidden = !editing
      if (editing) input.focus()
      else body.replaceChildren(markdown(input.value))
    }
    history.onchange = () => {
      const current = data.history.find(
        (r) => r.revision === Number(history.value),
      )
      if (!current) return
      input.value = current.text
      mode(false)
      save.disabled = true
      restore.hidden = current.revision === data.page.revision
      edit.disabled = !restore.hidden
      message.textContent = restore.hidden ? '' : 'Historical revision'
    }
    const init = (result) => {
      data.meta = result.meta
      data.page = result.page
      data.history = result.history || []
      folderInput.value = data.meta.folder || ''
      titleInput.value = data.meta.title || ''
      input.value =
        data.page.text ||
        '# Operational runbook\n\n## Scope\n- Describe the procedure and verification checks.\n\n## Steps\n1. Inspect active workflow state.\n2. Confirm masked outputs before retrying.'
      history.replaceChildren()
      for (const v of [...data.history].reverse()) {
        const opt = el(
          'option',
          'Revision ' +
            v.revision +
            ' · ' +
            v.at.slice(0, 10) +
            (v.actor ? ' · ' + v.actor : ''),
        )
        opt.value = v.revision
        history.append(opt)
      }
      history.hidden = !data.history.length
      restore.hidden = true
      edit.disabled = false
      dirty()
      mode(isNewPage)
      if (!data.page.revision) message.textContent = 'New project runbook · not saved'
    }
    const metaRow = group(
      'row',
      add(el('label', 'Folder'), folderInput),
      add(el('label', 'Title'), titleInput),
    )
    const controls = row(history, edit, preview, restore, save)
    main.append(
      group(
        'row spread',
        el('h2', isNewPage ? 'New project runbook' : data.meta.title || 'Runbook'),
        controls,
      ),
      metaRow,
      message,
      input,
      body,
    )
    init(data)
    return
  }

  const id = workflowId || first
  if (!id) {
    main.append(
      el('p', 'Choose a template to create your first workflow.'),
      link('Library', 'library'),
    )
    return
  }
  const path = '?workflowId=' + encodeURIComponent(id)
  const [data, definition] = await Promise.all([
    api('wiki' + path),
    api('definition' + path),
  ])
  const input = el('textarea')
  input.setAttribute('aria-label', 'Runbook text')
  const history = el('select')
  history.setAttribute('aria-label', 'Page history')
  const message = el('span', '', 'muted')
  const controls = row()
  const edit = button('Edit', () => mode(true))
  const preview = button('Preview', () => mode(false))
  const save = button('Save', async () => {
    const result = await api('wiki-save' + path, {
      text: input.value,
      revision: data.page.revision,
    })
    init(result)
    message.textContent = 'Saved · revision ' + data.page.revision
  })
  const restore = button('Restore draft', () => {
    mode(true)
    dirty()
  })
  const steps = definition.validation.steps || []
  const selected = el('span', '', 'muted')
  const graph = diagram(
    steps,
    (s) => {
      selected.textContent =
        s.name +
        ' · ' +
        (s.action || 'jq.filter') +
        ' · Depends on ' +
        (s.depends?.join(', ') || 'none')
    },
    true,
  )
  const graphPanel = group(
    'wiki-graph',
    group('row spread', el('h2', 'Workflow'), link('Editor', 'editor/' + id)),
    graph.pane,
    selected,
  )
  const dirty = () => {
    save.disabled = input.value === data.page.text || !input.value.trim()
    history.disabled = !save.disabled
    message.textContent = save.disabled ? '' : 'Unsaved changes'
  }
  input.oninput = dirty
  const mode = (editing) => {
    input.hidden = !editing
    body.hidden = editing
    graphPanel.hidden = editing || !steps.length
    edit.hidden = editing
    preview.hidden = !editing
    if (editing) input.focus()
    else body.replaceChildren(markdown(input.value))
  }
  history.onchange = () => {
    const current = data.history.find(
      (r) => r.revision === Number(history.value),
    )
    if (!current) return
    input.value = current.text
    mode(false)
    save.disabled = true
    restore.hidden = current.revision === data.page.revision
    edit.disabled = !restore.hidden
    message.textContent = restore.hidden ? '' : 'Historical revision'
  }
  const init = (result) => {
    data.page = result.page
    data.history = result.history || []
    input.value =
      data.page.text ||
      '# ' +
        id +
        ' runbook\n\n## Before the run\n- Review the definition and inputs.\n\n## If a step fails\n1. Open the attempt and select the failed step.\n2. Check the masked output before retrying.'
    history.replaceChildren()
    for (const v of [...data.history].reverse()) {
      const opt = el(
        'option',
        'Revision ' +
          v.revision +
          ' · ' +
          v.at.slice(0, 10) +
          (v.actor ? ' · ' + v.actor : ''),
      )
      opt.value = v.revision
      history.append(opt)
    }
    history.hidden = !data.history.length
    restore.hidden = true
    edit.disabled = false
    dirty()
    mode(false)
    if (!data.page.revision) message.textContent = 'Suggested draft · not saved'
  }
  controls.append(history, edit, preview, restore, save)
  main.append(
    group('row spread', link(id, 'workflow/' + id), controls),
    message,
    input,
    body,
    graphPanel,
  )
  init(data)
}
