import { Link } from 'react-router-dom'

const NotFoundPage = () => (
  <div className="grid min-h-screen place-items-center px-6 py-12">
    <div className="card max-w-xl p-14 text-center">
      <p className="text-sm uppercase tracking-[0.3em] text-cyan-300">404</p>
      <h1 className="mt-4 text-5xl font-semibold text-white">Page not found</h1>
      <p className="mt-4 text-slate-400">The page you are looking for does not exist or has moved.</p>
      <Link to="/" className="mt-8 inline-flex rounded-3xl bg-cyan-500 px-6 py-3 font-semibold text-slate-950 transition hover:bg-cyan-400">Go back home</Link>
    </div>
  </div>
)

export default NotFoundPage
