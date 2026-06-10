import { Link } from 'react-router-dom'

const LandingPage = () => {
  return (
    <div className="grid min-h-screen place-items-center px-6 py-12">
      <div className="max-w-4xl space-y-10 rounded-[2rem] border border-slate-800/70 bg-slate-900/80 p-10 shadow-glass backdrop-blur-xl">
        <div className="space-y-4">
          <h1 className="text-5xl font-semibold text-white">Concurrent URL Shortener</h1>
          <p className="max-w-2xl text-lg text-slate-300">Build and manage short links with fast redirects, analytics, custom aliases, and modern dashboard controls.</p>
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <Link to="/login" className="rounded-3xl bg-cyan-500 px-6 py-4 text-center text-sm font-semibold uppercase tracking-[0.2em] text-slate-950 transition hover:bg-cyan-400">Login</Link>
          <Link to="/register" className="rounded-3xl border border-slate-700 px-6 py-4 text-center text-sm font-semibold uppercase tracking-[0.2em] text-slate-100 transition hover:border-cyan-400">Create account</Link>
        </div>
      </div>
    </div>
  )
}

export default LandingPage
