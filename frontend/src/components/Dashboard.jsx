import { useState } from 'react'
import { api } from '../api/api'

export default function Dashboard({ user, onLogout, status, onRefresh }) {
  const [loading, setLoading] = useState(null)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')

  async function handleAction(action) {
    setLoading(action)
    setMessage('')
    setError('')
    try {
      const res = action === 'new' ? await api.newLaundry() : await api.markDone()
      setMessage(res.message)
      onRefresh()
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(null)
    }
  }

  const event = status?.active_event
  const confirmations = status?.confirmations || []
  const allUsers = status?.all_users || []
  const confirmedIds = new Set(confirmations.map(c => c.user_id))
  const iHaveConfirmed = user && confirmedIds.has(user.id)

  return (
    <div className="min-vh-100 bg-light">
      {/* Navbar */}
      <nav className="navbar navbar-dark bg-primary px-3">
        <span className="navbar-brand mb-0 h1">🧺 Wäsche-App</span>
        <div className="d-flex align-items-center gap-3">
          <span className="text-white small">Hallo, {user?.name}</span>
          <button className="btn btn-outline-light btn-sm" onClick={onLogout}>Abmelden</button>
        </div>
      </nav>

      <div className="container py-4" style={{ maxWidth: 520 }}>

        {/* Feedback */}
        {message && <div className="alert alert-success alert-dismissible" role="alert">
          {message}
          <button type="button" className="btn-close" onClick={() => setMessage('')} />
        </div>}
        {error && <div className="alert alert-danger alert-dismissible" role="alert">
          {error}
          <button type="button" className="btn-close" onClick={() => setError('')} />
        </div>}

        {/* Status Card */}
        <div className="card shadow-sm mb-4">
          <div className="card-body text-center py-4">
            {!event ? (
              <>
                <div className="display-1 mb-2">✅</div>
                <h2 className="h4 text-success">Alles weggeräumt!</h2>
                <p className="text-muted">Keine offene Wäsche vorhanden.</p>
              </>
            ) : status?.all_done ? (
              <>
                <div className="display-1 mb-2">🎉</div>
                <h2 className="h4 text-success">Alle haben weggeräumt!</h2>
                <p className="text-muted small">
                  Wäsche vom {new Date(event.created_at).toLocaleString('de-DE')} – gemeldet von {event.reporter_name}
                </p>
              </>
            ) : (
              <>
                <div className="display-1 mb-2">🧺</div>
                <h2 className="h4 text-warning">Neue Wäsche da!</h2>
                <p className="text-muted small">
                  Gemeldet von <strong>{event.reporter_name}</strong> am{' '}
                  {new Date(event.created_at).toLocaleString('de-DE')}
                </p>
                <div className="progress mt-2" style={{ height: 8 }}>
                  <div
                    className="progress-bar bg-success"
                    style={{ width: `${(status.confirmed_count / status.total_users) * 100}%` }}
                  />
                </div>
                <p className="text-muted small mt-1">
                  {status.confirmed_count} von {status.total_users} haben weggeräumt
                </p>
              </>
            )}
          </div>
        </div>

        {/* Action Buttons */}
        <div className="d-grid gap-3 mb-4">
          <button
            className="btn btn-warning btn-lg py-3 fw-bold"
            onClick={() => handleAction('new')}
            disabled={loading !== null}
          >
            {loading === 'new' ? (
              <span className="spinner-border spinner-border-sm me-2" />
            ) : '🧺 '}
            Neue Wäsche melden
          </button>

          {event && !iHaveConfirmed && (
            <button
              className="btn btn-success btn-lg py-3 fw-bold"
              onClick={() => handleAction('done')}
              disabled={loading !== null}
            >
              {loading === 'done' ? (
                <span className="spinner-border spinner-border-sm me-2" />
              ) : '✅ '}
              Ich hab weggeräumt!
            </button>
          )}
          {event && iHaveConfirmed && (
            <button className="btn btn-outline-success btn-lg py-3 fw-bold" disabled>
              ✅ Du hast bereits weggeräumt
            </button>
          )}
        </div>

        {/* Personen-Status */}
        {event && (
          <div className="card shadow-sm">
            <div className="card-header bg-white fw-bold">Status aller Personen</div>
            <ul className="list-group list-group-flush">
              {allUsers.map(u => {
                const done = confirmedIds.has(u.id)
                return (
                  <li key={u.id} className="list-group-item d-flex justify-content-between align-items-center">
                    <span>{u.name}</span>
                    <span className={`badge ${done ? 'bg-success' : 'bg-warning text-dark'}`}>
                      {done ? '✅ Weggeräumt' : '⏳ Ausstehend'}
                    </span>
                  </li>
                )
              })}
            </ul>
          </div>
        )}

        {/* Public Status hint */}
        <p className="text-center text-muted small mt-4">
          Die Übersicht ist auch <a href="/api/status" target="_blank">ohne Anmeldung</a> (API) verfügbar.
        </p>
      </div>
    </div>
  )
}
