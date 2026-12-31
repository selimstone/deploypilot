# DeployPilot

**Self-hosted Deployment-Control-Plane zum Bauen und Betreiben von Anwendungen mit Docker.**

DeployPilot verbindet ein Web-Dashboard und eine Go-basierte Control Plane mit leichten Go-Agents. Die Control Plane reiht Deployment-Aufgaben ein. Ein Agent checkt den angeforderten GitHub-Commit aus, baut ein Docker-Image, ersetzt den laufenden Container, prüft den HTTP-Health-Endpunkt und meldet Ergebnis und Logs.

[English](README.md) · [Türkçe](README.tr.md) · **Deutsch**

> Das Projekt wird aktiv entwickelt und nutzt einen einzelnen Workspace. Gehostetes Dashboard und Control Plane dienen zu Demonstrationszwecken; Agents laufen auf vom Betreiber kontrollierten Hosts.

## Highlights

- Agent-Polling über ausgehende Verbindungen, Task-Leases, Heartbeats und Retry-Verhalten
- Docker-Build und Containerstart aus einem Dockerfile im Repository-Stamm
- Öffentliche GitHub-Repositories sowie optionale GitHub-App-Unterstützung für private Repositories
- Container-/Host-Port und HTTP-Healthcheck-Pfad pro Projekt konfigurierbar
- Health-geprüfter Austausch; bei Fehlern Wiederherstellung des vorherigen gesunden Containers
- Deployment-Verlauf, Status, Logs und veröffentlichte Anwendungs-URL
- Rollback auf ein früheres gesundes Deployment
- Self-hosted Agent auf Linux oder Windows 11 mit WSL2 und Docker Desktop

## Architektur und Datenfluss

```mermaid
flowchart LR
    Dashboard[React + TypeScript Dashboard] -->|HTTPS / Admin-API-Key| CP[Go Control Plane]
    CP <--> DB[(PostgreSQL)]
    CP -->|GitHub-App-API| GH[GitHub-Repositories]
    Agent[Go Agent, ausgehendes Polling] -->|Task-Polling / Heartbeat / Ergebnis| CP
    Agent -->|Angeforderten Commit auschecken| GH
    Agent --> Build[Docker-Image bauen]
    Build --> Run[Container ersetzen]
    Run --> Health[HTTP-Healthcheck]
    Health -->|Status und Logs| Agent
    Agent -->|Deployment-Bericht| CP
    CP --> DB
    Dashboard <-->|Projekte, Deployments, Logs| CP
```

Der Agent initiiert ausgehende HTTPS-Verbindungen zur Control Plane; er stellt keinen eingehenden Agent-API-Listener bereit. Docker-Zugriff entspricht auf dem Host praktisch Root-Rechten. Den Agent daher nur auf vertrauenswürdigen Hosts und mit geschützten Tokens betreiben.

## Technologie

| Bereich | Technologien |
|---|---|
| Control Plane und Agent | Go 1.26+, net/http |
| Dashboard | React 18, TypeScript, Vite |
| Datenbank | PostgreSQL 15+ |
| Laufzeit | Docker Engine, Docker Compose |
| Quellcodeintegration | Git, GitHub-App-API |
| Hosting | Vercel, Neon PostgreSQL |
| Agent-Dienst | Linux systemd; WSL2 + Docker Desktop unterstützt |

## Live-Dienste

- Dashboard: https://deploypilot-dashboard.vercel.app/
- Control-Plane-Health: https://deploypilot-control-plane.vercel.app/healthz
- Testanwendung: https://github.com/selimstone/deploypilot-test

Das Dashboard ist eine Betriebsoberfläche und benötigt gültige Control-Plane-Zugangsdaten.

## Voraussetzungen

**Control Plane:** Go 1.26+, PostgreSQL 15+, Docker Engine/Compose; für das Dashboard Node.js 22+ und npm. Vor Remote- oder Produktionseinsatz einen HTTPS-Reverse-Proxy einsetzen.

**Agent-Host:** Linux mit Git und Docker Engine oder Windows 11 mit WSL2 und Docker Desktop; Netzwerkzugriff auf Control Plane und GitHub; für öffentliche Anwendungs-URLs ein öffentlicher Hostname oder HTTPS-Tunnel.

## Schnellstart — Control Plane

```bash
git clone https://github.com/selimstone/deploypilot.git
cd deploypilot
cp .env.example .env
openssl rand -hex 32 # POSTGRES_PASSWORD
openssl rand -hex 32 # ADMIN_API_KEY
docker compose up --build -d
```

Die beiden unabhängigen Werte in `.env` eintragen. `DASHBOARD_ORIGINS` auf die exakten Browser-Origin(s) setzen. Den Admin Key niemals in einer `VITE_*`-Variable ablegen. Die API lauscht standardmäßig auf Port `8080`; vor Remote-Zugriff HTTPS konfigurieren.

