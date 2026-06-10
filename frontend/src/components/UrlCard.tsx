import { useMemo } from 'react'

interface Props {
  url: {
    id: string
    original_url: string
    short_code: string
    click_count: number
    created_at: string
    expires_at?: string
  }
}

const UrlCard = ({ url }: Props) => {
  const shortLink = useMemo(() => `${window.location.origin}/${url.short_code}`, [url.short_code])
  return (
    <div className="card p-5 transition hover:-translate-y-1">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <p className="text-sm uppercase tracking-[0.2em] text-cyan-300">Short URL</p>
          <p className="break-all text-lg font-semibold text-white">{shortLink}</p>
        </div>
        <div className="rounded-2xl bg-slate-950/80 px-4 py-2 text-sm text-slate-300">Clicks: {url.click_count}</div>
      </div>
      <p className="mt-4 text-sm text-slate-400">Original: {url.original_url}</p>
      <p className="mt-2 text-xs text-slate-500">Created: {new Date(url.created_at).toLocaleString()}</p>
    </div>
  )
}

export default UrlCard
