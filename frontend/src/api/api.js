const BASE = import.meta.env.VITE_API_URL || ''

function headers() {
  const token = localStorage.getItem('token')
  return {
    'Content-Type': 'application/json',
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
  }
}

async function request(method, path, body) {
  const res = await fetch(BASE + path, {
    method,
    headers: headers(),
    body: body ? JSON.stringify(body) : undefined,
  })
  const data = await res.json()
  if (!res.ok) throw new Error(data.error || 'Unbekannter Fehler')
  return data
}

export const api = {
  getStatus: () => request('GET', '/api/status'),
  register: (name, email, password) => request('POST', '/api/auth/register', { name, email, password }),
  login: (email, password) => request('POST', '/api/auth/login', { email, password }),
  newLaundry: () => request('POST', '/api/laundry/new'),
  markDone: () => request('POST', '/api/laundry/done'),
}
