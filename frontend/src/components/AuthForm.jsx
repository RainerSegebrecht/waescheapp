import { useState } from 'react'
import { api } from '../api/api'

export default function AuthForm({ onLogin }) {
  const [mode, setMode] = useState('login') // 'login' | 'register'
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  async function handleSubmit(e) {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      let data
      if (mode === 'login') {
        data = await api.login(email, password)
      } else {
        data = await api.register(name, email, password)
      }
      localStorage.setItem('token', data.token)
      onLogin(data.user)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-vh-100 d-flex align-items-center justify-content-center bg-light">
      <div className="card shadow" style={{ width: '100%', maxWidth: 400 }}>
        <div className="card-body p-4">
          <h1 className="card-title text-center mb-1 fs-3">🧺 Wäsche-App</h1>
          <p className="text-center text-muted mb-4 small">Haushalt organisiert</p>

          <ul className="nav nav-pills nav-fill mb-4">
            <li className="nav-item">
              <button className={`nav-link ${mode === 'login' ? 'active' : ''}`} onClick={() => setMode('login')}>
                Anmelden
              </button>
            </li>
            <li className="nav-item">
              <button className={`nav-link ${mode === 'register' ? 'active' : ''}`} onClick={() => setMode('register')}>
                Registrieren
              </button>
            </li>
          </ul>

          {error && <div className="alert alert-danger py-2">{error}</div>}

          <form onSubmit={handleSubmit}>
            {mode === 'register' && (
              <div className="mb-3">
                <label className="form-label">Name</label>
                <input className="form-control form-control-lg" type="text" value={name}
                  onChange={e => setName(e.target.value)} placeholder="Dein Name" required />
              </div>
            )}
            <div className="mb-3">
              <label className="form-label">E-Mail</label>
              <input className="form-control form-control-lg" type="email" value={email}
                onChange={e => setEmail(e.target.value)} placeholder="name@beispiel.de" required />
            </div>
            <div className="mb-4">
              <label className="form-label">Passwort</label>
              <input className="form-control form-control-lg" type="password" value={password}
                onChange={e => setPassword(e.target.value)} placeholder="Passwort" required />
            </div>
            <button className="btn btn-primary btn-lg w-100" type="submit" disabled={loading}>
              {loading ? 'Bitte warten…' : mode === 'login' ? 'Anmelden' : 'Registrieren'}
            </button>
          </form>
        </div>
      </div>
    </div>
  )
}
