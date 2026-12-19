import { mountWorkspace } from './workspace.js'
const shell = mountWorkspace(document.querySelector('#workspace'), {
  edition: 'Local edition',
  navigation: [
    { group: 'Workspace' },
    { key: 'overview', href: '#demo-content', label: 'Overview' },
  ],
})
shell.select('overview')
shell.project.textContent = 'Workspace  /  Reports'
shell.ready.textContent = 'Local demo'
shell.view.append(document.querySelector('#demo-content'))
let views = 0,
  filters = 0
const period = document.querySelector('#period')
const update = () => {
  document.querySelector('#counts').textContent =
    'Reports opened ' + views + ' · Filters applied ' + filters
}
document.querySelector('#reports-tab').onclick = () => {
  views++
  period.disabled = false
  update()
}
period.onchange = () => {
  filters++
  document.querySelector('#summary-table').hidden =
    period.value !== 'this-month'
  update()
}
