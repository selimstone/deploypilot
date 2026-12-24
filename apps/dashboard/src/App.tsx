
/// <reference types="vite/client" />

import { useEffect, useMemo, useState } from 'react'
import {
  Activity,
  ArrowUpRight,
  Box,
  Clock3,
  Github,
  LayoutDashboard,
  Plus,
  Pencil,
  RefreshCw,
  Rocket,
  Search,
  Server,
  Settings2,
  ShieldCheck,
  Trash2,
  X,
  AlertCircle,
  GitBranch,
  GitCommit,
  Filter,
  Eye,
  Copy,
  Check,
  ExternalLink,
} from 'lucide-react'

import DeveloperCenter from './DeveloperCenter'

const API = import.meta.env.VITE_API_URL || 'http://localhost:8080'

type Project = {
  id: string
  name: string
  repository_url: string
  default_branch: string
  container_port: number
  host_port: number
  health_check_path: string
  created_at: string
}

type Deployment = {
  id: string
  project_id: string
  commit_sha: string
  branch: string
  image_ref?: string
  container_name?: string
  public_url?: string
  error?: string
  status: string
  created_at: string
  updated_at?: string
  finished_at?: string
  rollback_of?: string
}

type Agent = {
  id: string
  name: string
  hostname?: string
  status: 'active' | 'revoked' | string
  created_at: string
  last_seen_at?: string
  revoked_at?: string
}

type AgentRegistration = {
  id: string
  name: string
  hostname?: string
  token: string
  created_at: string
}

type GitHubInstallation = {
  id: number
  target_type: string
  repository_selection: string
  account: { login: string; type: string }
}

type GitHubRepository = {
  id: number
  name: string
  full_name: string
  private: boolean
  html_url: string
  default_branch: string
}

type DeploymentLog = {
  id: number
  level: string
  message: string
  created_at: string
}

type ApiResponse<T> = { data: T }

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const adminKey = typeof window !== 'undefined'
    ? window.sessionStorage.getItem('deploypilot.adminKey') || ''
    : ''
  const registrationSecret = typeof window !== 'undefined'
    ? window.sessionStorage.getItem('deploypilot.registrationSecret') || ''
    : ''
  const needsRegistrationSecret = path === '/api/v1/agents/register'
  const response = await fetch(`${API}${path}`, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(adminKey ? { Authorization: `Bearer ${adminKey}` } : {}),
      ...(needsRegistrationSecret && registrationSecret ? { 'X-Registration-Secret': registrationSecret } : {}),
      ...init?.headers,
    },
  })

  if (!response.ok) {
    const body = await response.json().catch(() => null)
    throw new Error(body?.error?.message || `Request failed (${response.status})`)
  }

  if (response.status === 204) return undefined as T
  return response.json()
}

function shortSha(sha: string) {
  return sha ? sha.slice(0, 7) : 'N/A'
}

function timeAgo(value: string) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return 'Unknown'

  const minutes = Math.max(0, Math.floor((Date.now() - date.getTime()) / 60000))

  if (minutes < 1) return 'Just now'
  if (minutes < 60) return `${minutes}m ago`
  if (minutes < 1440) return `${Math.floor(minutes / 60)}h ago`
  return `${Math.floor(minutes / 1440)}d ago`
}

