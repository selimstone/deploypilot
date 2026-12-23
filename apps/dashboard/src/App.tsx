/// <reference types="vite/client" />

import { useEffect, useMemo, useState } from 'react'
import { Activity, ArrowUpRight, Box, CircleHelp, Clock3, Github, LayoutDashboard, Plus, RefreshCw, Rocket, Server, Settings2, ShieldCheck, Trash2, X } from 'lucide-react'

const API = import.meta.env.VITE_API_URL || 'http://localhost:8080'

type Project = { id: string; name: string; repository_url: string; default_branch: string; created_at: string }
type Deployment = { id: string; project_id: string; commit_sha: string; branch: string; status: string; created_at: string }
type ApiResponse<T> = { data: T }

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${API}${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  })
  if (!response.ok) {
    const body = await response.json().catch(() => null)
    throw new Error(body?.error?.message || `Request failed (${response.status})`)
  }
  if (response.status === 204) return undefined as T
  return response.json()
}

function shortSha(sha: string) { return sha.slice(0, 7) }
function timeAgo(value: string) {
  const minutes = Math.max(1, Math.floor((Date.now() - new Date(value).getTime()) / 60000))
  if (minutes < 60) return `${minutes}m ago`
  if (minutes < 1440) return `${Math.floor(minutes / 60)}h ago`
  return `${Math.floor(minutes / 1440)}d ago`
}

