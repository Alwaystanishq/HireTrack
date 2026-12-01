import { useEffect, useState } from 'react'
import { request } from './api'

const stages = [
  { id: 'applied', label: 'Applied', hint: 'Sent and waiting', number: '01' },
  { id: 'interview', label: 'Interview', hint: 'In conversation', number: '02' },
  { id: 'offer', label: 'Offer', hint: 'Decision time', number: '03' },
  { id: 'rejected', label: 'Closed', hint: 'Not moving forward', number: '04' },
]

const getSession = () => ({
  token: localStorage.getItem('hiretrack.token') || '',
  email: localStorage.getItem('hiretrack.email') || '',
})

export default function App() {
  const [session, setSession] = useState(getSession)
  const [applications, setApplications] = useState([])
  const [loading, setLoading] = useState(Boolean(session.token))
  const [notice, setNotice] = useState('')
  const [showForm, setShowForm] = useState(false)
  const [editingApplication, setEditingApplication] = useState(null)
  const [draggedId, setDraggedId] = useState('')

  useEffect(() => {
    if (session.token) loadApplications()
  }, [session.token])

  async function loadApplications() {
    setLoading(true)
    try {
      setApplications(await request('/applications', {}, session.token))
    } catch (error) {
      setNotice(error.message)
      if (error.message === 'invalid token') signOut()
    } finally {
      setLoading(false)
    }
  }

  function saveSession(token, email) {
    localStorage.setItem('hiretrack.token', token)
    localStorage.setItem('hiretrack.email', email)
    setSession({ token, email })
  }

  function signOut() {
    localStorage.removeItem('hiretrack.token')
    localStorage.removeItem('hiretrack.email')
    setApplications([])
    setSession({ token: '', email: '' })
  }

  async function addApplication(values) {
    const application = await request('/applications', { method: 'POST', body: JSON.stringify(values) }, session.token)
    setApplications((current) => [application, ...current])
    setShowForm(false)
    setNotice('Application added to your board.')
  }

  async function updateApplication(id, values) {
    const application = await request(`/applications/${id}`, { method: 'PUT', body: JSON.stringify(values) }, session.token)
    setApplications((current) => current.map((item) => item.id === id ? { ...item, ...application } : item))
    setEditingApplication(null)
    setNotice('Application updated.')
  }

  async function moveApplication(id, status) {
    await request(`/applications/${id}/status`, { method: 'PATCH', body: JSON.stringify({ status }) }, session.token)
    setApplications((current) => current.map((item) => item.id === id ? { ...item, status } : item))
  }

  if (!session.token) return <AuthScreen onAuthenticated={saveSession} />

  const activeCount = applications.filter((item) => item.status !== 'rejected' && item.status !== 'withdrawn').length
  return <main className="app-shell">
    <aside className="sidebar">
      <a className="brand" href="#top"><span>H</span><span className="brand-word">HireTrack</span></a>
      <div className="identity"><p>Your workspace</p><strong>{session.email}</strong></div>
      <div className="side-stat"><span>{String(activeCount).padStart(2, '0')}</span><p>active applications<br />in motion</p></div>
      <button className="text-button signout" onClick={signOut}>Sign out</button>
    </aside>
    <section className="workspace" id="top">
      <header className="workspace-header">
        <div><p className="date-line"><span className="live-dot" aria-hidden="true"></span> Pipeline overview <span>·</span> {activeCount} active</p><h1>Your search,<br /><em>in focus.</em></h1></div>
        <button className="primary-button" onClick={() => setShowForm(true)}>+ Add application</button>
      </header>
      {notice ? <div className="notice" role="status">{notice}<button onClick={() => setNotice('')} aria-label="Dismiss message">×</button></div> : null}
      {showForm ? <ApplicationForm key={editingApplication?.id || 'new'} application={editingApplication} onCancel={() => { setShowForm(false); setEditingApplication(null) }} onSave={editingApplication ? (values) => updateApplication(editingApplication.id, values) : addApplication} /> : null}
      <section className="board" aria-label="Job applications by status">
        {stages.map((stage) => <Stage key={stage.id} stage={stage} items={applications.filter((item) => item.status === stage.id)} onMove={moveApplication} onEdit={(application) => { setEditingApplication(application); setShowForm(true) }} loading={loading} draggedId={draggedId} onDragStart={setDraggedId} onDragEnd={() => setDraggedId('')} />)}
      </section>
    </section>
  </main>
}