function formatDate(value?: string) {
  if (!value) return 'Not available'

  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return 'Not available'

  return date.toLocaleString(undefined, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function statusLabel(status: string) {
  return status.replaceAll('_', ' ')
}

export default function App() {
  const [projects, setProjects] = useState<Project[]>([])
  const [deployments, setDeployments] = useState<Deployment[]>([])
  const [active, setActive] = useState(() => typeof window !== 'undefined' && window.location.hash === '#developer-center' ? 'Developer Center' : 'Overview')

  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [error, setError] = useState('')

  const [showCreate, setShowCreate] = useState(false)
  const [name, setName] = useState('')
  const [repo, setRepo] = useState('')
  const [branch, setBranch] = useState('main')
  const [containerPort, setContainerPort] = useState('3000')
  const [hostPort, setHostPort] = useState('0')
  const [healthCheckPath, setHealthCheckPath] = useState('/')
  const [creating, setCreating] = useState(false)
  const [editingProject, setEditingProject] = useState<Project | null>(null)
  const [editContainerPort, setEditContainerPort] = useState('3000')
  const [editHostPort, setEditHostPort] = useState('0')
  const [editHealthCheckPath, setEditHealthCheckPath] = useState('/')
  const [savingProjectSettings, setSavingProjectSettings] = useState(false)

  const [showGitHubImport, setShowGitHubImport] = useState(false)
  const [githubInstallations, setGitHubInstallations] = useState<GitHubInstallation[]>([])
  const [selectedInstallationId, setSelectedInstallationId] = useState('')
  const [githubRepositories, setGitHubRepositories] = useState<GitHubRepository[]>([])
  const [selectedGitHubRepository, setSelectedGitHubRepository] = useState('')
  const [importBranch, setImportBranch] = useState('main')
  const [loadingInstallations, setLoadingInstallations] = useState(false)
  const [loadingGitHubRepositories, setLoadingGitHubRepositories] = useState(false)
  const [importingGitHubProject, setImportingGitHubProject] = useState(false)

  const [showDeployment, setShowDeployment] = useState(false)
  const [selectedProjectId, setSelectedProjectId] = useState('')
  const [commitSHA, setCommitSHA] = useState('')
  const [deploymentBranch, setDeploymentBranch] = useState('main')
  const [creatingDeployment, setCreatingDeployment] = useState(false)

  const [selectedDeployment, setSelectedDeployment] = useState<Deployment | null>(null)
  const [copied, setCopied] = useState(false)
  const [apiCopied, setApiCopied] = useState(false)
  const [search, setSearch] = useState('')
  const [projectFilter, setProjectFilter] = useState('all')
  const [statusFilter, setStatusFilter] = useState('all')
  const [lastUpdated, setLastUpdated] = useState<Date | null>(null)
  const [agents, setAgents] = useState<Agent[]>([])
  const [adminKey, setAdminKey] = useState(
    () => typeof window !== 'undefined' ? window.sessionStorage.getItem('deploypilot.adminKey') || '' : '',
  )
  const [registrationSecret, setRegistrationSecret] = useState(
    () => typeof window !== 'undefined' ? window.sessionStorage.getItem('deploypilot.registrationSecret') || '' : '',
  )
  const [adminKeyDraft, setAdminKeyDraft] = useState(adminKey)
  const [registrationSecretDraft, setRegistrationSecretDraft] = useState(registrationSecret)
  const [showAgentRegister, setShowAgentRegister] = useState(false)
  const [editingAgent, setEditingAgent] = useState<Agent | null>(null)
  const [editAgentName, setEditAgentName] = useState('')
  const [agentRenameError, setAgentRenameError] = useState('')
  const [renamingAgent, setRenamingAgent] = useState(false)
  const [agentName, setAgentName] = useState('deploypilot-vps')
  const [registeredAgent, setRegisteredAgent] = useState<AgentRegistration | null>(null)

  async function refresh() {
    setError('')
    if (!window.sessionStorage.getItem('deploypilot.adminKey')) {
      setLoading(false)
      setRefreshing(false)
      return
    }
    setRefreshing(true)

    try {
      const result = await request<ApiResponse<Project[]>>('/api/v1/projects')
      const projectList = result.data || []
      setProjects(projectList)

      const all = await Promise.all(
        projectList.map(async project => {
          const response = await request<ApiResponse<Deployment[]>>(
            `/api/v1/projects/${project.id}/deployments`,
          )
          return response.data || []
        }),
      )

      const deploymentList = all.flat()
      setDeployments(deploymentList)

      const agentResponse = await request<{ agents: Agent[] }>('/api/v1/agents')
      setAgents(agentResponse.agents || [])

      setSelectedDeployment(current =>
        current
          ? deploymentList.find(item => item.id === current.id) || current
          : null,
      )

      setLastUpdated(new Date())
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not connect to Control Plane')
    } finally {
      setLoading(false)
      setRefreshing(false)
    }
  }

  useEffect(() => {
    if (adminKey) void refresh()
    else setLoading(false)
  }, [])

  useEffect(() => {
    const interval = window.setInterval(() => {
      if (window.sessionStorage.getItem('deploypilot.adminKey')) void refresh()
    }, 10000)
    return () => window.clearInterval(interval)
  }, [])

  const healthy = deployments.filter(d => d.status === 'healthy').length
  const failed = deployments.filter(d => d.status === 'failed').length
  const pending = deployments.filter(d =>
    ['pending', 'queued', 'building', 'built', 'deploying'].includes(d.status),
  ).length

  const recent = useMemo(
    () =>
      [...deployments]
        .sort(
          (a, b) =>
            new Date(b.created_at).getTime() - new Date(a.created_at).getTime(),
        )
        .slice(0, 8),
    [deployments],
  )

  const filteredProjects = useMemo(
    () =>
      projects.filter(project =>
        `${project.name} ${project.repository_url} ${project.default_branch}`
          .toLowerCase()
          .includes(search.toLowerCase()),
      ),
    [projects, search],
  )

  const filteredDeployments = useMemo(
    () =>
      [...deployments]
        .filter(deployment =>
          projectFilter === 'all' || deployment.project_id === projectFilter,
        )
        .filter(deployment =>
          statusFilter === 'all' || deployment.status === statusFilter,
        )
        .sort(
          (a, b) =>
            new Date(b.created_at).getTime() - new Date(a.created_at).getTime(),
        ),
    [deployments, projectFilter, statusFilter],
  )

  function saveCredentials() {
    const adminValue = adminKeyDraft.trim()
    const registrationValue = registrationSecretDraft.trim()
    if (!adminValue) {
      setError('An Admin API key is required to connect.')
      return
    }
    if (adminValue.length < 32 || (registrationValue && registrationValue.length < 32)) {
      setError('Credentials must contain at least 32 characters.')
      return
    }
    if (registrationValue && adminValue === registrationValue) {
      setError('Admin API key and agent registration secret must be different.')
      return
    }
    window.sessionStorage.setItem('deploypilot.adminKey', adminValue)
    if (registrationValue) window.sessionStorage.setItem('deploypilot.registrationSecret', registrationValue)
    else window.sessionStorage.removeItem('deploypilot.registrationSecret')
    setAdminKey(adminValue)
    setRegistrationSecret(registrationValue)
    setError('')
    void refresh()
  }

  function clearCredentials() {
    window.sessionStorage.removeItem('deploypilot.adminKey')
    window.sessionStorage.removeItem('deploypilot.registrationSecret')
    setAdminKey('')
    setRegistrationSecret('')
    setAdminKeyDraft('')
    setRegistrationSecretDraft('')
    setAgents([])
    setProjects([])
    setDeployments([])
    setError('')
  }

  async function registerAgent(event: React.FormEvent) {
    event.preventDefault()
    setError('')
    try {
      const created = await request<AgentRegistration>('/api/v1/agents/register', {
        method: 'POST',
        body: JSON.stringify({ name: agentName, hostname: '' }),
      })
      setRegisteredAgent(created)
      await refresh()
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not register agent')
    }
  }

  function openRenameAgent(agent: Agent) {
    setEditingAgent(agent)
    setEditAgentName(agent.name)
    setAgentRenameError('')
    setError('')
  }

  async function renameAgent(event: React.FormEvent) {
    event.preventDefault()
    if (!editingAgent) return
    const nextName = editAgentName.trim()
    if (!nextName || nextName === editingAgent.name) {
      setEditingAgent(null)
      return
    }

    setRenamingAgent(true)
    setError('')
    try {
      await request(`/api/v1/agents/${editingAgent.id}`, {
        method: 'PATCH',
        body: JSON.stringify({ name: nextName }),
      })
      setEditingAgent(null)
      await refresh()
    } catch (e) {
      setAgentRenameError(e instanceof Error ? e.message : 'Could not rename agent')
    } finally {
      setRenamingAgent(false)
    }
  }

  async function revokeAgent(agent: Agent) {
    if (!window.confirm(`Revoke access for ${agent.name}? This immediately invalidates its token.`)) return
    try {
      await request(`/api/v1/agents/${agent.id}`, { method: 'DELETE' })
      await refresh()
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not revoke agent')
    }
  }

  async function rollbackDeployment(deployment: Deployment) {
    if (!window.confirm('Restore the previous healthy deployment for this project?')) return
    try {
      await request(`/api/v1/deployments/${deployment.id}/rollback`, { method: 'POST', body: JSON.stringify({}) })
      setSelectedDeployment(null)
      await refresh()
      setActive('Deployments')
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not queue rollback')
    }
  }

  async function createProject(event: React.FormEvent) {
    event.preventDefault()
    setCreating(true)
    setError('')

    try {
      await request('/api/v1/projects', {
        method: 'POST',
        body: JSON.stringify({
          name,
          repository_url: repo,
          default_branch: branch,
          container_port: Number(containerPort),
          host_port: Number(hostPort),
          health_check_path: healthCheckPath.trim(),
        }),
      })

      setName('')
      setRepo('')
      setBranch('main')
      setContainerPort('3000')
      setHostPort('0')
      setHealthCheckPath('/')
      setShowCreate(false)
      await refresh()
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not create project')
    } finally {
      setCreating(false)
    }
  }

  function openProjectSettings(project: Project) {
    setEditingProject(project)
    setEditContainerPort(String(project.container_port))
    setEditHostPort(String(project.host_port))
    setEditHealthCheckPath(project.health_check_path)
    setError('')
  }

  async function saveProjectSettings(event: React.FormEvent) {
    event.preventDefault()
    if (!editingProject) return

    setSavingProjectSettings(true)
    setError('')
    try {
      await request(`/api/v1/projects/${editingProject.id}`, {
        method: 'PATCH',
        body: JSON.stringify({
          container_port: Number(editContainerPort),
          host_port: Number(editHostPort),
          health_check_path: editHealthCheckPath.trim(),
        }),
      })
      setEditingProject(null)
      await refresh()
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not update project settings')
    } finally {
      setSavingProjectSettings(false)
    }
  }

  async function loadGitHubInstallations() {
    setLoadingInstallations(true)
    setError('')
    try {
      const response = await request<{ installations: GitHubInstallation[] }>('/api/v1/github/installations')
      const items = response.installations || []
      setGitHubInstallations(items)
      if (items.length && !items.some(item => String(item.id) === selectedInstallationId)) {
        setSelectedInstallationId(String(items[0].id))
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not load GitHub App installations')
    } finally {
      setLoadingInstallations(false)
    }
  }

  async function openGitHubImport() {
    setShowGitHubImport(true)
    setGitHubRepositories([])
    setSelectedGitHubRepository('')
    await loadGitHubInstallations()
  }

  useEffect(() => {
    if (!showGitHubImport || !selectedInstallationId) {
      setGitHubRepositories([])
      setSelectedGitHubRepository('')
      return
    }

    let current = true
    setLoadingGitHubRepositories(true)
    setError('')
    request<{ repositories: GitHubRepository[] }>(`/api/v1/github/installations/${selectedInstallationId}/repositories`)
      .then(response => {
        if (!current) return
        const items = response.repositories || []
        setGitHubRepositories(items)
        setSelectedGitHubRepository(items[0]?.full_name || '')
        setImportBranch(items[0]?.default_branch || 'main')
      })
      .catch(e => {
        if (current) setError(e instanceof Error ? e.message : 'Could not load GitHub repositories')
      })
      .finally(() => {
        if (current) setLoadingGitHubRepositories(false)
      })

    return () => { current = false }
  }, [showGitHubImport, selectedInstallationId])

  async function importGitHubProject(event: React.FormEvent) {
    event.preventDefault()
    if (!selectedInstallationId || !selectedGitHubRepository) {
      setError('Choose a GitHub installation and repository first.')
      return
    }

    setImportingGitHubProject(true)
    setError('')
    try {
      await request('/api/v1/github/projects', {
        method: 'POST',
        body: JSON.stringify({
          installation_id: Number(selectedInstallationId),
          repository_full_name: selectedGitHubRepository,
          default_branch: importBranch.trim(),
          container_port: Number(containerPort),
          host_port: Number(hostPort),
          health_check_path: healthCheckPath.trim(),
        }),
      })
      setShowGitHubImport(false)
      setContainerPort('3000')
      setHostPort('0')
      setHealthCheckPath('/')
      await refresh()
      setActive('Projects')
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not import GitHub repository')
    } finally {
      setImportingGitHubProject(false)
    }
  }

  async function deleteProject(project: Project) {
    if (!window.confirm(`Delete ${project.name} and its deployment history?`)) return

    try {
      await request(`/api/v1/projects/${project.id}`, { method: 'DELETE' })
      await refresh()
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not delete project')
    }
  }

  function openDeploymentModal() {
    const firstProject = projects[0]
    setSelectedProjectId(firstProject?.id || '')
    setDeploymentBranch(firstProject?.default_branch || 'main')
    setCommitSHA('')
    setError('')
    setShowDeployment(true)
  }

  async function createDeployment(event: React.FormEvent) {
    event.preventDefault()

    if (!selectedProjectId) {
      setError('Please select a project')
      return
    }

    setCreatingDeployment(true)
    setError('')

    try {
      await request(`/api/v1/projects/${selectedProjectId}/deployments`, {
        method: 'POST',
        body: JSON.stringify({
          commit_sha: commitSHA.trim(),
          branch: deploymentBranch.trim(),
        }),
      })

      setShowDeployment(false)
      setCommitSHA('')
      await refresh()
      setActive('Deployments')
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not create deployment')
    } finally {
      setCreatingDeployment(false)
    }
  }

  async function copyCommit(sha: string) {
    try {
      await navigator.clipboard.writeText(sha)
      setCopied(true)
      window.setTimeout(() => setCopied(false), 1800)
    } catch {
      setError('Could not copy commit SHA')
    }
  }

  async function copyApiEndpoint() {
    try {
      await navigator.clipboard.writeText(API)
      setApiCopied(true)
      window.setTimeout(() => setApiCopied(false), 1800)
    } catch {
      setError('Could not copy API endpoint')
    }
  }

  const navigation = [
    { name: 'Overview', icon: LayoutDashboard },
    { name: 'Projects', icon: Box },
    { name: 'Deployments', icon: Activity },
    { name: 'Servers', icon: Server },
    { name: 'Developer Center', icon: ShieldCheck },
    { name: 'Settings', icon: Settings2 },
  ]

  return (
    <div className="shell">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand-mark"><Rocket size={19} /></div>
          <span>deploy<span className="brand-light">pilot</span></span>
          <span className="version">0.4</span>
        </div>

        <div className="workspace">
          <div className="workspace-icon">S</div>
          <div>
            <strong>Self-hosted</strong>
            <small>Personal workspace</small>
          </div>
          <Settings2 size={15} />
        </div>

        <div className="nav-label">WORKSPACE</div>

        {navigation.map(item => (
          <button
            key={item.name}
            className={`nav-item ${active === item.name ? 'selected' : ''}`}
            onClick={() => {
              setActive(item.name)
              if (item.name === 'Developer Center') window.location.hash = 'developer-center'
              else if (window.location.hash) window.history.replaceState(null, '', window.location.pathname + window.location.search)
              setSearch('')
            }}
          >
            <item.icon size={17} />
            {item.name}
            {item.name === 'Projects' && (
              <span className="nav-count">{projects.length}</span>
            )}
          </button>
        ))}

        <div className="sidebar-bottom">
          <div className="connection">
            <span className="pulse" />
            Control Plane
            <span className="online">API</span>
          </div>

          <div className="profile">
            <div className="avatar">DP</div>
            <div>
              <strong>DeployPilot</strong>
              <small>Community Edition</small>
            </div>
          </div>
        </div>
      </aside>

      <main className="main">
        <header className="topbar">
          <div className="crumb">
            Workspace <span>/</span> <strong>{active}</strong>
          </div>

          <div className="top-actions">
            <span className="env"><i /> API · {new URL(API).host}</span>

            <button
              className={`icon-btn ${refreshing ? 'is-refreshing' : ''}`}
              onClick={() => void refresh()}
              title="Refresh data"
              disabled={refreshing}
            >
              <RefreshCw size={16} />
            </button>

            <a
              className="github-link"
              href="https://github.com/selimstone/deploypilot"
              target="_blank"
              rel="noreferrer"
            >
              <Github size={16} /> GitHub <ArrowUpRight size={13} />
            </a>
          </div>
        </header>

        <div className="content">
          <div className="page-heading">
            <div>
              <div className="eyebrow">DEPLOYMENT CONTROL PLANE</div>
              <h1>{active}</h1>
              <p>
                {active === 'Overview'
                  ? 'Your deployment infrastructure at a glance.'
                  : `Manage your ${active.toLowerCase()} workspace.`}
              </p>
            </div>

            {active === 'Deployments' ? (
              <button
                className="primary"
                onClick={openDeploymentModal}
                disabled={projects.length === 0}
                title={projects.length === 0 ? 'Create a project first' : 'Create deployment'}
              >
                <Plus size={16} /> New deployment
              </button>
              ) : active !== 'Servers' && active !== 'Settings' && active !== 'Developer Center' ? (
              <button className="primary" onClick={() => setShowCreate(true)}>
                <Plus size={16} /> New project
              </button>
            ) : null}
          </div>

          {error && (
            <div className="alert">
              <span><AlertCircle size={15} /> <strong>API error:</strong> {error}</span>
              <button onClick={() => setError('')}><X size={14} /></button>
            </div>
          )}


{active === 'Developer Center' ? (
  <DeveloperCenter
    api={API}
    adminKey={adminKey}
    registrationSecret={registrationSecret}
    onCredentialUpdate={(kind, value) => {
      if (kind === 'admin') {
        window.sessionStorage.setItem('deploypilot.adminKey', value)
        setAdminKey(value)
        setAdminKeyDraft(value)
      } else {
        if (value) window.sessionStorage.setItem('deploypilot.registrationSecret', value)
        else window.sessionStorage.removeItem('deploypilot.registrationSecret')
        setRegistrationSecret(value)
        setRegistrationSecretDraft(value)
      }
    }}
  />
  ) : active === 'Servers' ? (
  <div className="servers-page">
    <section className="servers-overview">
      <div className="servers-overview-icon"><Server size={24} /></div>
      <div className="servers-overview-content">
        <span className="eyebrow">INFRASTRUCTURE MANAGEMENT</span>
        <h2>Connected deployment agents</h2>
        <p>Agents connect outbound to the Control Plane, receive leased tasks and report deployment health.</p>
        <span className="tag">{agents.filter(agent => agent.status === 'active').length} REGISTERED AGENTS</span>
      </div>
      <div className="servers-overview-status">
        <span className={`status ${agents.some(agent => agent.status === 'active' && agent.last_seen_at && Date.now() - new Date(agent.last_seen_at).getTime() < 90000) ? 'status-healthy' : 'status-pending'}`}>
          {agents.some(agent => agent.status === 'active' && agent.last_seen_at && Date.now() - new Date(agent.last_seen_at).getTime() < 90000) ? 'Agent online' : 'No recent heartbeat'}
        </span>
        <small>{agents.filter(agent => agent.status === 'active').length} active registrations</small>
      </div>
    </section>

    <section className="panel">
      <div className="panel-head">
        <div>
          <h2>Server infrastructure</h2>
          <p>Register trusted VPS hosts and revoke their credentials.</p>
        </div>
        <button className="primary" onClick={() => { setRegisteredAgent(null); setAgentName('deploypilot-vps'); setShowAgentRegister(true) }}>
          <Plus size={15} /> Register agent
        </button>
      </div>
      {agents.length === 0 ? (
        <div className="server-empty">
          <div className="empty-icon"><Server size={25} /></div>
          <h2>No agents registered</h2>
          <p>Register an agent, install its Go binary on a VPS with Docker and Git, then run it with the one-time token.</p>
        </div>
      ) : (
        <div className="table-wrap">
          <table>
            <thead><tr><th>AGENT</th><th>STATUS</th><th>LAST SEEN</th><th>REGISTERED</th><th /></tr></thead>
            <tbody>
              {agents.map(agent => {
                const online = agent.status === 'active' && !!agent.last_seen_at && Date.now() - new Date(agent.last_seen_at).getTime() < 90000
                return (
                  <tr key={agent.id}>
                    <td><div className="deployment-cell"><strong>{agent.name}</strong><code>{agent.hostname || agent.id}</code></div></td>
                    <td><span className={`status ${online ? 'status-healthy' : agent.status === 'revoked' ? 'status-failed' : 'status-pending'}`}>{agent.status === 'revoked' ? 'revoked' : online ? 'online' : 'offline'}</span></td>
                    <td className="muted-cell">{agent.last_seen_at ? timeAgo(agent.last_seen_at) : 'Never connected'}</td>
                    <td className="muted-cell">{formatDate(agent.created_at)}</td>
                    <td>
                      {agent.status === 'active' && (
                        <>
                          <button className="row-action" title="Rename agent" onClick={() => openRenameAgent(agent)}><Pencil size={15} /></button>
                          <button className="row-action" title="Revoke agent" onClick={() => void revokeAgent(agent)}><Trash2 size={15} /></button>
                        </>
                      )}
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
    </section>
    <div className="server-feature-grid">
      <article className="server-feature"><div className="server-feature-icon"><ShieldCheck size={19} /></div><h3>Outbound authentication</h3><p>One-time generated agent tokens are stored as SHA-256 hashes. Revoking an agent invalidates its token immediately.</p><span>SECURITY</span></article>
      <article className="server-feature"><div className="server-feature-icon"><Activity size={19} /></div><h3>Task leases</h3><p>Agents claim queued tasks using short leases and renew them while a build or deployment is running.</p><span>ORCHESTRATION</span></article>
      <article className="server-feature"><div className="server-feature-icon"><Rocket size={19} /></div><h3>Docker deployment</h3><p>Trusted public GitHub repositories are built from their exact commit and health-checked before the new container is accepted.</p><span>DEPLOYMENT</span></article>
    </div>
  </div>
  ) : active === 'Settings' ? (
            <div className="settings-page">
              <section className="panel settings-panel">
                <div className="panel-head">
                  <div>
                    <h2>API security</h2>
                    <p>The Admin Key is required to connect. The Agent Registration Secret can be generated later in Developer Center. Both remain in this browser session only.</p>
                  </div>
                  <ShieldCheck size={17} className="muted-icon" />
                </div>
                <div className="settings-list">
                  <label className="settings-row" style={{ alignItems: 'stretch', flexDirection: 'column' }}>
                    <strong>Admin API key</strong>
                    <input type="password" autoComplete="off" value={adminKeyDraft} onChange={e => setAdminKeyDraft(e.target.value)} placeholder="Paste ADMIN_API_KEY" />
                  </label>
                  <label className="settings-row" style={{ alignItems: 'stretch', flexDirection: 'column' }}>
                    <strong>Agent registration secret</strong>
                    <input type="password" autoComplete="off" value={registrationSecretDraft} onChange={e => setRegistrationSecretDraft(e.target.value)} placeholder="Optional — generate it in Developer Center" />
                    <span>Connect with the Admin Key first. You can create or rotate this secret in Developer Center.</span>
                  </label>
                </div>
                <div className="settings-footer">
                  <button className="primary" type="button" onClick={saveCredentials}>Save credentials & connect</button>
                  <button className="secondary" type="button" onClick={clearCredentials}>Clear session credentials</button>
                  <span className="tag">{adminKey ? 'SESSION CONNECTED' : 'NOT CONNECTED'}</span>
                </div>
              </section>
              <section className="panel settings-panel">
                <div className="panel-head">
                  <div>
                    <h2>Workspace</h2>
                    <p>Your DeployPilot workspace information</p>
                  </div>
                  <Settings2 size={17} className="muted-icon" />
                </div>

                <div className="settings-list">
                  <div className="settings-row">
                    <div>
                      <strong>Workspace name</strong>
                      <span>Your current workspace</span>
                    </div>
                    <strong className="settings-value">Self-hosted</strong>
                  </div>

                  <div className="settings-row">
                    <div>
                      <strong>Workspace type</strong>
                      <span>Deployment environment</span>
                    </div>
                    <span className="tag">PERSONAL</span>
                  </div>

                  <div className="settings-row">
                    <div>
                      <strong>Registered projects</strong>
                      <span>Repositories connected to this workspace</span>
                    </div>
                    <strong className="settings-value">{projects.length}</strong>
                  </div>

                  <div className="settings-row">
                    <div>
                      <strong>Deployment records</strong>
                      <span>Stored deployment lifecycle entries</span>
                    </div>
                    <strong className="settings-value">{deployments.length}</strong>
                  </div>
                </div>
              </section>

              <section className="panel settings-panel">
                <div className="panel-head">
                  <div>
                    <h2>Control Plane</h2>
                    <p>API connection configuration</p>
                  </div>
                  <Activity size={17} className="muted-icon" />
                </div>

                <div className="settings-list">
                  <div className="settings-row api-settings-row">
                    <div>
                      <strong>API endpoint</strong>
                      <span>Configured dashboard API address</span>
                    </div>

                    <div className="settings-api-value">
                      <code>{API}</code>
                      <button
                        className="copy-button"
                        type="button"
                        onClick={() => void copyApiEndpoint()}
                      >
                        {apiCopied ? <Check size={14} /> : <Copy size={14} />}
                        {apiCopied ? 'Copied' : 'Copy'}
                      </button>
                    </div>
                  </div>

                  <div className="settings-row">
                    <div>
                      <strong>Environment</strong>
                      <span>Current dashboard environment</span>
                    </div>
                    <span className="tag">CONFIGURED API</span>
                  </div>

                  <div className="settings-row">
                    <div>
                      <strong>Last data refresh</strong>
                      <span>Most recent successful API data retrieval</span>
                    </div>
                    <strong className="settings-value">
                      {lastUpdated
                        ? lastUpdated.toLocaleString()
                        : 'Not available'}
                    </strong>
                  </div>
                </div>

                <div className="settings-footer">
                  <button
                    className="secondary"
                    type="button"
                    onClick={() => void refresh()}
                    disabled={refreshing}
                  >
                    <RefreshCw size={14} />
                    {refreshing ? 'Refreshing…' : 'Refresh connection data'}
                  </button>
                </div>
              </section>

              <section className="panel settings-panel">
                <div className="panel-head">
                  <div>
                    <h2>About DeployPilot</h2>
                    <p>Platform information and current release</p>
                  </div>
                  <Rocket size={17} className="muted-icon" />
                </div>

                <div className="settings-list">
                  <div className="settings-row">
                    <div>
                      <strong>Version</strong>
                      <span>Current application release</span>
                    </div>
                    <strong className="settings-value">0.4.0</strong>
                  </div>

                  <div className="settings-row">
                    <div>
                      <strong>Edition</strong>
                      <span>Deployment platform edition</span>
                    </div>
                    <strong className="settings-value">Community Edition</strong>
                  </div>

                  <div className="settings-row">
                    <div>
                      <strong>Source code</strong>
                      <span>Explore the project on GitHub</span>
                    </div>
                    <a
                      className="settings-github"
                      href="https://github.com/selimstone/deploypilot"
                      target="_blank"
                      rel="noreferrer"
                    >
                      View repository <ExternalLink size={13} />
                    </a>
                  </div>
                </div>

                <div className="settings-notice">
                  <ShieldCheck size={16} />
                  <p>
                    Admin API access is protected by a bearer key. Agent credentials are issued once, stored only as hashes by the Control Plane, and may be revoked from the Servers page. Credentials entered here remain in this browser session only.
                  </p>
                </div>
              </section>
            </div>
          ) : active === 'Projects' ? (
            <section className="panel">
              <div className="panel-head">
                <div>
                  <h2>All projects</h2>
                  <p>Repositories connected to this workspace</p>
                </div>
                <div className="panel-actions">
                  <span className="subtle-count">{projects.length} total</span>
                  <button className="secondary" onClick={() => void openGitHubImport()}>
                    <Github size={14} /> Import from GitHub
                  </button>
                  <button className="primary" onClick={() => setShowCreate(true)}>
                    <Plus size={14} /> Add project
                  </button>
                </div>
              </div>

              <div className="table-toolbar">
                <div className="search-box">
                  <Search size={15} />
                  <input
                    value={search}
                    onChange={e => setSearch(e.target.value)}
                    placeholder="Search projects..."
                  />
                  {search && (
                    <button onClick={() => setSearch('')}><X size={13} /></button>
                  )}
                </div>
              </div>

              <ProjectTable
                projects={filteredProjects}
                onDelete={deleteProject}
                onEdit={openProjectSettings}
                loading={loading}
              />
            </section>
          ) : active === 'Deployments' ? (
            <section className="panel">
              <div className="panel-head">
                <div>
                  <h2>Deployment history</h2>
                  <p>Recorded deployment lifecycle entries</p>
                </div>
                <span className="subtle-count">{filteredDeployments.length} records</span>
              </div>

              <div className="table-toolbar deployment-toolbar">
                <div className="search-box">
                  <Filter size={15} />
                  <select
                    value={projectFilter}
                    onChange={e => setProjectFilter(e.target.value)}
                    aria-label="Filter by project"
                  >
                    <option value="all">All projects</option>
                    {projects.map(project => (
                      <option key={project.id} value={project.id}>
                        {project.name}
                      </option>
                    ))}
                  </select>
                </div>

                <div className="search-box">
                  <Activity size={15} />
                  <select
                    value={statusFilter}
                    onChange={e => setStatusFilter(e.target.value)}
                    aria-label="Filter by status"
                  >
                    <option value="all">All statuses</option>
                    <option value="pending">Pending</option>
                    <option value="queued">Queued</option>
                    <option value="building">Building</option>
                    <option value="built">Built</option>
                    <option value="deploying">Deploying</option>
                    <option value="healthy">Healthy</option>
                    <option value="failed">Failed</option>
                    <option value="rolling_back">Rolling back</option>
                    <option value="rolled_back">Rolled back</option>
                  </select>
                </div>

                {(projectFilter !== 'all' || statusFilter !== 'all') && (
                  <button
                    className="text-button"
                    onClick={() => {
                      setProjectFilter('all')
                      setStatusFilter('all')
                    }}
                  >
                    Clear filters <X size={13} />
                  </button>
                )}
              </div>

              {loading ? (
                <div className="table-empty">
                  <RefreshCw className="loading-icon" size={19} />
                  Loading deployments…
                </div>
              ) : (
                <DeploymentTable
                  deployments={filteredDeployments}
                  projects={projects}
                  onDetails={setSelectedDeployment}
                />
              )}
            </section>
          ) : (
            <>
              <div className="metrics">
                <Metric
                  icon={<Box />}
                  label="Total projects"
                  value={projects.length.toString()}
                  hint="Connected repositories"
                />
                <Metric
                  icon={<Rocket />}
                  label="Total deployments"
                  value={deployments.length.toString()}
                  hint="Recorded deployment records"
                />
                <Metric
                  icon={<ShieldCheck />}
                  label="Healthy deployments"
                  value={healthy.toString()}
                  hint="Healthy status records"
                  tone="green"
                />
                <Metric
                  icon={<Activity />}
                  label="Failed deployments"
                  value={failed.toString()}
                  hint="Failed status records"
                  tone="red"
                />
              </div>

              <div className="dashboard-grid">
                <section className="panel project-panel">
                  <div className="panel-head">
                    <div>
                      <h2>Your projects</h2>
                      <p>Manage your connected repositories</p>
                    </div>
                    <button className="text-button" onClick={() => setActive('Projects')}>
                      View all <ArrowUpRight size={14} />
                    </button>
                  </div>

                  <ProjectTable
                    projects={projects.slice(0, 5)}
                    onDelete={deleteProject}
                    onEdit={openProjectSettings}
                    loading={loading}
                  />
                </section>

                <section className="panel activity-panel">
                  <div className="panel-head">
                    <div>
                      <h2>Recent deployments</h2>
                      <p>Latest deployment records</p>
                    </div>
                    <Clock3 size={16} className="muted-icon" />
                  </div>

                  <DeploymentTable
                    deployments={recent.slice(0, 5)}
                    projects={projects}
                    onDetails={setSelectedDeployment}
                  />
                </section>
              </div>

              <div className="dashboard-bottom-grid">
                <section className="panel status-panel">
                  <div className="panel-head">
                    <div>
                      <h2>Deployment health</h2>
                      <p>Current recorded deployment statuses</p>
                    </div>
                    <ShieldCheck size={16} className="muted-icon" />
                  </div>

                  <div className="health-list">
                    <HealthRow label="Healthy" value={healthy} total={deployments.length} tone="green" />
                    <HealthRow label="Failed" value={failed} total={deployments.length} tone="red" />
                    <HealthRow label="In progress" value={pending} total={deployments.length} tone="yellow" />
                  </div>
                </section>

                <section className="panel environment-panel">
                  <div className="panel-head">
                    <div>
                      <h2>Workspace information</h2>
                      <p>Control Plane connection details</p>
                    </div>
                    <Activity size={16} className="muted-icon" />
                  </div>

                  <div className="environment-details">
                    <div><span>Environment</span><strong>Connected control plane</strong></div>
                    <div><span>API endpoint</span><strong>{API}</strong></div>
                    <div><span>Projects loaded</span><strong>{projects.length}</strong></div>
                    <div>
                      <span>Last refreshed</span>
                      <strong>{lastUpdated ? lastUpdated.toLocaleTimeString() : 'Not yet'}</strong>
                    </div>
                  </div>
                </section>
              </div>

              <section className="callout">
                <div className="callout-icon"><Rocket size={19} /></div>
                <div>
                  <strong>Build, ship, and stay in control.</strong>
                  <p>
                    DeployPilot v0.3 brings projects, connected agents, Docker-based
                    builds, deployment health checks, operational logs and rollback
                    into one self-hosted control plane.
                  </p>
                </div>
                <span className="tag">V0.3 · SELF-HOSTED</span>
              </section>
            </>
          )}

          <footer>
            DEPLOYPILOT <span>·</span> SELF-HOSTED DEPLOYMENT PLATFORM <span>·</span> V0.3.0
          </footer>
        </div>
      </main>

      {showCreate && (
        <div
          className="modal-backdrop"
          onMouseDown={e => {
            if (e.target === e.currentTarget) setShowCreate(false)
          }}
        >
          <form className="modal" onSubmit={createProject}>
            <div className="modal-head">
              <div>
                <div className="eyebrow">NEW RESOURCE</div>
                <h2>Create project</h2>
              </div>
              <button
                type="button"
                className="icon-btn"
                onClick={() => setShowCreate(false)}
              >
                <X size={17} />
              </button>
            </div>

            <label>
              Project name
              <input
                autoFocus
                value={name}
                onChange={e => setName(e.target.value)}
                placeholder="e.g. storefront"
                required
                maxLength={120}
              />
            </label>

            <label>
              GitHub repository URL
              <input
                type="url"
                value={repo}
                onChange={e => setRepo(e.target.value)}
                placeholder="https://github.com/owner/repository"
                required
              />
            </label>

            <label>
              Default branch
              <input
                value={branch}
                onChange={e => setBranch(e.target.value)}
                placeholder="main"
                maxLength={120}
              />
            </label>

            <div className="form-grid">
              <label>
                Container port
                <input
                  type="number"
                  min={1}
                  max={65535}
                  value={containerPort}
                  onChange={e => setContainerPort(e.target.value)}
                  required
                />
              </label>
              <label>
                Host port (0 = automatic)
                <input
                  type="number"
                  min={0}
                  max={65535}
                  value={hostPort}
                  onChange={e => setHostPort(e.target.value)}
                  required
                />
              </label>
            </div>

            <label>
              Health check path
              <input
                value={healthCheckPath}
                onChange={e => setHealthCheckPath(e.target.value)}
                placeholder="/health"
                maxLength={255}
                required
              />
            </label>

            <div className="modal-note">
              <ShieldCheck size={15} />
              DeployPilot builds the repository's root Dockerfile, maps the selected container port, and requires this path to return HTTP 2xx before marking a deployment healthy.
            </div>

            <div className="modal-actions">
              <button
                type="button"
                className="secondary"
                onClick={() => setShowCreate(false)}
              >
                Cancel
              </button>
              <button className="primary" disabled={creating}>
                {creating ? 'Creating…' : 'Create project'}
              </button>
            </div>
          </form>
        </div>
      )}

      {showGitHubImport && (
        <div
          className="modal-backdrop"
          onMouseDown={e => {
            if (e.target === e.currentTarget && !importingGitHubProject) setShowGitHubImport(false)
          }}
        >
          <form className="modal" onSubmit={importGitHubProject}>
            <div className="modal-head">
              <div>
                <div className="eyebrow">GITHUB INTEGRATION</div>
                <h2>Import repository</h2>
                <p className="modal-subtitle">Choose a repository available to your DeployPilot GitHub App.</p>
              </div>
              <button
                type="button"
                className="icon-btn"
                disabled={importingGitHubProject}
                onClick={() => setShowGitHubImport(false)}
              >
                <X size={17} />
              </button>
            </div>

            <div className="modal-note">
              <Github size={15} />
              Install the DeployPilot GitHub App on the account or repositories you want to import. Repository access is limited to the App installation permissions.
            </div>

            <div className="github-import-actions">
              <a
                className="secondary"
                href="https://github.com/apps/deploypilotv22/installations/new"
                target="_blank"
                rel="noreferrer"
              >
                <ExternalLink size={14} /> Install / manage GitHub App
              </a>
              <button
                type="button"
                className="secondary"
                onClick={() => void loadGitHubInstallations()}
                disabled={loadingInstallations}
              >
                <RefreshCw size={14} className={loadingInstallations ? 'loading-icon' : ''} />
                Refresh installations
              </button>
            </div>

            <label>
              GitHub App installation
              <select
                value={selectedInstallationId}
                onChange={e => setSelectedInstallationId(e.target.value)}
                disabled={loadingInstallations || githubInstallations.length === 0}
              >
                <option value="">Select installation</option>
                {githubInstallations.map(item => (
                  <option key={item.id} value={String(item.id)}>
                    {item.account.login} · {item.account.type} · {item.repository_selection}
                  </option>
                ))}
              </select>
            </label>

            <label>
              Repository
              <select
                value={selectedGitHubRepository}
                onChange={e => {
                  setSelectedGitHubRepository(e.target.value)
                  const selected = githubRepositories.find(item => item.full_name === e.target.value)
                  setImportBranch(selected?.default_branch || 'main')
                }}
                disabled={loadingGitHubRepositories || githubRepositories.length === 0}
              >
                <option value="">
                  {loadingGitHubRepositories ? 'Loading repositories…' : 'Select repository'}
                </option>
                {githubRepositories.map(item => (
                  <option key={item.id} value={item.full_name}>
                    {item.full_name}{item.private ? ' · private' : ' · public'}
                  </option>
                ))}
              </select>
            </label>

            <label>
              Default branch
              <input
                value={importBranch}
                onChange={e => setImportBranch(e.target.value)}
                maxLength={120}
                required
              />
            </label>

            <div className="form-grid">
              <label>
                Container port
                <input type="number" min={1} max={65535} value={containerPort} onChange={e => setContainerPort(e.target.value)} required />
              </label>
              <label>
                Host port (0 = automatic)
                <input type="number" min={0} max={65535} value={hostPort} onChange={e => setHostPort(e.target.value)} required />
              </label>
            </div>

            <label>
              Health check path
              <input value={healthCheckPath} onChange={e => setHealthCheckPath(e.target.value)} maxLength={255} required />
            </label>

            {githubInstallations.length === 0 && !loadingInstallations && (
              <div className="inline-warning">
                No installation found. Install the GitHub App above, then refresh installations.
              </div>
            )}

            <div className="modal-actions">
              <button type="button" className="secondary" disabled={importingGitHubProject} onClick={() => setShowGitHubImport(false)}>
                Cancel
              </button>
              <button className="primary" disabled={importingGitHubProject || !selectedInstallationId || !selectedGitHubRepository}>
                {importingGitHubProject ? 'Importing…' : 'Import repository'}
              </button>
            </div>
          </form>
        </div>
      )}

      {editingProject && (
        <div
          className="modal-backdrop"
          onMouseDown={e => {
            if (e.target === e.currentTarget && !savingProjectSettings) setEditingProject(null)
          }}
        >
          <form className="modal" onSubmit={saveProjectSettings}>
            <div className="modal-head">
              <div>
                <div className="eyebrow">PROJECT CONFIGURATION</div>
                <h2>Runtime settings</h2>
                <p className="modal-subtitle">{editingProject.name}</p>
              </div>
              <button
                type="button"
                className="icon-btn"
                disabled={savingProjectSettings}
                onClick={() => setEditingProject(null)}
              >
                <X size={17} />
              </button>
            </div>

            <div className="form-grid">
              <label>
                Container port
                <input
                  type="number"
                  min={1}
                  max={65535}
                  value={editContainerPort}
                  onChange={e => setEditContainerPort(e.target.value)}
                  required
                />
              </label>
              <label>
                Host port (0 = automatic)
                <input
                  type="number"
                  min={0}
                  max={65535}
                  value={editHostPort}
                  onChange={e => setEditHostPort(e.target.value)}
                  required
                />
              </label>
            </div>

            <label>
              Health check path
              <input
                value={editHealthCheckPath}
                onChange={e => setEditHealthCheckPath(e.target.value)}
                placeholder="/health"
                maxLength={255}
                required
              />
            </label>

            <div className="modal-note">
              <ShieldCheck size={15} />
              These settings are used for future deployments. A running container is not changed until you deploy again.
            </div>

            <div className="modal-actions">
              <button
                type="button"
                className="secondary"
                disabled={savingProjectSettings}
                onClick={() => setEditingProject(null)}
              >
                Cancel
              </button>
              <button className="primary" disabled={savingProjectSettings}>
                {savingProjectSettings ? 'Saving…' : 'Save settings'}
              </button>
            </div>
          </form>
        </div>
      )}

      {showDeployment && (
        <div
          className="modal-backdrop"
          onMouseDown={e => {
            if (e.target === e.currentTarget) setShowDeployment(false)
          }}
        >
          <form className="modal" onSubmit={createDeployment}>
            <div className="modal-head">
              <div>
                <div className="eyebrow">NEW RESOURCE</div>
                <h2>Create deployment record</h2>
              </div>
              <button
                type="button"
                className="icon-btn"
                onClick={() => setShowDeployment(false)}
              >
                <X size={17} />
              </button>
            </div>

            <label>
              Project
              <select
                value={selectedProjectId}
                onChange={e => {
                  const project = projects.find(p => p.id === e.target.value)
                  setSelectedProjectId(e.target.value)
                  setDeploymentBranch(project?.default_branch || 'main')
                }}
                required
              >
                <option value="" disabled>Select a project</option>
                {projects.map(project => (
                  <option key={project.id} value={project.id}>
                    {project.name}
                  </option>
                ))}
              </select>
            </label>

            <label>
              Commit SHA
              <input
                value={commitSHA}
                onChange={e => setCommitSHA(e.target.value)}
                placeholder="e.g. a1b2c3d4e5f6..."
                maxLength={64}
                required
              />
            </label>

            <label>
              Branch
              <input
                value={deploymentBranch}
                onChange={e => setDeploymentBranch(e.target.value)}
                placeholder="main"
                maxLength={120}
                required
              />
            </label>

            <div className="modal-note">
              <GitCommit size={15} />
              This queues a Docker build and deployment on a recently connected agent. The repository must be public and contain a root Dockerfile.
            </div>

            <div className="modal-actions">
              <button
                type="button"
                className="secondary"
                onClick={() => setShowDeployment(false)}
              >
                Cancel
              </button>
              <button className="primary" disabled={creatingDeployment || !projects.length}>
                {creatingDeployment ? 'Creating…' : 'Create deployment'}
              </button>
            </div>
          </form>
        </div>
      )}


      {editingAgent && (
        <div
          className="modal-backdrop"
          onMouseDown={e => {
            if (e.target === e.currentTarget && !renamingAgent) setEditingAgent(null)
          }}
        >
          <form className="modal agent-rename-modal" onSubmit={renameAgent}>
            <div className="modal-head">
              <div>
                <div className="eyebrow">AGENT SETTINGS</div>
                <h2>Rename agent</h2>
                <p className="modal-subtitle">Change the display name without changing its credentials or connection.</p>
              </div>
              <button type="button" className="icon-btn" aria-label="Close rename dialog" disabled={renamingAgent} onClick={() => setEditingAgent(null)}>
                <X size={17} />
              </button>
            </div>
            <label>
              Agent name
              <input
                autoFocus
                value={editAgentName}
                onChange={e => setEditAgentName(e.target.value)}
                placeholder="e.g. selim-wsl-agent"
                maxLength={120}
                required
              />
            </label>
            {agentRenameError && <div className="alert"><span><AlertCircle size={14} /> {agentRenameError}</span></div>}
            <div className="modal-note">
              <ShieldCheck size={15} /> Renaming only updates the label shown in DeployPilot. The agent token and current connection remain unchanged.
            </div>
            <div className="modal-actions">
              <button type="button" className="secondary" disabled={renamingAgent} onClick={() => setEditingAgent(null)}>Cancel</button>
              <button className="primary" disabled={renamingAgent || !editAgentName.trim()}>
                {renamingAgent ? 'Saving…' : 'Save name'}
              </button>
            </div>
          </form>
        </div>
      )}

      {showAgentRegister && (
        <div className="modal-backdrop" onMouseDown={e => { if (e.target === e.currentTarget && !registeredAgent) setShowAgentRegister(false) }}>
          <section className="modal">
            <div className="modal-head">
              <div><div className="eyebrow">NEW INFRASTRUCTURE</div><h2>{registeredAgent ? 'Agent token created' : 'Register VPS agent'}</h2></div>
              <button type="button" className="icon-btn" onClick={() => { setShowAgentRegister(false); setRegisteredAgent(null) }}><X size={17} /></button>
            </div>
            {registeredAgent ? (
              <>
                <div className="alert"><span><ShieldCheck size={15} /> This token is shown once. Copy it now; it cannot be retrieved later.</span></div>
                <label>Agent token<input readOnly type="text" value={registeredAgent.token} onFocus={e => e.currentTarget.select()} /></label>
                <div className="modal-actions">
                  <button type="button" className="secondary" onClick={() => void navigator.clipboard.writeText(registeredAgent.token)}><Copy size={14} /> Copy token</button>
                  <button type="button" className="primary" onClick={() => { setRegisteredAgent(null); setShowAgentRegister(false); setActive('Servers') }}>I saved the token</button>
                </div>
                <div className="modal-note">Build the agent with <code>go build -o deploypilot-agent ./cmd/agent</code>. On the VPS set CONTROL_PLANE_URL, AGENT_TOKEN and AGENT_PUBLIC_HOST. See the README for the systemd setup.</div>
              </>
            ) : (
              <form onSubmit={registerAgent}>
                <label>Agent name<input autoFocus value={agentName} onChange={e => setAgentName(e.target.value)} maxLength={120} required /></label>
                <div className="modal-note">A strong one-time token will be generated. The agent must run on a VPS you control and its Docker daemon access is root-equivalent.</div>
                <div className="modal-actions">
                  <button type="button" className="secondary" onClick={() => setShowAgentRegister(false)}>Cancel</button>
                  <button className="primary" disabled={!adminKey || !registrationSecret}>Register agent</button>
                </div>
              </form>
            )}
          </section>
        </div>
      )}

      {selectedDeployment && (
        <DeploymentDetails
          deployment={selectedDeployment}
          project={projects.find(p => p.id === selectedDeployment.project_id)}
          copied={copied}
          onCopy={() => void copyCommit(selectedDeployment.commit_sha)}
          onRollback={() => void rollbackDeployment(selectedDeployment)}
          onClose={() => {
            setSelectedDeployment(null)
            setCopied(false)
          }}
        />
      )}
    </div>
  )
}


function getGitHubCommitUrl(repositoryUrl: string | undefined, sha: string) {
  if (!repositoryUrl || !/^[a-f0-9]{7,64}$/i.test(sha)) return null

  try {
    const url = new URL(repositoryUrl)
    if (url.hostname !== 'github.com' || url.protocol !== 'https:') return null

    const parts = url.pathname.split('/').filter(Boolean)

    if (parts.length !== 2) return null

    const owner = parts[0]
    const repository = parts[1].replace(/\.git$/i, '')

    if (!owner || !repository) return null

    return `https://github.com/${encodeURIComponent(owner)}/${encodeURIComponent(repository)}/commit/${sha}`
  } catch {
    return null
  }
}

function DeploymentDetails({
  deployment,
  project,
  copied,
  onCopy,
  onRollback,
  onClose,
}: {
  deployment: Deployment
  project?: Project
  copied: boolean
  onCopy: () => void
  onRollback: () => void
  onClose: () => void
}) {
  const [logs, setLogs] = useState<DeploymentLog[]>([])
  useEffect(() => {
    let current = true
    request<{ data: DeploymentLog[] }>(`/api/v1/deployments/${deployment.id}/logs`)
      .then(response => { if (current) setLogs(response.data || []) })
      .catch(() => { if (current) setLogs([]) })
    return () => { current = false }
  }, [deployment.id])

  const commitUrl = getGitHubCommitUrl(
    project?.repository_url,
    deployment.commit_sha,
  )

  return (
    <div
      className="modal-backdrop details-backdrop"
      onMouseDown={e => {
        if (e.target === e.currentTarget) onClose()
      }}
    >
      <section className="modal details-modal">
        <div className="modal-head">
          <div>
            <div className="eyebrow">DEPLOYMENT DETAILS</div>
            <h2>Deployment overview</h2>
          </div>

          <button
            className="icon-btn"
            onClick={onClose}
            aria-label="Close details"
          >
            <X size={17} />
          </button>
        </div>

        <div className="details-status">
          <span className={`status status-${deployment.status}`}>
            {statusLabel(deployment.status)}
          </span>

          <span className="details-created">
            {timeAgo(deployment.created_at)}
          </span>
        </div>

        <div className="details-section">
          <div className="details-section-title">SOURCE</div>

          <div className="detail-row">
            <span>Project</span>
            <strong>{project?.name || 'Unknown project'}</strong>
          </div>

          <div className="detail-row">
            <span>Repository</span>

            {project?.repository_url ? (
              <a
                href={project.repository_url}
                target="_blank"
                rel="noreferrer"
              >
                View repository <ExternalLink size={12} />
              </a>
            ) : (
              <strong>Not available</strong>
            )}
          </div>

          <div className="detail-row">
            <span>Branch</span>
            <strong className="detail-mono">
              <GitBranch size={13} />
              {deployment.branch}
            </strong>
          </div>

          <div className="detail-row detail-sha">
            <span>Commit SHA</span>

            <div className="commit-actions">
              <code>{deployment.commit_sha || 'Not available'}</code>

              {deployment.commit_sha && (
                <>
                  <button
                    className="copy-button"
                    onClick={onCopy}
                    title="Copy commit SHA"
                    type="button"
                  >
                    {copied ? <Check size={14} /> : <Copy size={14} />}
                    {copied ? 'Copied' : 'Copy'}
                  </button>

                  {commitUrl && (
                    <a
                      className="commit-link"
                      href={commitUrl}
                      target="_blank"
                      rel="noopener noreferrer"
                      title="Open commit on GitHub"
                    >
                      <Github size={14} />
                      <span>GitHub</span>
                      <ExternalLink size={12} />
                    </a>
                  )}
                </>
              )}
            </div>
          </div>
        </div>

        <div className="details-section">
          <div className="details-section-title">DEPLOYMENT</div>

          <div className="detail-row">
            <span>Deployment ID</span>
            <code>{deployment.id}</code>
          </div>

          <div className="detail-row">
            <span>Created</span>
            <strong>{formatDate(deployment.created_at)}</strong>
          </div>

          <div className="detail-row">
            <span>Last updated</span>
            <strong>
              {formatDate(deployment.updated_at || deployment.created_at)}
            </strong>
          </div>

          <div className="detail-row">
            <span>Image reference</span>
            <code className="image-reference">{deployment.image_ref || 'Waiting for build'}</code>
          </div>
          {deployment.public_url && (
            <div className="detail-row">
              <span>Application URL</span>
              <a href={deployment.public_url} target="_blank" rel="noreferrer">{deployment.public_url} <ExternalLink size={12} /></a>
            </div>
          )}
          {deployment.error && <div className="alert"><span><AlertCircle size={14} /> {deployment.error}</span></div>}
        </div>

        <div className="details-section">
          <div className="details-section-title">BUILD & DEPLOYMENT LOGS</div>
          <div className="deployment-logs">
            {logs.length === 0 ? <span className="muted-cell">No log events have been reported yet.</span> : logs.map(log => (
              <div className="deployment-log" key={log.id}>
                <span className={`log-level log-${log.level}`}>{log.level}</span>
                <time>{new Date(log.created_at).toLocaleTimeString()}</time>
                <span>{log.message}</span>
              </div>
            ))}
          </div>
        </div>

        <div className="modal-actions">
          {deployment.status === 'healthy' && <button className="secondary" onClick={onRollback}><RefreshCw size={14} /> Roll back</button>}
          <button className="secondary" onClick={onClose}>Close</button>
        </div>
      </section>
    </div>
  )
}


function Metric({
  icon,
  label,
  value,
  hint,
  tone = '',
}: {
  icon: React.ReactNode
  label: string
  value: string
  hint: string
  tone?: string
}) {
  return (
    <div className="metric">
      <div className={`metric-icon ${tone}`}>{icon}</div>
      <div className="metric-label">{label}</div>
      <div className="metric-value">{value}</div>
      <div className="metric-hint">{hint}</div>
    </div>
  )
}

function HealthRow({
  label,
  value,
  total,
  tone,
}: {
  label: string
  value: number
  total: number
  tone: string
}) {
  const percentage = total > 0 ? (value / total) * 100 : 0

  return (
    <div className="health-row">
      <div className="health-row-top">
        <span>{label}</span>
        <strong>{value} <small>({Math.round(percentage)}%)</small></strong>
      </div>
      <div className="health-track">
        <div className={`health-fill ${tone}`} style={{ width: `${percentage}%` }} />
      </div>
    </div>
  )
}

function ProjectTable({
  projects,
  onDelete,
  onEdit,
  loading,
}: {
  projects: Project[]
  onDelete: (p: Project) => void
  onEdit: (p: Project) => void
  loading: boolean
}) {
  if (loading) {
    return <div className="table-empty"><RefreshCw className="loading-icon" size={19} />Loading projects…</div>
  }

  if (!projects.length) {
    return (
      <div className="table-empty">
        <div className="empty-icon small"><Box /></div>
        <strong>No projects found</strong>
        <span>Create a project to get started.</span>
      </div>
    )
  }

  return (
    <div className="table-wrap">
      <table>
        <thead>
          <tr>
            <th>PROJECT</th>
            <th>DEFAULT BRANCH</th>
            <th>ADDED</th>
            <th />
          </tr>
        </thead>
        <tbody>
          {projects.map(project => (
            <tr key={project.id}>
              <td>
                <div className="project-cell">
                  <div className="repo-icon"><Github size={15} /></div>
                  <div>
                    <strong>{project.name}</strong>
                    <a href={project.repository_url} target="_blank" rel="noreferrer">
                      {project.repository_url.replace('https://github.com/', '')}
                    </a>
                    <small className="project-runtime">
                      Container {project.container_port} · Host {project.host_port === 0 ? 'Auto' : project.host_port} · Health {project.health_check_path}
                    </small>
                  </div>
                </div>
              </td>
              <td>
                <span className="branch"><GitBranch size={11} /> {project.default_branch}</span>
              </td>
              <td className="muted-cell">{new Date(project.created_at).toLocaleDateString()}</td>
              <td>
                <div className="row-actions">
                  <button
                    className="row-action"
                    title="Project runtime settings"
                    aria-label={`Edit runtime settings for ${project.name}`}
                    onClick={() => onEdit(project)}
                  >
                    <Settings2 size={15} />
                  </button>
                  <button
                    className="row-action"
                    title="Delete project"
                    aria-label={`Delete ${project.name}`}
                    onClick={() => onDelete(project)}
                  >
                    <Trash2 size={15} />
                  </button>
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function DeploymentTable({
  deployments,
  projects,
  onDetails,
}: {
  deployments: Deployment[]
  projects: Project[]
  onDetails: (deployment: Deployment) => void
}) {
  if (!deployments.length) {
    return (
      <div className="table-empty compact">
        <div className="empty-icon small"><Activity /></div>
        <strong>No deployment activity</strong>
        <span>Deployment records will appear here.</span>
      </div>
    )
  }

  return (
    <div className="table-wrap">
      <table>
        <thead>
          <tr>
            <th>PROJECT / COMMIT</th>
            <th>STATUS</th>
            <th>CREATED</th>
            <th />
          </tr>
        </thead>
        <tbody>
          {deployments.map(deployment => (
            <tr key={deployment.id}>
              <td>
                <div className="deployment-cell">
                  <strong>
                    {projects.find(p => p.id === deployment.project_id)?.name || 'Project'}
                  </strong>
                  <code>{shortSha(deployment.commit_sha)} · {deployment.branch}</code>
                </div>
              </td>
              <td>
                <span className={`status status-${deployment.status}`}>
                  {statusLabel(deployment.status)}
                </span>
              </td>
              <td className="muted-cell">{timeAgo(deployment.created_at)}</td>
              <td>
                <button
                  className="row-action details-action"
                  title="View deployment details"
                  aria-label="View deployment details"
                  onClick={() => onDetails(deployment)}
                >
                  <Eye size={15} />
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
