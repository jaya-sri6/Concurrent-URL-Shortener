import { useEffect, useState, type FormEvent } from 'react'
import api from '../api/api'
import TopNav from '../components/TopNav'
import UrlCard from '../components/UrlCard'

interface UrlItem {
  id: string
  original_url: string
  short_code: string
  click_count: number
  created_at: string
}

const DashboardPage = () => {
  const [urls, setUrls] = useState<UrlItem[]>([])
  const [originalUrl, setOriginalUrl] = useState('')
  const [customAlias, setCustomAlias] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const loadUrls = async () => {
    try {
      const { data } = await api.get('/api/url/all')
      setUrls(data.urls || [])
    } catch (err: any) {
      setError(err.response?.data?.error || 'Unable to load URLs')
    }
  }

  useEffect(() => {
    loadUrls()
  }, [])

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setLoading(true)
    setError('')
    try {
      await api.post('/api/url/shorten', { original_url: originalUrl, custom_alias: customAlias })
      setOriginalUrl('')
      setCustomAlias('')
      await loadUrls()
    } catch (err: any) {
      setError(err.response?.data?.error || 'Cannot shorten URL')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen px-4 py-8 sm:px-8">
      <TopNav />
      <div className="mt-8 grid gap-6 lg:grid-cols-[1fr_360px]">
        <div className="space-y-6">
          <div className="card p-8">
            <h2 className="text-2xl font-semibold text-white">Create a shortened link</h2>
            <form onSubmit={submit} className="mt-6 space-y-4">
              <div>
                <label className="block text-sm text-slate-400">Original URL</label>
                <input value={originalUrl} onChange={(e) => setOriginalUrl(e.target.value)} type="url" placeholder="https://example.com" className="mt-2 w-full rounded-3xl border border-slate-700 bg-slate-950 px-4 py-3 text-slate-100 outline-none focus:border-cyan-400" />
              </div>
              <div>
                <label className="block text-sm text-slate-400">Custom alias (optional)</label>
                <input value={customAlias} onChange={(e) => setCustomAlias(e.target.value)} placeholder="my-link" className="mt-2 w-full rounded-3xl border border-slate-700 bg-slate-950 px-4 py-3 text-slate-100 outline-none focus:border-cyan-400" />
              </div>
              {error && <p className="text-sm text-red-400">{error}</p>}
              <button type="submit" disabled={loading} className="rounded-3xl bg-cyan-500 px-5 py-3 font-semibold text-slate-950 transition hover:bg-cyan-400 disabled:cursor-not-allowed disabled:opacity-60">{loading ? 'Creating...' : 'Create short link'}</button>
            </form>
          </div>
          <div className="space-y-4">
            {urls.length === 0 ? (
              <div className="card p-8 text-center text-slate-400">No URLs yet. Create one to see analytics and QR cards.</div>
            ) : (
              urls.map((url) => <UrlCard key={url.id} url={url} />)
            )}
          </div>
        </div>
        <div className="card p-6">
          <h3 className="text-lg font-semibold text-white">Quick summary</h3>
          <p className="mt-3 text-slate-400">Your dashboard shows your latest links and click count. Click any item to view more analytics.</p>
        </div>
      </div>
    </div>
  )
}

export default DashboardPage
