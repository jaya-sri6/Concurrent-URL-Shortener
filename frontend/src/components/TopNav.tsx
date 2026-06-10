import { Link, useNavigate } from 'react-router-dom'

const TopNav = () => {
  const navigate = useNavigate()
  const logout = () => {
    localStorage.removeItem('auth_token')
    navigate('/login')
  }

  return (
    <div className="flex items-center justify-between gap-4 rounded-3xl border border-slate-800/70 bg-slate-900/70 p-5 shadow-glass">
      <div>
        <Link to="/dashboard" className="text-xl font-semibold text-cyan-300">URL Shortener</Link>
      </div>
      <div className="flex items-center gap-3">
        <Link to="/analytics/overview" className="text-sm text-slate-300 hover:text-white">Analytics</Link>
        <button onClick={logout} className="rounded-full bg-cyan-500 px-4 py-2 text-sm font-semibold text-slate-950 transition hover:bg-cyan-400">Logout</button>
      </div>
    </div>
  )
}

export default TopNav
