import { useState, type FormEvent } from 'react'
import { ArrowUpRight, Check, Copy, Link2, Loader2 } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import { createShortUrl, type ShortenResult } from '@/api'

function isValidHttpUrl(value: string) {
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
  const [result, setResult] = useState<ShortenResult | null>(null)
  const [copied, setCopied] = useState(false)

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setError('')
    setCopied(false)

    const trimmed = longUrl.trim()
    if (!trimmed) {
      setError('Enter a URL to shorten.')
      return
    }
    if (!isValidHttpUrl(trimmed)) {
      setError('Use a valid URL starting with http:// or https://')
      return
    }

    setLoading(true)
    setResult(null)
    try {
      setResult(await createShortUrl(trimmed))
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Something went wrong')
    } finally {
      setLoading(false)
    }
  }

  async function handleCopy() {
    if (!result) return
    try {
      await navigator.clipboard.writeText(result.shortUrl)
      setCopied(true)
      window.setTimeout(() => setCopied(false), 1600)
    } catch {
      setError('Could not copy to clipboard')
    }
  }

  return (
    <div className="min-h-screen bg-zinc-950 text-zinc-300">
      <div className="mx-auto max-w-6xl px-4 py-12 sm:px-6 sm:py-20">
        <header className="mb-8 flex items-center gap-2.5">
          <div className="flex h-8 w-8 items-center justify-center border border-zinc-800 bg-zinc-900/50 text-zinc-300">
            <Link2 className="h-4 w-4" strokeWidth={1.75} />
          </div>
          <div>
            <h1 className="text-xl font-semibold tracking-tight text-zinc-100">
              URL Shortener
            </h1>
            <p className="text-xs text-zinc-500">go + react</p>
          </div>
        </header>

        <main className="mx-auto w-full max-w-2xl space-y-4">
          <Card className="border border-zinc-800/80 bg-zinc-900/50 shadow-[inset_0_1px_0_0_rgba(255,255,255,0.06)]">
            <CardHeader className="border-b border-zinc-800/80">
              <CardTitle className="text-xl font-semibold tracking-tight text-zinc-100">
                Shorten a URL
              </CardTitle>
              <CardDescription className="text-sm text-zinc-400">
                Paste a long link to create a short one.
              </CardDescription>
            </CardHeader>
            <CardContent>
              <form onSubmit={handleSubmit} className="space-y-4">
                <div className="space-y-2">
                  <Label htmlFor="longUrl" className="text-xs font-medium uppercase tracking-wider text-zinc-400">
                    Long URL
                  </Label>
                  <div className="flex flex-col gap-2 sm:flex-row">
                    <Input
                      id="longUrl"
                      type="url"
                      inputMode="url"
                      autoComplete="off"
                      spellCheck={false}
                      placeholder="https://example.com/a/very/long/path"
                      value={longUrl}
                      onChange={(e) => setLongUrl(e.target.value)}
                      disabled={loading}
                      aria-invalid={Boolean(error)}
                      className="h-9 bg-zinc-950/60 text-sm text-zinc-200 border-zinc-800 focus-visible:border-indigo-500 focus-visible:ring-indigo-500/30"
                    />
                    <Button
                      type="submit"
                      disabled={loading}
                      className="h-9 shrink-0 bg-indigo-500 px-3 py-1.5 text-sm text-white hover:bg-indigo-400 shadow-[inset_0_1px_0_0_rgba(255,255,255,0.12)]"
                    >
                      {loading ? (
                        <>
                          <Loader2 className="h-4 w-4 animate-spin" strokeWidth={1.75} />
                          Working
                        </>
                      ) : (
                        'Shorten'
                      )}
                    </Button>
                  </div>
                  {error ? (
                    <p className="text-xs text-red-400">{error}</p>
                  ) : (
                    <p className="text-xs text-zinc-500">http:// or https:// required</p>
                  )}
                </div>
              </form>
            </CardContent>
          </Card>

          <Card className="border border-zinc-800/80 bg-zinc-900/50 shadow-[inset_0_1px_0_0_rgba(255,255,255,0.06)]">
            <CardHeader className="border-b border-zinc-800/80">
              <div className="flex items-center justify-between">
                <CardTitle className="text-xs font-medium uppercase tracking-wider text-zinc-400">
                  Result
                </CardTitle>
                {result && (
                  <Badge
                    variant="outline"
                    className="border-emerald-500/20 bg-emerald-500/10 text-emerald-400 font-mono text-xs tabular-nums"
                  >
                    {result.existed ? 'existing' : 'created'}
                  </Badge>
                )}
              </div>
            </CardHeader>
            <CardContent className="min-h-30 pt-4">
              {loading ? (
                <div className="space-y-3" aria-label="Loading result">
                  <Skeleton className="h-3 w-20 animate-pulse rounded bg-zinc-800/50" />
                  <Skeleton className="h-4 w-full animate-pulse rounded bg-zinc-800/50" />
                  <Skeleton className="h-4 w-2/3 animate-pulse rounded bg-zinc-800/50" />
                </div>
              ) : result ? (
                <div className="space-y-3">
                  <div className="flex items-start justify-between gap-3">
                    <a
                      href={result.shortUrl}
                      target="_blank"
                      rel="noreferrer"
                      className="min-w-0 break-all text-sm text-zinc-100 underline decoration-zinc-700 underline-offset-4 hover:text-indigo-300"
                    >
                      {result.shortUrl}
                    </a>
                    <div className="flex shrink-0 items-center gap-1">
                      <Button
                        variant="ghost"
                        size="icon"
                        aria-label="Open short URL"
                        className="h-8 w-8 text-zinc-400 hover:bg-zinc-800/60 hover:text-zinc-100"
                        render={
                          <a href={result.shortUrl} target="_blank" rel="noreferrer" />
                        }
                      >
                        <ArrowUpRight className="h-4 w-4" strokeWidth={1.75} />
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon"
                        aria-label="Copy short URL"
                        onClick={handleCopy}
                        className="h-8 w-8 text-zinc-400 hover:bg-zinc-800/60 hover:text-zinc-100"
                      >
                        {copied ? (
                          <Check className="h-4 w-4 text-emerald-400" strokeWidth={1.75} />
                        ) : (
                          <Copy className="h-4 w-4" strokeWidth={1.75} />
                        )}
                      </Button>
                    </div>
                  </div>
                  <p className="text-xs font-mono text-zinc-500 tabular-nums">{result.msg}</p>
                </div>
              ) : (
                <div className="flex flex-col items-start justify-between gap-3 sm:flex-row sm:items-center">
                  <p className="text-sm leading-relaxed text-zinc-400">
                    No short URL yet.
                  </p>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={() => {
                      setLongUrl('https://example.com')
                      setError('')
                    }}
                    className="h-8 px-3 py-1.5 border-zinc-800 text-zinc-300 hover:bg-zinc-800/60"
                  >
                    Use example URL
                  </Button>
                </div>
              )}
            </CardContent>
          </Card>

          <p className="text-center text-xs font-mono text-zinc-600 tabular-nums">
            API: POST /url · GET /s/:id · proxy → localhost:8080
          </p>
        </main>
      </div>
    </div>
  )
}
