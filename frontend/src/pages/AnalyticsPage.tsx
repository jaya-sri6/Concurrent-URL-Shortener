import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import api from '../api/api'
import TopNav from '../components/TopNav'

interface AnalyticsEvent {
  id: string
  visitor_ip: string
  user_agent: string
  referrer: string
  device: string
  browser: string
  created_at: string
}

const AnalyticsPage = () => {
  const { code } = useParams<{ code: string }>()
  const [events, setEvents] = useState<AnalyticsEvent[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const fetchAnalytics = async () => {
    if (!code) return
    setLoading(true)
    setError('')
    try {
      const { data } = await api.get(`/api/analytics/${code}`)
      setEvents(data.analytics || [])
    } catch (err: any) {
      setError(err.response?.data?.error || 'Unable to fetch analytics')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchAnalytics()
  }, [code])

  const chartData = events.reduce((acc, event) => {
    const label = new Date(event.created_at).toLocaleDateString()
    const existing = acc.find((item) => item.date === label)
    if (existing) {
      existing.clicks += 1
    } else {
      acc.push({ date: label, clicks: 1 })
    }
    return acc
  }, [] as Array<{ date: string; clicks: number }>)

  return (
    <div className="min-h-screen px-4 py-8 sm:px-8">
      <TopNav />
      <div className="mt-8 grid gap-6 lg:grid-cols-[1fr_380px]">
        <div className="card p-8">
          <h2 className="text-2xl font-semibold text-white">Analytics for {code}</h2>
          <p className="mt-2 text-slate-400">Live view of visitors, browser distribution and referrer trends.</p>
          {error && <div className="mt-4 rounded-3xl border border-red-500/30 bg-red-500/10 p-4 text-sm text-red-200">{error}</div>}
          {loading ? (
            <div className="mt-8 text-slate-400">Loading analytics…</div>
          ) : (
            <div className="mt-8 space-y-8">
              <div className="h-[320px]">
                <ResponsiveContainer width="100%" height="100%">
                  <AreaChart data={chartData}>
                    <defs>
                      <linearGradient id="metric" x1="0" y1="0" x2="0" y2="1">
                        <stop offset="5%" stopColor="#22d3ee" stopOpacity={0.8} />
                        <stop offset="95%" stopColor="#22d3ee" stopOpacity={0} />
                      </linearGradient>
                    </defs>
                    <XAxis dataKey="date" tick={{ fill: '#94a3b8' }} />
                    <YAxis tick={{ fill: '#94a3b8' }} />
                    <Tooltip contentStyle={{ backgroundColor: '#0f172a', borderColor: '#334155' }} />
                    <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                    <Area type="monotone" dataKey="clicks" stroke="#22d3ee" fill="url(#metric)" />
                  </AreaChart>
                </ResponsiveContainer>
              </div>
              <div className="grid gap-4 sm:grid-cols-2">
                <div className="rounded-3xl border border-slate-800/70 bg-slate-950/80 p-5">
                  <p className="text-sm text-slate-400">Total events</p>
                  <p className="mt-3 text-3xl font-semibold text-white">{events.length}</p>
                </div>
                <div className="rounded-3xl border border-slate-800/70 bg-slate-950/80 p-5">
                  <p className="text-sm text-slate-400">Unique browsers</p>
                  <p className="mt-3 text-3xl font-semibold text-white">{new Set(events.map((event) => event.browser)).size}</p>
                </div>
              </div>
            </div>
          )}
        </div>
        <div className="card p-6">
          <h3 className="text-lg font-semibold text-white">Recent visitor events</h3>
          <div className="mt-5 space-y-4">
            {events.slice(0, 5).map((event) => (
              <div key={event.id} className="rounded-3xl border border-slate-800/70 bg-slate-950/80 p-4 text-sm text-slate-300">
                <p className="font-medium text-white">{event.browser} • {event.device}</p>
                <p className="mt-1 truncate text-slate-400">{event.referrer || 'Direct visit'}</p>
                <p className="mt-1 text-xs text-slate-500">{new Date(event.created_at).toLocaleString()}</p>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  )
}

export default AnalyticsPage
