const { chromium } = require('playwright'),
  fs = require('node:fs'),
  path = require('node:path'),
  url = require('node:url'),
  assert = require('node:assert/strict')
;(async () => {
  const b = await chromium.launch({
    channel: 'chromium',
    args: [
      '--disable-background-networking',
      '--host-resolver-rules=MAP * ~NOTFOUND',
    ],
  })
  try {
    const p = await b.newPage({ viewport: { width: 1440, height: 940 } })
    p.setDefaultTimeout(3000)
    let errors = [],
      links = new Set()
    await p.route('**/*', (r) => {
      if (r.request().url().startsWith('file:')) return r.continue()
      errors.push('external')
      return r.abort()
    })
    p.on('pageerror', (e) => errors.push(e.message))
    p.on('console', (m) => {
      if (m.type() === 'error') errors.push(m.text().slice(0, 100))
    })
    await p.goto(
      url.pathToFileURL(path.resolve('artifacts/map/index.html')).href,
    )
    assert.equal(await p.locator('html').getAttribute('lang'), 'en')
    assert.equal(await p.locator('h1').innerText(), 'Project map')
    const collect = async () => {
      for (const l of await p
        .locator('a[href]')
        .evaluateAll((els) => els.map((e) => e.href)))
        links.add(l)
    }
    const steps = p.locator('#steps button')
    assert.equal(await steps.count(), 11)
    for (let i = 0; i < 11; i++) {
      await steps.nth(i).click()
      await p.waitForFunction(
        (i) =>
          document
            .querySelectorAll('#steps button')
            [i].getAttribute('aria-pressed') === 'true',
        i,
      )
      await p.locator('#scene').evaluate((im) => im.decode())
      await collect()
    }
    assert.equal(await p.locator('#channels tr').count(), 4)
    for (const name of ['proof', 'flows', 'map', 'terminal', 'queue']) {
      await p.locator('[data-tab=' + name + ']').click()
      assert.ok(await p.locator('#' + name).isVisible())
    }
    await p.locator('[data-tab=proof]').click()
    assert.equal(
      new Set(await p.locator('#channels td:nth-child(3)').allInnerTexts())
        .size,
      1,
    )
    await steps.first().click()
    await p.waitForFunction(() =>
      document
        .querySelector('#scene')
        .getAttribute('src')
        .endsWith('/connections-compact.png'),
    )
    await p.locator('#scene').evaluate((im) => im.decode())

    await p.locator('[data-tab=map]').click()
    await p.locator('#detail img').waitFor()

    const nodes = p.locator('#chart g.node')
    assert.equal(await nodes.count(), 13)
    for (let i = 0; i < 13; i++) {
      const n = nodes.nth(i)
      await n.click()
      await p.waitForFunction(
        (t) => document.querySelector('#detail h2').textContent === t,
        await n.getAttribute('aria-label'),
      )
      await collect()
    }
    const system = p.locator('#chart [aria-label="System Terminal"]')
    await system.press('Enter')
    await p.getByText('All four views').click()
    const terminal = p.locator('#terminal-tabs button')
    assert.equal(await terminal.count(), 4)
    for (const [i, expected] of [
      ['../pass2/features/03-admin-panel-before-revoke.png', '../pass2/features/result.json'],
      ['../readme/gotty-classic-live.png', '../gotty/result.json'],
      ['../pass2/features/13-mobile-admin.png', '../pass2/features/result.json'],
      ['../pass2/system-terminal-linux/linux/Management-live.png', '../pass2/system-terminal-linux/linux/result.json'],
    ].entries()) {
      await terminal.nth(i).click()
      await p.locator('#terminal-tabs button[aria-pressed=true]').filter({ hasText: await terminal.nth(i).innerText() }).waitFor()
      await p.locator('#terminal-image').evaluate(img => img.decode())
      assert.equal(await p.locator('#terminal-image').getAttribute('src'), expected[0])
      assert.equal(await p.locator('#terminal-result').getAttribute('href'), expected[1])
      await collect()
    }
    await p.locator('[data-tab=flows]').click()
    assert.equal(await p.locator('#cards article').count(), 15)
    await collect()
    await p.locator('#cards button').first().click()
    assert.match(
      await p.locator('#cards pre:visible').first().innerText(),
      /executor: jq|action:/,
    )
    for (const name of ['Default', 'Cart', 'DevSecOps']) {
      await p.getByRole('button', { name, exact: true }).click()
      await p.waitForFunction(
        () => document.querySelectorAll('#cards article').length === 5,
      )
    }
    await p.locator('#blocked').click()
    assert.equal(await p.locator('#jobs details[open]').count(), 3)
    await p.locator('#reset').click()
    assert.equal(await p.locator('#jobs details').count(), 86)
    await collect()
    await p.locator('#query').fill('W06')
    assert.equal(await p.locator('#jobs details').count(), 1)
    await p.setViewportSize({ width: 390, height: 820 })
    for (const name of ['proof', 'map', 'terminal', 'flows', 'queue']) {
      await p.locator('[data-tab=' + name + ']').click()
      assert.ok(
        await p.evaluate(
          () => document.documentElement.scrollWidth <= innerWidth,
        ),
      )
    }
    for (const l of links) {
      assert.ok(l.startsWith('file:'))
      assert.ok(fs.existsSync(url.fileURLToPath(l)), l)
    }
    assert.deepEqual(errors, [])
    const result = {
      status: 'PASS',
      links: links.size,
      modules: 13,
      terminalViews: 4,
      templates: 15,
      items: 86,
      blocked: 3,
      scenes: 11,
      channels: 4,
      browser: b.version(),
    }
    fs.writeFileSync(
      'artifacts/pass2/map-browser.json',
      JSON.stringify(result, null, 2) + '\n',
    )
    console.log(result)
  } finally {
    await b.close()
  }
})().catch((e) => {
  console.error(e.message.slice(0, 290))
  process.exitCode = 1
})
