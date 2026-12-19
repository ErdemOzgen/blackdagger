// Shared by the server, portable management and the offline companion.
// Adapters supply routes, capabilities and data. This module never makes requests.
const paths = {
  search: 'M17 17l5 5 M18 10a8 8 0 1 1-16 0 8 8 0 1 1 16 0',
  close: 'M15 6l-6 6 6 6',
  menu: 'M3 5h18 M3 12h18 M3 19h18',
  docs: 'M12 6Q7 3 2 5v15q5-2 10 1 5-3 10-1V5q-5-2-10 1v15',
  timeline: 'M3 3v18h18 M7 6h7 M10 11h10 M6 16h6',
  overview: 'M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z',
  library: 'M4 4v16 M9 4v16 M14 5l5 15',
  inventory: 'M12 2l9 5v10l-9 5-9-5V7z M3 7l9 5 9-5 M12 12v10 M8 5l9 5',
  reports: 'M5 3h10l4 4v14H5z M9 16v-3 M12 16V9 M15 16v-5',
  sources:
    'M4 6a8 3 0 1 1 16 0 8 3 0 1 1-16 0v12a8 3 0 0 0 16 0V6 M4 12a8 3 0 0 0 16 0',
  analysis:
    'M10 3Q11 12 19 13 11 14 10 22 9 14 2 13 9 12 10 3z M19 2v6 M16 5h6',
  connections:
    'M9 8l3-3a5 5 0 0 1 7 7l-3 3 M15 16l-3 3a5 5 0 0 1-7-7l3-3 M8 16l8-8',
  wiki: 'M12 6Q7 3 2 5v15q5-2 10 1 5-3 10-1V5q-5-2-10 1v15',
  terminal: 'M2 4h20v16H2z M6 9l3 3-3 3 M12 15h5',
  pair: 'M2 5h20v15H2z M2 10h20 M6 7.5h1 M10 7.5h1',
  succeeded: 'M4 12l5 5L20 6',
  failed: 'M6 6l12 12 M18 6 6 18',
  unknown: 'M8 8a4 4 0 1 1 6 3.5q-2 1-2 3 M12 18v1',
  flow: 'M3 3h6v6H3z M15 15h6v6h-6z M6 9v9h9 M15 3h6v6h-6z M9 6h6',
}
export function icon(name) {
  const ns = 'http://www.w3.org/2000/svg',
    svg = document.createElementNS(ns, 'svg'),
    path = document.createElementNS(ns, 'path')
  svg.setAttribute('viewBox', '0 0 24 24')
  svg.setAttribute('aria-hidden', 'true')
  path.setAttribute('d', paths[name] || paths.flow)
  svg.append(path)
  return svg
}
export function element(type, cls = '', text = '') {
  const node = document.createElement(type)
  if (cls) node.className = cls
  node.textContent = text
  return node
}
export function brand(src = 'blackdagger.png') {
  const logo = element('div', 'brand')
  const mark = document.createElement('img')
  mark.width = 184
  mark.height = 184
  mark.alt = 'BlackDagger'
  mark.src = src
  logo.append(mark, element('span', '', 'BlackDagger'))
  return logo
}
export function anchor(label, href, follow) {
  const link = element('a', '', label)
  link.href = href
  if (follow)
    link.onclick = (event) => {
      if (
        event.button ||
        event.metaKey ||
        event.ctrlKey ||
        event.shiftKey ||
        event.altKey
      )
        return
      event.preventDefault()
      follow(href)
    }
  return link
}
export function mountWorkspace(root, options) {
  const byId = (type, id) => Object.assign(document.createElement(type), { id })
  const side = element('header', 'bd-side'),
    mast = element('div', 'mast'),
    nav = byId('nav', 'workspace-nav'),
    footer = element('div', 'local'),
    version = byId('span', 'version'),
    main = element('main', 'bd-main'),
    bar = element('div', 'bar'),
    project = byId('span', 'project'),
    ready = byId('span', 'ready'),
    notice = byId('div', 'notice'),
    view = byId('section', 'view'),
    toggle = element('button', 'menu-toggle')
  nav.setAttribute('aria-label', 'Workspace')
  for (const entry of options.navigation) {
    if (entry.group) {
      nav.append(element('small', '', entry.group))
      continue
    }
    const a = anchor(
      '',
      entry.href,
      entry.external ? undefined : entry.follow || options.follow,
    )
    if (entry.external) {
      a.target = '_blank'
      a.rel = 'noopener noreferrer'
    }
    a.dataset.key = entry.key
    a.setAttribute('aria-label', entry.label)
    a.title = entry.label
    a.append(icon(entry.key), element('span', '', entry.label))
    nav.append(a)
  }
  const emblem = brand(options.logo)
  const appTitle = element('strong', 'app-title', 'BlackDagger')
  const tabIcon =
    document.querySelector('link[rel="icon"]') || document.createElement('link')
  tabIcon.rel = 'icon'
  tabIcon.href = emblem.querySelector('img').src
  if (!tabIcon.isConnected) document.head.append(tabIcon)
  toggle.setAttribute('aria-controls', nav.id)
  mast.append(emblem)
  footer.append(element('strong', '', options.edition), version)
  version.textContent = options.version || ''
  side.append(mast, nav, footer)
  if (options.color) nav.style.setProperty('--nav-start', options.color)
  ready.setAttribute('role', 'status')
  notice.setAttribute('role', 'alert')
  view.tabIndex = -1
  ready.textContent = 'Opening…'
  bar.append(ready, appTitle, project)
  const wrap = (node) => {
    const div = element('div', 'bd bd-slot')
    div.append(node)
    return div
  }
  main.append(wrap(bar), notice, view)
  root.classList.add('bd-workspace')
  root.replaceChildren(wrap(side), main)
  const narrow = matchMedia('(max-width: 930px)')
  function expand(open) {
    toggle.replaceChildren(icon(open ? 'close' : 'menu'))
    root.classList.toggle('folded', !open)
    toggle.setAttribute('aria-expanded', String(open))
    toggle.setAttribute(
      'aria-label',
      open ? 'Collapse navigation' : 'Expand navigation',
    )
    toggle.title = toggle.getAttribute('aria-label')
  }
  const adapt = () => {
    if (narrow.matches) mast.append(toggle)
    else bar.prepend(toggle)
    expand(!narrow.matches)
  }
  narrow.addEventListener('change', adapt)
  toggle.onclick = () => expand(root.classList.contains('folded'))
  side.onkeydown = toggle.onkeydown = (e) => {
    if (e.key === 'Escape') {
      e.stopPropagation()
      expand(false)
      toggle.focus()
    }
  }
  function select(key) {
    for (const a of nav.querySelectorAll('a')) {
      if (a.dataset.key === key) a.setAttribute('aria-current', 'page')
      else a.removeAttribute('aria-current')
    }
  }
  adapt()
  return {
    view,
    bar,
    project,
    ready,
    notice,
    version,
    select,
    destroy() {
      toggle.onkeydown = null
      narrow.removeEventListener('change', adapt)
      root.replaceChildren()
    },
  }
}
