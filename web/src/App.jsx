import { useState } from 'react'
import { createShortUrl } from './api'

function isValidHttpUrl(value) {
  try {
    const url = new URL(value)
    return url.protocol === 'http:' || url.protocol === 'https:'
  } catch {
    return false
  }
}

export default function App() {
  const [longUrl, setLongUrl] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [result, setResult] = useState(null) // { shortUrl, msg, existed }
  const [copied, setCopied] = useState(false)

  async function handleSubmit(e) {
    e.preventDefault()
    setError('')
    setCopied(false)

    const trimmed = longUrl.trim()
    if (!trimmed) {
      setError('enter a url')
      return
    }
    if (!isValidHttpUrl(trimmed)) {
      setError('use a valid http:// or https:// url')
      return
    }

    setLoading(true)
    setResult(null)
    try {
      const data = await createShortUrl(trimmed)
      setResult(data)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'something went wrong')
    } finally {
      setLoading(false)
    }
  }

  async function handleCopy() {
    if (!result?.shortUrl) return
    try {
      await navigator.clipboard.writeText(result.shortUrl)
      setCopied(true)
      setTimeout(() => setCopied(false), 1500)
    } catch {
      setError('could not copy to clipboard')
    }
  }

  return (
    <div className="min-h-screen bg-[#0b0e14] text-[#bfbdb6] px-4 py-10 sm:py-16">
      <main className="mx-auto w-full max-w-2xl">
        <pre className="text-[#e6b450] text-sm leading-tight select-none">
{`+--------------------------------------+
|  url-shortener                       |
+--------------------------------------+`}
        </pre>

        <p className="mt-4 text-sm text-[#6c7380]">
          <span className="text-[#7fd962]">&gt;</span> paste a long url, get a short one
        </p>

        <form onSubmit={handleSubmit} className="mt-8 space-y-4">
          <div>
            <label htmlFor="longUrl" className="block text-sm text-[#bfbdb6] mb-2">
              <span className="text-[#e6b450]">long_url</span>:
            </label>
            <div className="flex flex-col gap-3 sm:flex-row">
              <input
                id="longUrl"
                name="longUrl"
                type="url"
                autoComplete="off"
                spellCheck={false}
                placeholder="https://example.com/very/long/link"
                value={longUrl}
                onChange={(e) => setLongUrl(e.target.value)}
                disabled={loading}
                className="w-full min-w-0 flex-1 border border-[#2d3640] bg-[#0f131a] px-3 py-3 text-sm text-[#bfbdb6] outline-none placeholder:text-[#565b66] focus:border-[#e6b450] disabled:opacity-60"
              />
              <button
                type="submit"
                disabled={loading}
                className="border border-[#e6b450] bg-transparent px-5 py-3 text-sm text-[#e6b450] transition hover:bg-[#e6b450]/10 focus:outline-none focus:ring-1 focus:ring-[#e6b450] disabled:cursor-not-allowed disabled:opacity-50 sm:min-w-[130px]"
              >
                {loading ? '[ ... ]' : '[ shorten ]'}
              </button>
            </div>
          </div>

          {error && (
            <p role="alert" className="text-sm text-[#f07178]">
              [error] {error}
            </p>
          )}
        </form>

        {result && (
          <div className="mt-8 border border-[#1c212b] bg-[#0f131a] p-4">
            <p className="text-xs text-[#6c7380]">
              {result.existed ? 'already exists' : 'short_url'}
            </p>
            <div className="mt-2 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
              <a
                href={result.shortUrl}
                target="_blank"
                rel="noreferrer"
                className="min-w-0 break-all text-[#39bae6] underline decoration-[#39bae6]/40 underline-offset-4 hover:text-[#59c2ff]"
                title={result.shortUrl}
              >
                {result.shortUrl}
              </a>
              <button
                type="button"
                onClick={handleCopy}
                className="shrink-0 border border-[#2d3640] px-3 py-2 text-sm text-[#bfbdb6] hover:border-[#39bae6] hover:text-[#39bae6] focus:outline-none focus:ring-1 focus:ring-[#39bae6] self-start"
              >
                {copied ? '[ copied ]' : '[ copy ]'}
              </button>
            </div>
            <p className="mt-3 text-xs text-[#7fd962]">ok: {result.msg}</p>
          </div>
        )}

        <p className="mt-10 text-xs text-[#3e4451]">
          -- ayu dark / go + react
        </p>
      </main>
    </div>
  )
}
