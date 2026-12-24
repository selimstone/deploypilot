import { useEffect, useState } from 'react'
import { AlertTriangle, BookOpen, Check, Copy, KeyRound, RefreshCw, ShieldCheck, Trash2, ExternalLink, LockKeyhole } from 'lucide-react'

type CredentialKind = 'admin' | 'registration'
type CredentialStatus = { configured: boolean; source: 'environment' | 'dashboard' | 'unavailable' | 'not_configured'; rotatable: boolean }

export default function DeveloperCenter({
  api,
  adminKey,
  registrationSecret,
  onCredentialUpdate,
}: {
  api: string
  adminKey: string
  registrationSecret: string
  onCredentialUpdate: (kind: CredentialKind, value: string) => void
}) {
  const [adminStatus, setAdminStatus] = useState<CredentialStatus | null>(null)
  const [registrationStatus, setRegistrationStatus] = useState<CredentialStatus | null>(null)
  const [revealed, setRevealed] = useState<{ kind: CredentialKind; value: string } | null>(null)
  const [busy, setBusy] = useState<CredentialKind | 'revoke' | null>(null)
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  const [copied, setCopied] = useState(false)

  async function loadStatus() {
    if (!adminKey) return
    try {
      const response = await fetch(`${api}/api/v1/credentials`, {
        headers: { Authorization: `Bearer ${adminKey}` },
        cache: 'no-store',
      })
      if (!response.ok) throw new Error('Could not load credential status')
      const body = await response.json()
      setAdminStatus(body.admin_key)
      setRegistrationStatus(body.agent_registration_secret)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not load credentials')
    }
  }

  useEffect(() => { void loadStatus() }, [api, adminKey])

  async function rotate(kind: CredentialKind) {
    setBusy(kind)
    setError('')
    setNotice('')
    setRevealed(null)
    try {
      const endpoint = kind === 'admin'
        ? '/api/v1/credentials/admin-key/rotate'
        : '/api/v1/credentials/agent-registration-secret/rotate'
      const response = await fetch(`${api}${endpoint}`, {
        method: 'POST',
        headers: { Authorization: `Bearer ${adminKey}` },
        cache: 'no-store',
      })
      const body = await response.json().catch(() => ({}))
      if (!response.ok) throw new Error(body?.error?.message || 'Credential rotation failed')
      const value = body.credential as string
      onCredentialUpdate(kind, value)
      setRevealed({ kind, value })
      if (kind === 'admin') setAdminStatus({ configured: true, source: 'dashboard', rotatable: true })
      else setRegistrationStatus({ configured: true, source: 'dashboard', rotatable: true })
      setNotice(kind === 'admin' ? 'Admin Key rotated. The previous key is no longer valid.' : 'Registration Secret rotated. New agent registrations must use this value.')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Credential rotation failed')
    } finally {
      setBusy(null)
    }
  }

  async function revokeRegistration() {
    if (!window.confirm('Revoke the Agent Registration Secret? New agents will not be able to register until a new secret is generated. Existing agent tokens will continue working.')) return
    setBusy('revoke')
    setError('')
    setNotice('')
    setRevealed(null)
    try {
      const response = await fetch(`${api}/api/v1/credentials/agent-registration-secret`, {
        method: 'DELETE',
        headers: { Authorization: `Bearer ${adminKey}` },
        cache: 'no-store',
      })
      const body = await response.json().catch(() => ({}))
      if (!response.ok) throw new Error(body?.error?.message || 'Could not revoke secret')
      onCredentialUpdate('registration', '')
      setRegistrationStatus({ configured: false, source: 'dashboard', rotatable: true })
      setNotice('Agent Registration Secret revoked. Existing Agent Tokens are not affected.')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not revoke secret')
    } finally {
      setBusy(null)
    }
  }

  async function copy(value: string) {
    try {
      await navigator.clipboard.writeText(value)
      setCopied(true)
      window.setTimeout(() => setCopied(false), 1600)
    } catch {
      setError('Clipboard access was denied by this browser.')
    }
  }

  const sourceLabel = (status: CredentialStatus | null) => {
    if (!status?.configured) return 'Not configured'
    return status.source === 'environment' ? 'Bootstrap environment value' : 'Managed by Developer Center'
  }

  return (
    <div className="developer-page">
      <section className="developer-intro">
        <div className="developer-intro-icon"><KeyRound size={23} /></div>
        <div>
          <span className="eyebrow">WORKSPACE SECURITY</span>
          <h2>API & Credentials</h2>
          <p>Manage the workspace Admin Key and the separate secret used only when enrolling new Agents.</p>
        </div>
        <span className="tag">WORKSPACE OWNER</span>
      </section>

      {!adminKey && <div className="alert"><span><LockKeyhole size={15} /> Connect with the bootstrap Admin Key in Settings before managing credentials.</span></div>}
      {error && <div className="alert"><span><AlertTriangle size={15} /> {error}</span></div>}
      {notice && <div className="developer-notice"><Check size={15} /> {notice}</div>}

      <div className="developer-credential-grid">
        <section className="panel developer-credential-card">
          <div className="developer-card-top">
            <div className="developer-card-icon"><ShieldCheck size={19} /></div>
            <span className={adminStatus?.configured ? 'developer-state active' : 'developer-state'}>{adminStatus?.configured ? 'ACTIVE' : 'UNKNOWN'}</span>
          </div>
          <span className="eyebrow">CONTROL PLANE ACCESS</span>
          <h3>Admin Key</h3>
          <p>Authorizes dashboard administration: projects, deployments, Agent management and credential operations. Keep it private.</p>
          <div className="developer-meta"><span>Current source</span><strong>{sourceLabel(adminStatus)}</strong></div>
          <div className="developer-meta"><span>Storage</span><strong>SHA-256 hash after rotation</strong></div>
          <button className="primary developer-action" disabled={!adminKey || busy !== null} onClick={() => void rotate('admin')}>
            <RefreshCw size={15} /> {busy === 'admin' ? 'Generating…' : 'Generate / rotate Admin Key'}
          </button>
        </section>

        <section className="panel developer-credential-card">
          <div className="developer-card-top">
            <div className="developer-card-icon"><KeyRound size={19} /></div>
            <span className={registrationStatus?.configured ? 'developer-state active' : 'developer-state'}>{registrationStatus?.configured ? 'ACTIVE' : 'NOT ACTIVE'}</span>
          </div>
          <span className="eyebrow">AGENT ENROLLMENT ONLY</span>
          <h3>Agent Registration Secret</h3>
          <p>Required only when registering a new Agent. It does not authorize dashboard APIs or authenticate an already registered Agent.</p>
          <div className="developer-meta"><span>Current source</span><strong>{sourceLabel(registrationStatus)}</strong></div>
          <div className="developer-meta"><span>Dashboard session</span><strong>{registrationSecret ? 'Secret saved in this browser' : 'Secret not saved in this browser'}</strong></div>
          <div className="developer-card-actions">
            <button className="primary developer-action" disabled={!adminKey || busy !== null} onClick={() => void rotate('registration')}>
              <RefreshCw size={15} /> {busy === 'registration' ? 'Generating…' : 'Generate / rotate secret'}
            </button>
            <button className="secondary" disabled={!adminKey || !registrationStatus?.configured || busy !== null} onClick={() => void revokeRegistration()}>
              <Trash2 size={14} /> {busy === 'revoke' ? 'Revoking…' : 'Revoke'}
            </button>
          </div>
        </section>
      </div>

      {revealed && (
        <section className="panel developer-reveal">
          <div className="developer-reveal-head">
            <div><span className="eyebrow">ONE-TIME DISPLAY</span><h3>{revealed.kind === 'admin' ? 'New Admin Key' : 'New Agent Registration Secret'}</h3></div>
            <span className="tag">COPY NOW</span>
          </div>
          <div className="developer-secret-value"><code>{revealed.value}</code><button className="secondary" onClick={() => void copy(revealed.value)}><Copy size={14} /> {copied ? 'Copied' : 'Copy'}</button></div>
          <p>This value is shown only in this response. Once you leave this screen or refresh, it cannot be retrieved. Store it in a password manager or secret store.</p>
        </section>
      )}

      <section className="panel developer-guide">
        <div className="panel-head"><div><h2>Get started</h2><p>Set up credentials and connect your first Agent.</p></div><BookOpen size={18} className="muted-icon" /></div>
        <ol className="developer-steps">
          <li><span>01</span><div><strong>Connect with the bootstrap Admin Key</strong><p>On a fresh self-hosted installation, the first Admin Key is generated on the server and configured as <code>ADMIN_API_KEY</code>. Enter it under Settings.</p></div></li>
          <li><span>02</span><div><strong>Generate a workspace Admin Key</strong><p>Use the card above. The new key is stored as a SHA-256 hash in PostgreSQL; the previous environment bootstrap key stops working after rotation.</p></div></li>
          <li><span>03</span><div><strong>Generate an Agent Registration Secret</strong><p>Copy it once, then keep it in this browser session. It is used only for <code>POST /api/v1/agents/register</code>.</p></div></li>
          <li><span>04</span><div><strong>Register your Agent</strong><p>Open Servers → Register agent. The Control Plane returns a separate one-time <code>AGENT_TOKEN</code> for the Agent host.</p></div></li>
          <li><span>05</span><div><strong>Verify the connection</strong><p>Install the Agent service and check its status in Servers. Agent runtime calls use its own token, not either workspace credential.</p></div></li>
        </ol>
        <div className="developer-doc-links">
          <a href="/docs/index.html">Developer documentation <ExternalLink size={13} /></a>
          <a href="/docs/admin-key.html">Admin Key guide <ExternalLink size={13} /></a>
          <a href="/docs/agent-registration-secret.html">Registration Secret guide <ExternalLink size={13} /></a>
          <a href="/docs/quickstart.html">Quick start <ExternalLink size={13} /></a>
        </div>
      </section>

      <div className="developer-warning"><AlertTriangle size={16} /><p><strong>Important:</strong> DeployPilot is currently a single-workspace installation, not a multi-user SaaS account system. Anyone who has the Admin Key has workspace-wide administrative access. Do not publish this dashboard with shared credentials or give the key to untrusted users.</p></div>
    </div>
  )
}