export default function App() {
  const [projects, setProjects] = useState<Project[]>([])
  const [deployments, setDeployments] = useState<Deployment[]>([])
  const [active, setActive] = useState('Overview')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [showCreate, setShowCreate] = useState(false)
  const [name, setName] = useState('')
  const [repo, setRepo] = useState('')
  const [branch, setBranch] = useState('main')
  const [creating, setCreating] = useState(false)

  async function refresh() {
    setError('')
    try {
      const result = await request<ApiResponse<Project[]>>('/api/v1/projects')
      setProjects(result.data)
      const all = await Promise.all(result.data.map(async p => {
        const response = await request<ApiResponse<Deployment[]>>(`/api/v1/projects/${p.id}/deployments`)
        return response.data
      }))
      setDeployments(all.flat())
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not connect to Control Plane')
    } finally { setLoading(false) }
  }

  useEffect(() => { void refresh() }, [])
  const healthy = deployments.filter(d => d.status === 'healthy').length
  const failed = deployments.filter(d => d.status === 'failed').length
  const recent = useMemo(() => [...deployments].sort((a,b) => +new Date(b.created_at) - +new Date(a.created_at)).slice(0, 6), [deployments])

  async function createProject(event: React.FormEvent) {
    event.preventDefault()
    setCreating(true); setError('')
    try {
      await request('/api/v1/projects', { method: 'POST', body: JSON.stringify({ name, repository_url: repo, default_branch: branch }) })
      setName(''); setRepo(''); setBranch('main'); setShowCreate(false)
      await refresh()
    } catch (e) { setError(e instanceof Error ? e.message : 'Could not create project') }
    finally { setCreating(false) }
  }

  async function deleteProject(project: Project) {
    if (!window.confirm(`Delete ${project.name} and its deployment history?`)) return
    try { await request(`/api/v1/projects/${project.id}`, { method: 'DELETE' }); await refresh() }
    catch (e) { setError(e instanceof Error ? e.message : 'Could not delete project') }
  }

  return <div className="shell">
    <aside className="sidebar">
      <div className="brand"><div className="brand-mark"><Rocket size={19}/></div><span>deploy<span className="brand-light">pilot</span></span><span className="version">0.1</span></div>
      <div className="workspace"><div className="workspace-icon">S</div><div><strong>Self-hosted</strong><small>Personal workspace</small></div><Settings2 size={15}/></div>
      <div className="nav-label">WORKSPACE</div>
      {[
        { name: 'Overview', icon: LayoutDashboard },
        { name: 'Projects', icon: Box },
        { name: 'Deployments', icon: Activity },
        { name: 'Servers', icon: Server },
      ].map(item => <button key={item.name} className={`nav-item ${active === item.name ? 'selected' : ''}`} onClick={() => setActive(item.name)}><item.icon size={17}/>{item.name}{item.name === 'Projects' && <span className="nav-count">{projects.length}</span>}</button>)}
      <div className="sidebar-bottom"><div className="connection"><span className="pulse"/>Control Plane <span className="online">ONLINE</span></div><div className="profile"><div className="avatar">DP</div><div><strong>DeployPilot</strong><small>Community Edition</small></div><CircleHelp size={17}/></div></div>
    </aside>

    <main className="main">
      <header className="topbar"><div className="crumb">Workspace <span>/</span> <strong>{active}</strong></div><div className="top-actions"><span className="env"><i/> LOCAL ENVIRONMENT</span><button className="icon-btn" onClick={() => void refresh()} title="Refresh"><RefreshCw size={16}/></button><a className="github-link" href="https://github.com/selimstone/deploypilot" target="_blank" rel="noreferrer"><Github size={16}/> GitHub <ArrowUpRight size={13}/></a></div></header>

      <div className="content">
        <div className="page-heading"><div><div className="eyebrow">DEPLOYMENT CONTROL PLANE</div><h1>{active === 'Overview' ? 'Overview' : active}</h1><p>Monitor your projects and deployment activity from one place.</p></div><button className="primary" onClick={() => setShowCreate(true)}><Plus size={16}/> New project</button></div>
        {error && <div className="alert"><strong>Connection / API error:</strong> {error} <button onClick={() => setError('')}><X size={14}/></button></div>}
        {active === 'Servers' ? <div className="empty-panel"><div className="empty-icon"><Server/></div><h2>Server agents are coming next</h2><p>Register and manage your VPS agents in a future release.</p><span className="tag">PLANNED</span></div> :
        active === 'Projects' ? <section className="panel"><div className="panel-head"><div><h2>Projects</h2><p>Repositories connected to this workspace</p></div><span className="subtle-count">{projects.length} total</span></div><ProjectTable projects={projects} onDelete={deleteProject} loading={loading}/></section> :
        active === 'Deployments' ? <section className="panel"><div className="panel-head"><div><h2>Deployment activity</h2><p>Recent deployment records across your projects</p></div></div><DeploymentTable deployments={recent} projects={projects}/></section> :
        <>
          <div className="metrics">
            <Metric icon={<Box/>} label="Total projects" value={projects.length.toString()} hint="Connected repositories"/>
            <Metric icon={<Rocket/>} label="Deployments" value={deployments.length.toString()} hint="Recorded deployments"/>
            <Metric icon={<ShieldCheck/>} label="Healthy" value={healthy.toString()} hint="Healthy status records" tone="green"/>
            <Metric icon={<Activity/>} label="Failed" value={failed.toString()} hint="Failed status records" tone="red"/>
          </div>
          <div className="dashboard-grid">
            <section className="panel project-panel"><div className="panel-head"><div><h2>Your projects</h2><p>Manage your connected repositories</p></div><button className="text-button" onClick={() => setActive('Projects')}>View all <ArrowUpRight size={14}/></button></div><ProjectTable projects={projects.slice(0,5)} onDelete={deleteProject} loading={loading}/></section>
            <section className="panel activity-panel"><div className="panel-head"><div><h2>Recent activity</h2><p>Latest deployment records</p></div><Clock3 size={16} className="muted-icon"/></div><DeploymentTable deployments={recent.slice(0,5)} projects={projects}/></section>
          </div>
          <section className="callout"><div className="callout-icon"><Rocket size={19}/></div><div><strong>Build, ship, and stay in control.</strong><p>DeployPilot v0.1 gives you a central place to register projects and track deployment lifecycle records. VPS agents and automated builds are on the roadmap.</p></div><span className="tag">V0.1 FOUNDATION</span></section>
        </>}
        <footer>DEPLOYPILOT <span>·</span> SELF-HOSTED DEPLOYMENT PLATFORM <span>·</span> V0.1.0</footer>
      </div>
    </main>

    {showCreate && <div className="modal-backdrop" onMouseDown={e => { if (e.target === e.currentTarget) setShowCreate(false) }}><form className="modal" onSubmit={createProject}><div className="modal-head"><div><div className="eyebrow">NEW RESOURCE</div><h2>Create project</h2></div><button type="button" className="icon-btn" onClick={() => setShowCreate(false)}><X size={17}/></button></div><label>Project name<input autoFocus value={name} onChange={e => setName(e.target.value)} placeholder="e.g. storefront" required maxLength={120}/></label><label>GitHub repository URL<input type="url" value={repo} onChange={e => setRepo(e.target.value)} placeholder="https://github.com/owner/repository" required/></label><label>Default branch<input value={branch} onChange={e => setBranch(e.target.value)} placeholder="main" maxLength={120}/></label><div className="modal-note"><Github size={15}/> v0.1 stores the repository reference. OAuth and webhook automation are planned.</div><div className="modal-actions"><button type="button" className="secondary" onClick={() => setShowCreate(false)}>Cancel</button><button className="primary" disabled={creating}>{creating ? 'Creating…' : 'Create project'}</button></div></form></div>}
  </div>
}

