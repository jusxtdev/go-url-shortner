/**
 * Calls the backend to create (or fetch existing) short URL.
 * @param {string} longUrl
 * @returns {Promise<{shortUrl: string, msg: string, existed: boolean}>}
 */
export async function createShortUrl(longUrl) {
  const res = await fetch('/url', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ long_url: longUrl }),
  })

  let payload
  try {
    payload = await res.json()
  } catch {
    throw new Error('Unexpected server response')
  }

  if (!res.ok || !payload?.status) {
    throw new Error(payload?.msg || 'Failed to shorten URL')
  }

  const shortUrl = payload?.data?.short_url
  if (!shortUrl) {
    throw new Error('Short URL missing from response')
  }

  return {
    shortUrl,
    msg: payload.msg || 'Short URL ready',
    existed: /already exists/i.test(payload.msg || ''),
  }
}