function AuthScreen({ onAuthenticated }) {
  const [mode, setMode] = useState('login')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [passwordVisible, setPasswordVisible] = useState(false)
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)
  const isLogin = mode === 'login'

  async function submit(event) {
    event.preventDefault()
    setSaving(true)
    setError('')
    try {
      const data = await request(`/auth/${isLogin ? 'login' : 'signup'}`, { method: 'POST', body: JSON.stringify({ email, password }) })
      onAuthenticated(data.token, email)
    } catch (requestError) {
      setError(requestError.message)
    } finally {
      setSaving(false)
    }
  }

  return <main className="auth-layout">
    <section className="auth-intro"><a className="brand" href="#top"><span>H</span> HireTrack</a><div><p><span className="live-dot" aria-hidden="true"></span> A calmer way to job hunt</p><h1>Every next step,<br />in one place.</h1><p className="intro-copy">Track applications, protect your momentum, and know exactly where to follow up.</p></div><div className="intro-mark" aria-hidden="true"><i></i><i></i><i></i></div></section>
    <section className="auth-panel"><form className="auth-form" onSubmit={submit}><p className="form-kicker">{isLogin ? 'Welcome back' : 'Start tracking'}</p><h2>{isLogin ? 'Pick up where you left off.' : 'Your next role starts here.'}</h2><label>Email<input type="email" value={email} onChange={(event) => setEmail(event.target.value)} required autoComplete="email" /></label><label>Password<span className="password-field"><input type={passwordVisible ? 'text' : 'password'} value={password} onChange={(event) => setPassword(event.target.value)} required minLength="8" autoComplete={isLogin ? 'current-password' : 'new-password'} /><button type="button" onClick={() => setPasswordVisible((visible) => !visible)} aria-label={passwordVisible ? 'Hide password' : 'Show password'}>{passwordVisible ? 'Hide' : 'Show'}</button></span></label>{error ? <p className="form-error">{error}</p> : null}<button className="primary-button wide" disabled={saving}>{saving ? 'Working…' : isLogin ? 'Log in' : 'Create account'}</button><p className="switch-copy">{isLogin ? 'New to HireTrack?' : 'Already have an account?'} <button type="button" onClick={() => { setMode(isLogin ? 'signup' : 'login'); setError('') }}>{isLogin ? 'Create one' : 'Log in'}</button></p></form></section>
  </main>
}

function ApplicationForm({ application, onCancel, onSave }) {
  const [company, setCompany] = useState(application?.company || '')
  const [position, setPosition] = useState(application?.position || '')
  const [status, setStatus] = useState(application?.status || 'applied')
  const [applicationDate, setApplicationDate] = useState(application?.applicationDate || '')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)
  async function submit(event) { event.preventDefault(); setSaving(true); setError(''); try { await onSave({ company, position, status, applicationDate }) } catch (requestError) { setError(requestError.message); setSaving(false) } }
  return <form className="application-form" onSubmit={submit}><div><p className="form-kicker">{application ? 'Edit application' : 'New application'}</p><h2>{application ? 'Keep the details current.' : 'Add a role before it slips away.'}</h2></div><label>Company<input value={company} onChange={(event) => setCompany(event.target.value)} required placeholder="Example: Linear" /></label><label>Role<input value={position} onChange={(event) => setPosition(event.target.value)} required placeholder="Example: Product designer" /></label><label>Date applied<input type="date" value={applicationDate} onChange={(event) => setApplicationDate(event.target.value)} required /></label><label>Status<select value={status} onChange={(event) => setStatus(event.target.value)}>{stages.slice(0, 3).map((stage) => <option key={stage.id} value={stage.id}>{stage.label}</option>)}</select></label>{error ? <p className="form-error">{error}</p> : null}<div className="form-actions"><button type="button" className="text-button" onClick={onCancel}>Cancel</button><button className="primary-button" disabled={saving}>{saving ? 'Saving…' : application ? 'Save changes' : 'Save application'}</button></div></form>
}

function Stage({ stage, items, onMove, onEdit, loading, draggedId, onDragStart, onDragEnd }) {
  async function drop(event) {
    event.preventDefault()
    const id = event.dataTransfer.getData('text/plain') || draggedId
    onDragEnd()
    if (id && !items.some((item) => item.id === id)) await onMove(id, stage.id)
  }

  return <section className={`stage stage-${stage.id}`}><header><span className="stage-number">{stage.number}</span><div><h2>{stage.label}<span>{items.length}</span></h2><p>{stage.hint}</p></div></header><div className={`stage-items${draggedId ? ' is-drop-target' : ''}`} onDragOver={(event) => event.preventDefault()} onDrop={drop}>{items.map((item) => <ApplicationCard key={item.id} item={item} onMove={onMove} onEdit={onEdit} onDragStart={onDragStart} onDragEnd={onDragEnd} />)}{!loading && items.length === 0 ? <p className="empty-stage">Your next opportunity<br />will appear here.</p> : null}</div></section>
}

function ApplicationCard({ item, onMove, onEdit, onDragStart, onDragEnd }) {
  const [saving, setSaving] = useState(false)
  async function changeStatus(event) { setSaving(true); try { await onMove(item.id, event.target.value) } finally { setSaving(false) } }
  function startDrag(event) { event.dataTransfer.setData('text/plain', item.id); event.dataTransfer.effectAllowed = 'move'; onDragStart(item.id) }
  return <article className="application-card" draggable={!saving} onDragStart={startDrag} onDragEnd={onDragEnd}><div className="card-topline"><p className="company-name">{item.company}</p><button type="button" className="edit-button" onClick={() => onEdit(item)}>Edit</button></div><h3>{item.position}</h3><p className="application-date">Applied {item.applicationDate || 'date not set'}</p><label className="move-label">Stage<select value={item.status} onChange={changeStatus} disabled={saving} aria-label={`Move ${item.position} at ${item.company} to another stage`}>{stages.map((stage) => <option key={stage.id} value={stage.id}>{stage.label}</option>)}<option value="withdrawn">Withdrawn</option></select></label></article>
}