function Metric({ icon, label, value, hint, tone = '' }: { icon: React.ReactNode; label: string; value: string; hint: string; tone?: string }) {
  return <div className="metric"><div className={`metric-icon ${tone}`}>{icon}</div><div className="metric-label">{label}</div><div className="metric-value">{value}</div><div className="metric-hint">{hint}</div></div>
}

function ProjectTable({ projects, onDelete, loading }: { projects: Project[]; onDelete: (p: Project) => void; loading: boolean }) {
  if (loading) return <div className="table-empty">Loading projects…</div>
  if (!projects.length) return <div className="table-empty"><div className="empty-icon small"><Box/></div><strong>No projects yet</strong><span>Create your first project to get started.</span></div>
  return <div className="table-wrap"><table><thead><tr><th>PROJECT</th><th>DEFAULT BRANCH</th><th>ADDED</th><th/></tr></thead><tbody>{projects.map(p => <tr key={p.id}><td><div className="project-cell"><div className="repo-icon"><Github size={15}/></div><div><strong>{p.name}</strong><a href={p.repository_url} target="_blank" rel="noreferrer">{p.repository_url.replace('https://github.com/', '')}</a></div></div></td><td><span className="branch">{p.default_branch}</span></td><td className="muted-cell">{new Date(p.created_at).toLocaleDateString()}</td><td><button className="row-action" title="Delete project" onClick={() => onDelete(p)}><Trash2 size={15}/></button></td></tr>)}</tbody></table></div>
}

function DeploymentTable({ deployments, projects }: { deployments: Deployment[]; projects: Project[] }) {
  if (!deployments.length) return <div className="table-empty compact"><div className="empty-icon small"><Activity/></div><strong>No deployment activity</strong><span>Deployment records will appear here.</span></div>
  return <div className="table-wrap"><table><thead><tr><th>PROJECT / COMMIT</th><th>STATUS</th><th>CREATED</th></tr></thead><tbody>{deployments.map(d => <tr key={d.id}><td><div className="deployment-cell"><strong>{projects.find(p => p.id === d.project_id)?.name || 'Project'}</strong><code>{shortSha(d.commit_sha)} · {d.branch}</code></div></td><td><span className={`status status-${d.status}`}>{d.status.replace('_', ' ')}</span></td><td className="muted-cell">{timeAgo(d.created_at)}</td></tr>)}</tbody></table></div>
}
