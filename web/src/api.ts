type ApiResponse = {
  status?: boolean
  msg?: string
  data?: { short_url?: string }
}

export type ShortenResult = {
  shortUrl: string
  msg: string
  existed: boolean
}

const API_BASE_URL = (import.meta.env.VITE_API_URL ?? '').replace(/\/+$/, '')

export async function createShortUrl(longUrl: string): Promise<ShortenResult> {
  const res = await fetch(`${API_BASE_URL}/url`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ long_url: longUrl }),
  })

  let payload: ApiResponse
  try {
    payload = (await res.json()) as ApiResponse
  } catch {
    throw new Error('Unexpected server response')
  }

  if (!res.ok || !payload.status) {
    throw new Error(payload.msg || 'Failed to shorten URL')
  }

  const shortUrl = payload.data?.short_url
  if (!shortUrl) {
    throw new Error('Short URL missing from response')
  }

  return {
    shortUrl,
    msg: payload.msg || 'Short URL ready',
    existed: /already exists/i.test(payload.msg || ''),
  }
}
