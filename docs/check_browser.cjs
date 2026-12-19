// Check the local HTML guide with Playwright and its matching Chromium build.
const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const { pathToFileURL } = require('node:url')
const { chromium } = require('playwright')

async function check() {
  const root = path.resolve(process.argv[2] || 'build/html')
  const base = pathToFileURL(root + path.sep).href
  const files = fs.readdirSync(root, { recursive: true }).filter(f => f.endsWith('.html'))
  assert(files.includes('index.html') && files.includes('platforms.html'))
  for (const topic of ['build-matrix', 'workflow-collections', 'system-terminal', 'storage']) {
    assert(files.some(f => f.split(path.sep).join('/') === 'components/' + topic + '.html'))
  }
  const browser = await chromium.launch({
    channel: 'chromium',
    args: ['--disable-background-networking', '--host-resolver-rules=MAP * ~NOTFOUND'],
  })
  const errors = []
  const figures = new Set()
  const widths = [1440, 390]
  try {
    const page = await browser.newPage({ locale: 'en-US' })
    await page.route('**/*', route => {
      if (route.request().url().startsWith(base)) return route.continue()
      errors.push('Request outside guide')
      return route.abort()
    })
    page.on('pageerror', e => errors.push(e.name))
    page.on('requestfailed', req => errors.push(path.basename(req.url())))
    for (const width of widths) {
      await page.setViewportSize({ width, height: 900 })
      for (const file of files) {
        await page.goto(pathToFileURL(path.join(root, file)).href)
        const state = await page.evaluate(async () => {
          await document.fonts.ready
          return {
            dark: getComputedStyle(document.body).colorScheme === 'dark',
            english: document.documentElement.lang === 'en',
            fits: document.documentElement.scrollWidth <= innerWidth,
            tables: [...document.querySelectorAll('table.stackable')].every(table =>
              table.getBoundingClientRect().right <= innerWidth &&
              (innerWidth > 700 || getComputedStyle(table.querySelector('td')).display === 'block')),
            loaded: [...document.images].every(img => img.complete && img.naturalWidth > 0),
            figures: [...document.querySelectorAll('figure img')].map(img =>
              img.alt && img.closest('a')?.href === img.src ? img.src : ''),
          }
        })
        for (const key of ['dark', 'english', 'fits', 'tables', 'loaded']) {
          if (!state[key]) errors.push(`${file} at ${width}: ${key}`)
        }
        for (const src of state.figures) {
          if (!src) errors.push(`${file}: missing description or full-size link`)
          figures.add(src)
        }
      }
    }
    await page.goto(base + 'index.html')
    await page.locator('.rst-content a[href="components/mcp.html"]').click()
    await page.locator('#authenticated-http').waitFor()
    await page.goto(base + 'search.html?q=MCP')
    await page.locator('#search-results a[href*="components/mcp"]').first().waitFor({ timeout: 5000 })
    if (fs.existsSync(path.join(root, '_images'))) {
      const expected = fs.readdirSync(path.join(root, '_images')).filter(f => f.endsWith('.png'))
      assert.equal(figures.size, expected.length)
      if (expected.some(f => f.startsWith('gotty-'))) {
        await page.goto(base + 'components/system-terminal.html')
        assert.equal(await page.locator('figure img[src*="gotty-"]').count(), 4)
      }
    }
    assert.deepEqual(errors, [])
    console.log(JSON.stringify({ browser: browser.version(), pages: files.length,
      widths, layouts: files.length * widths.length, figures: figures.size, status: 'PASS' }))
  } finally {
    await browser.close()
  }
}

check().catch(error => {
  console.error(error)
  process.exitCode = 1
})
