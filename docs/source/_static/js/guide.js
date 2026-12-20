// Use the original column names when showing a row vertically on small screens.
document.addEventListener('DOMContentLoaded', () => {
  for (const table of document.querySelectorAll('.rst-content table.docutils')) {
    if (table.tHead?.rows.length !== 1 || table.querySelector('[rowspan], [colspan]')) continue
    const headings = [...table.tHead.rows[0].cells].map(cell => cell.textContent.trim())
    for (const body of table.tBodies) {
      for (const row of body.rows) {
        for (const cell of row.cells) cell.dataset.heading = headings[cell.cellIndex]
      }
    }
    table.classList.add('stackable')
  }
})
