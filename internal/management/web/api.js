export async function api(route, body) {
  let r, text
  try {
    r = await fetch('api/v2/' + route, {
      method: body ? 'POST' : 'GET',
      headers: body ? { 'Content-Type': 'application/json' } : {},
      body: body ? JSON.stringify(body) : undefined,
      signal: AbortSignal.timeout(5000),
      redirect: 'error',
    })
    text = await r.text()
  } catch (e) {
    throw Error(e.name === 'TimeoutError' ? 'Timeout' : 'Offline')
  }
  if (!r.ok)
    throw Error(
      {
        401: 'Unauthorized',
        403: 'Forbidden',
        409: 'Conflict',
        429: 'RateLimited',
        500: 'ServerError',
      }[r.status] || 'Unavailable',
    )
  if (!text.trim()) throw Error('Empty')
  let result
  try {
    result = JSON.parse(text)
  } catch {
    throw Error('Malformed')
  }
  if (result?.schema !== 2) throw Error('Incompatible')
  return result
}
export function eventAction(previous, next) {
  if (next === previous) return 'ignore'
  return next === previous + 1 ? 'refresh' : 'resync'
}
