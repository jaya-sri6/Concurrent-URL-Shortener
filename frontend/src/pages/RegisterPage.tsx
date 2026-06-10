import { useState, type FormEvent } from 'react'
import { useNavigate, Link } from 'react-router-dom'
import api from '../api/api'

const RegisterPage = () => {
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    try {
      await api.post('/api/auth/register', { email, password })
      navigate('/login')
    } catch (err: any) {
      setError(err.response?.data?.error || 'Could not register')
    }
  }

  return (
    <div className="grid min-h-screen place-items-center px-6 py-12">
      <div className="w-full max-w-md rounded-[2rem] border border-slate-800/80 bg-slate-900/90 p-10 shadow-glass">
        <h2 className="text-3xl font-semibold text-white">Create account</h2>
        <p className="mt-2 text-slate-400">Create an account and start shortening links in seconds.</p>
        <form onSubmit={submit} className="mt-8 space-y-6">
          <div>
            <label className="mb-2 block text-sm text-slate-300">Email</label>
            <input value={email} onChange={(e) => setEmail(e.target.value)} type="email" className="w-full rounded-3xl border border-slate-700 bg-slate-950 px-4 py-3 text-slate-100 outline-none focus:border-cyan-400" />
          </div>
          <div>
            <label className="mb-2 block text-sm text-slate-300">Password</label>
            <input value={password} onChange={(e) => setPassword(e.target.value)} type="password" className="w-full rounded-3xl border border-slate-700 bg-slate-950 px-4 py-3 text-slate-100 outline-none focus:border-cyan-400" />
          </div>
          {error && <p className="text-sm text-red-400">{error}</p>}
          <button type="submit" className="w-full rounded-3xl bg-cyan-500 px-4 py-3 font-semibold text-slate-950 transition hover:bg-cyan-400">Sign up</button>
        </form>
        <p className="mt-4 text-center text-sm text-slate-400">Already registered? <Link to="/login" className="text-cyan-300">Login</Link></p>
      </div>
    </div>
  )
}

export default RegisterPage
