import test from 'node:test'
import assert from 'node:assert/strict'
import { api, eventAction } from '../internal/management/web/api.js'
test('U03 event sequence', () => {
  assert.equal(eventAction(2, 2), 'ignore')
  assert.equal(eventAction(2, 3), 'refresh')
  assert.equal(eventAction(2, 5), 'resync')
  assert.equal(eventAction(7, 0), 'resync')
})
for (const [status, body, code] of [
  [401, '', 'Unauthorized'],
  [403, '', 'Forbidden'],
  [429, '', 'RateLimited'],
  [500, '', 'ServerError'],
  [200, '', 'Empty'],
  [200, '{', 'Malformed'],
  [200, '{}', 'Incompatible'],
  [0, '', 'Offline'],
  [0, 'TimeoutError', 'Timeout'],
]) {
  test('K06 ' + code, async () => {
    let calls = 0
    const real = global.fetch
    try {
      global.fetch = async (route) => {
        calls++
        assert.equal(
          new URL(route, 'http://127.0.0.1/local/').pathname,
          '/local/api/v2/workflows',
        )
        if (status === 0) throw new DOMException('', body)
        return new Response(body, { status })
      }
      await assert.rejects(api('workflows'), { message: code })
      assert.equal(calls, 1)
    } finally {
      global.fetch = real
    }
  })
}