Für private Repository-Imports `GITHUB_APP_ID`, `GITHUB_APP_PRIVATE_KEY_BASE64` und `GITHUB_APP_SLUG` ausschließlich serverseitig in der Control Plane konfigurieren. Der GitHub App nur benötigte schreibgeschützte Contents-Berechtigung geben. Den privaten Schlüssel nie in Git oder Frontend-Variablen ablegen.

## Dashboard lokal starten

```bash
cd apps/dashboard
npm ci
npm run dev
npm run build
```

In `.env.local` `VITE_API_URL` auf die Control-Plane-URL setzen. Den `ADMIN_API_KEY` in den Dashboard-Einstellungen eingeben. Zugangsdaten bleiben nur in der aktuellen Browser-Sitzung.

## Linux-Agent registrieren

1. Im Dashboard unter **Servers → Register agent** ein einmalig angezeigtes Token erzeugen.
2. Im Repository-Stamm bauen: `go build -trimpath -ldflags="-s -w" -o deploypilot-agent ./cmd/agent`
3. Git und Docker auf dem Host installieren, ein dediziertes Dienstkonto anlegen. Docker-Gruppenzugriff gewährt praktisch Root-Rechte.
4. Token in einer nur für root lesbaren Datei wie `/etc/deploypilot/agent.env` speichern und Berechtigungen auf `600` setzen. `CONTROL_PLANE_URL`, `AGENT_TOKEN`, `AGENT_PUBLIC_HOST`, `AGENT_NAME` und bei Bedarf Polling-/Arbeitsverzeichnis konfigurieren.
5. Die enthaltene systemd-Unit installieren und den Dienst aktivieren. Das Token nicht in Shell-Verlauf oder Logs schreiben.

Der Agent fragt standardmäßig alle fünf Sekunden nach Aufgaben und erneuert Leases bei längeren Deployments. Windows 11 kann mit WSL2 getestet werden; Docker-Desktop-Integration prüfen. Quick-Tunnel-URLs sind temporär.

## Deployment und Rollback

Ein öffentliches Repository im Dashboard hinzufügen oder ein installiertes Repository über die optionale GitHub App importieren. Das Repository benötigt ein Dockerfile im Stamm; die Anwendung muss den konfigurierten Container-Port bedienen. Nach einem Agent-Heartbeat Deployment mit Branch und 7–64-stelliger hexadezimaler Commit-SHA einreihen. Der Agent baut das Image, startet den Container und prüft den konfigurierten Healthcheck-Pfad.

Rollback startet eine frühere gesunde Version und prüft deren Health. Schlägt dies fehl, wird versucht, den vorher aktiven Container wieder zu starten. Es handelt sich nicht um ein Zero-Downtime-Rolling-Deployment; kurze Unterbrechungen sind möglich. Firewall-Regeln vor Veröffentlichung sorgfältig festlegen.

## API-Übersicht

Workspace-Administration erfordert `Authorization: Bearer <ADMIN_API_KEY>`. Die Agent-Registrierung erfordert zusätzlich `X-Registration-Secret`. Runtime-Endpunkte verwenden das individuelle Agent-Token.

| Endpunkt | Zweck |
|---|---|
| `GET /healthz`, `GET /readyz` | Prozess- und Datenbankbereitschaft |
| `/api/v1/projects` | Projekte auflisten/erstellen |
| `/api/v1/projects/{id}/deployments` | Verlauf und Deployment einreihen |
| `/api/v1/deployments/{id}` | Deployment-Details |
| `/api/v1/deployments/{id}/logs` | Deployment-Logs |
| `/api/v1/deployments/{id}/rollback` | Rollback einreihen |
| `/api/v1/agents` und `/api/v1/agents/register` | Agents verwalten und registrieren |
| `/api/v1/credentials` | Credential-Status; gibt keine Secret-Werte zurück |

Optionale GitHub-App-Routen liegen unter `/api/v1/github`. Credential-Werte werden nur einmal ausgegeben und als Hash in PostgreSQL gespeichert. Keine Secrets oder privaten Schlüssel committen.

## Checks und Entwicklung

CI führt Go-Tests, statische Analyse, Binary-/Control-Plane-Image-Builds und den Dashboard-Build aus. Lokale Checks:

```bash
gofmt -w cmd internal
go test -race ./...
go vet ./...
go build ./cmd/control-plane
go build ./cmd/agent
```

Für das Dashboard `cd apps/dashboard`, dann `npm ci` und `npm run build`. Beiträge und fokussierte Pull Requests sind willkommen. Bugfixes sollten Reproduktionsschritte enthalten. Keine Zugangsdaten, Tokens oder Produktions-Env-Dateien committen.

## Lizenz

MIT. Siehe [LICENSE](LICENSE).
