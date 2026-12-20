// Verify the installed private gallery against its source index and test records.
const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const { createHash } = require('node:crypto')
const { fileURLToPath, pathToFileURL } = require('node:url')
const { chromium } = require('playwright')

async function check() {
  const root = path.resolve(__dirname, '../../artifacts')
  const gallery = path.join(root, 'readme')
  const base = pathToFileURL(root + path.sep).href
  const rows = JSON.parse(fs.readFileSync(path.join(gallery, 'images.json')))
  assert.equal(rows.length, 43)
  assert.equal(new Set(rows.map(r => r.name)).size, rows.length)
  const digest = f => createHash('sha256').update(fs.readFileSync(f)).digest('hex')
  for (const r of rows) {
    for (const f of [path.join(root, r.source), path.join(gallery, r.name), path.join(root, 'guide/_images', r.name)]) {
      assert(fs.realpathSync(f).startsWith(root + path.sep))
      assert.equal(digest(f), r.sha256)
    }
    assert(['linux-arm64', 'darwin-arm64'].includes(r.platform))
    assert.match(r.binarySha256, /^[0-9a-f]{64}$/)
    assert(fs.existsSync(path.join(root, r.result)))
  }
  const browser = await chromium.launch({ channel: 'chromium', args: [
    '--disable-background-networking', '--host-resolver-rules=MAP * ~NOTFOUND',
  ] })
  try {
    const page = await browser.newPage()
    const errors = []
    const links = new Set()
    page.on('pageerror', e => errors.push(e.name))
    await page.route('**/*', route => {
      if (route.request().url().startsWith(base)) return route.continue()
      errors.push('external')
      return route.abort()
    })
    for (const width of [1440, 390]) {
      await page.setViewportSize({ width, height: 900 })
      await page.goto(base + 'readme/index.html')
      await page.getByRole('link', {name:'System Terminal', exact:true}).click()
      await page.waitForURL('**/index.html#system-terminal')
      const figures = await page.locator('figure').evaluateAll(async figs => Promise.all(figs.map(async fig => {
        const img = fig.querySelector('img')
        await img.decode()
        return [img.getAttribute('src'), img.alt, img.src === img.closest('a').href,
          fig.querySelector('figcaption a').getAttribute('href')]
      })))
      assert.deepEqual(figures, rows.map(r => [r.name, r.title, true, '../' + r.result]))
      assert.equal(await page.locator('#system-terminal + section img').count(), 4)
      assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth))
      for (const link of await page.locator('a').evaluateAll(els => els.map(el => el.href))) {
        assert(link.startsWith(base))
        assert(fs.existsSync(fileURLToPath(link)))
        if (new URL(link).hash) assert.equal(await page.locator(new URL(link).hash).count(), 1)
        links.add(link)
      }
    }
    assert.deepEqual(errors, [])
    console.log(JSON.stringify({status:'PASS', images:rows.length, links:links.size, widths:[1440,390], browser:browser.version()}))
  } finally {
    await browser.close()
  }
}
check().catch(e => { console.error(e.message.slice(0, 400)); process.exitCode = 1 })
