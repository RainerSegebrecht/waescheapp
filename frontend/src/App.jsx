import { useState, useEffect, useCallback } from 'react'
import AuthForm from './components/AuthForm'
import Dashboard from './components/Dashboard'
import { api } from './api/api'

function parseUser() {
  const token = localStorage.getItem('token')
  if (!token) return null
  try {
    const payload = JSON.parse(atob(token.split('.')[1]))
    if (payload.exp * 1000 < Date.now()) { localStorage.removeItem('token'); return null }
    return { id: payload.user_id, name: payload.name, email: payload.email }
  } catch {
    return null
  }
}

export default function App() {
  const [user, setUser] = useState(parseUser)
  const [status, setStatus] = useState(null)

  const fetchStatus = useCallback(async () => {
    try {
      const s = await api.getStatus()
      setStatus(s)
    } catch {/* ignore */}
  }, [])

  useEffect(() => {
    fetchStatus()
    const id = setInterval(fetchStatus, 30000)
    return () => clearInterval(id)
  }, [fetchStatus])

  function handleLogin(u) {
    setUser(u)
    fetchStatus()
  }

  function handleLogout() {
    localStorage.removeItem('token')
    setUser(null)
  }

  if (!user) return <AuthForm onLogin={handleLogin} />
  return <Dashboard user={user} onLogout={handleLogout} status={status} onRefresh={fetchStatus} />
}
