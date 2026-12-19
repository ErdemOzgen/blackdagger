// Read and validate local deliverables in an isolated browser. No captures.
const fs = require('node:fs'),
  path = require('node:path')
const { pathToFileURL, fileURLToPath } = require('node:url')
const { chromium } = require('playwright')
const assert = require('node:assert/strict')
const root = path.resolve('artifacts')
async function run() {
  const browser = await chromium.launch({
    channel: 'chromium',
    args: [
      '--disable-background-networking',
      '--host-resolver-rules=MAP * ~NOTFOUND',
    ],
  })
  const errors = []
  const result = {
    browser: browser.version(),
    pages: 0,
    images: 0,
    links: 0,
    layouts: 0,
  }
  try {
    const page = await browser.newPage({ locale: 'en-US', timezoneId: 'UTC' })
    await page.route('**/*', (r) => {
      if (r.request().url().startsWith('file:///')) return r.continue()
      errors.push('EXTERNAL')
      return r.abort()
    })
    page.on('pageerror', (e) => errors.push(e.name))
    for (const file of [
      'readme/index.html',
      'guide/index.html',
      'guide/components/mcp.html',
      'guide/components/management.html',
      'guide/components/web-kit.html',
      'guide/components/blackdagger-yamls.html',
    ]) {
      await page.goto(pathToFileURL(path.join(root, file)).href)
      assert.equal(
        await page.evaluate(() => getComputedStyle(document.body).colorScheme),
        'dark',
      )
      if (file.endsWith('/mcp.html')) {
        const submenu = page.locator(
          '.wy-menu-vertical li.toctree-l2.current li.toctree-l3 > a',
        )
        assert.ok((await submenu.count()) > 0)
        assert.ok(
          await submenu.evaluateAll((links) =>
            links.every((link) => {
              const style = getComputedStyle(link)
              return (
                style.backgroundColor === 'rgb(30, 30, 30)' &&
                style.color === 'rgb(221, 221, 221)'
              )
            }),
          ),
          'Readable nested menu',
        )
      }
      const links = await page
        .locator('a[href]')
        .evaluateAll((list) => list.map((a) => a.href))
      for (const url of links) {
        if (!url.startsWith('file:')) continue
        const dest = fileURLToPath(url)
        assert.ok(dest.startsWith(root + path.sep) && fs.existsSync(dest))
        result.links++
      }
      const images = await page
        .locator('img')
        .evaluateAll((imgs) =>
          imgs.map((im) => im.complete && im.naturalWidth > 0),
        )
      assert.ok(images.every(Boolean))
      if (file.startsWith('readme')) assert.equal(images.length, 39)
      result.images += images.length
      result.pages++
      for (const width of [1440, 390]) {
        await page.setViewportSize({ width, height: 900 })
        assert.ok(
          await page.evaluate(
            () => document.documentElement.scrollWidth <= innerWidth,
          ),
          file + ' at ' + width,
        )
        result.layouts++
      }
    }
    assert.deepEqual(errors, [])
    result.status = 'PASS'
    console.log(result)
    fs.writeFileSync(
      'artifacts/guide-browser.json',
      JSON.stringify(result, null, 2) + '\n',
    )
  } finally {
    await browser.close()
  }
}
run().catch((e) => {
  console.log(e.message.slice(0, 100))
  process.exitCode = 1
})
