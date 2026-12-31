# DeployPilot

**Docker ile uygulama derleyip çalıştırmak için self-hosted dağıtım kontrol düzlemi.**

DeployPilot; web panosunu ve Go tabanlı Control Plane'i hafif Go Agent'larına bağlar. Control Plane dağıtım görevlerini kuyruğa alır. Agent istenen GitHub commit'ini checkout eder, Docker imajı oluşturur, çalışan container'ı değiştirir, HTTP health check yapar ve sonucu raporlar.

[English](README.md) · [Deutsch](README.de.md) · **Türkçe**

> Aktif geliştirme aşamasında, tek workspace'li bir projedir. Hosted dashboard ve Control Plane demo amacıyla kullanılabilir; Agent'lar sizin yönettiğiniz makinelerde çalışır.

## Öne çıkanlar

- Agent'ların dışarı doğru polling yapması, görev lease'leri, heartbeat ve retry yönetimi
- Repo kökündeki Dockerfile ile imaj oluşturma ve container çalıştırma
- Public GitHub repository checkout; isteğe bağlı GitHub App ile private repository erişimi
- Proje başına container/host portu ve HTTP health-check yolu ayarı
- Yeni container sağlıklı değilse önceki sağlıklı container'ı geri yükleyen health-aware deployment
- Deployment geçmişi, görev durumu, loglar ve uygulama URL'si
- Önceki sağlıklı deployment'a rollback
- Linux'ta veya Windows 11 + WSL2 + Docker Desktop üzerinde self-hosted Agent

## Mimari ve veri akışı

```mermaid
flowchart LR
    Dashboard[React + TypeScript Dashboard] -->|HTTPS / Admin API key| CP[Go Control Plane]
    CP <--> DB[(PostgreSQL)]
    CP -->|GitHub App API| GH[GitHub repositories]
    Agent[Go Agent, outbound polling] -->|Task poll / heartbeat / result| CP
    Agent -->|Requested commit checkout| GH
    Agent --> Build[Docker image build]
    Build --> Run[Container replacement]
    Run --> Health[HTTP health check]
    Health -->|Status and logs| Agent
    Agent -->|Deployment report| CP
    CP --> DB
    Dashboard <-->|Projects, deployments, logs| CP
```

Agent Control Plane'e kendisi dışarı yönlü HTTPS bağlantısı açar; Agent üzerinde inbound API listener yoktur. Docker erişimi host üzerinde fiilen root yetkisi sayılır; Agent'ı yalnızca güvendiğiniz makinede, korunan token ile çalıştırın.

## Teknolojiler

| Alan | Teknolojiler |
|---|---|
| Control Plane ve Agent | Go 1.26+, net/http |
| Dashboard | React 18, TypeScript, Vite |
| Veritabanı | PostgreSQL 15+ |
| Uygulama çalıştırma | Docker Engine, Docker Compose |
| Kaynak entegrasyonu | Git, GitHub App API |
| Hosting | Vercel, Neon PostgreSQL |
| Agent servisi | Linux systemd; WSL2 + Docker Desktop desteği |

## Canlı servisler

- Dashboard: https://deploypilot-dashboard.vercel.app/
- Control Plane health: https://deploypilot-control-plane.vercel.app/healthz
- Test uygulaması: https://github.com/selimstone/deploypilot-test

Dashboard operasyon arayüzüdür ve geçerli Control Plane kimlik bilgisi gerektirir.

## Gereksinimler

**Control Plane:** Go 1.26+, PostgreSQL 15+, Docker Engine/Compose; dashboard için Node.js 22+ ve npm. Uzaktan/prodüksiyon erişimi için HTTPS reverse proxy kullanın.

**Agent host:** Git ve Docker Engine bulunan Linux veya WSL2 + Docker Desktop içeren Windows 11; Control Plane ve GitHub'a ağ erişimi; dışarı açılacak uygulama için public hostname veya HTTPS tunnel.

## Hızlı başlangıç — Control Plane

```bash
git clone https://github.com/selimstone/deploypilot.git
cd deploypilot
cp .env.example .env
openssl rand -hex 32 # POSTGRES_PASSWORD için
openssl rand -hex 32 # ADMIN_API_KEY için
docker compose up --build -d
```

Üretilen birbirinden bağımsız değerleri `.env` dosyasına koyun. `DASHBOARD_ORIGINS` değerini tam browser origin'i olarak ayarlayın. Admin Key'i hiçbir `VITE_*` değişkenine koymayın. API varsayılan olarak `8080` portunda dinler; uzaktan açmadan önce HTTPS reverse proxy kullanın.

Private repository import için Control Plane'in sunucu tarafında `GITHUB_APP_ID`, `GITHUB_APP_PRIVATE_KEY_BASE64` ve `GITHUB_APP_SLUG` ayarlayın. GitHub App'e yalnızca gerekli read-only Contents iznini verin; private key'i frontend'e veya Git'e koymayın.

## Dashboard'ı yerelde çalıştırma

```bash
cd apps/dashboard
npm ci
npm run dev
npm run build
```

`.env.local` içinde `VITE_API_URL` değerini Control Plane URL'si yapın. Tarayıcı arayüzünde `ADMIN_API_KEY` girilir; dashboard kimlik bilgilerini geçerli browser session'ında tutar.

## Linux Agent kaydı

1. Dashboard'da **Servers → Register agent** üzerinden tek kullanımlık token alın.
2. Kök dizinden derleyin: `go build -trimpath -ldflags="-s -w" -o deploypilot-agent ./cmd/agent`
3. Host'ta Git ve Docker kurun; özel bir servis hesabı oluşturun. Docker grubuna erişimin host üzerinde root'a yakın yetki verdiğini unutmayın.
4. Token'ı `/etc/deploypilot/agent.env` gibi root tarafından okunabilen bir dosyada tutun; dosya izinlerini `600` yapın. `CONTROL_PLANE_URL`, `AGENT_TOKEN`, `AGENT_PUBLIC_HOST`, `AGENT_NAME` ve gerekirse poll/work dizini değişkenlerini ayarlayın.
5. Repo içindeki systemd unit dosyasını yükleyip servisi etkinleştirin. Token'ı shell history veya loglara yazmayın.

Agent varsayılan olarak beş saniyede bir görev sorgular ve uzun deployment sırasında task lease'ini yeniler. Windows 11'de WSL2 ile deneme yapılabilir; Docker Desktop entegrasyonunun çalıştığını doğrulayın. Quick Tunnel URL'leri geçicidir.

## Deployment ve rollback

Dashboard'da public repo ekleyin veya kurulu GitHub App üzerinden import edin. Repo kökünde Dockerfile bulunmalı ve uygulama ayarlı container portunu dinlemelidir. Agent heartbeat aldıktan sonra istenen branch ve 7–64 karakterlik hex commit SHA ile deployment kuyruğa alınır. Agent imajı build eder, container'ı başlatır ve health-check yolunu sorgular. Başarılı yanıt deployment'ı sağlıklı olarak işaretler.

Rollback önceki sağlıklı sürümü tekrar başlatıp health-check yapar. Başarısız olursa önceki aktif container'ı geri çalıştırmayı dener. Bu işlem zero-downtime rolling deployment değildir; kısa kesinti yaşanabilir. Uygulamaları public yapmadan önce firewall kurallarını dikkatle belirleyin.

## API özeti

Workspace yönetim endpoint'leri `Authorization: Bearer <ADMIN_API_KEY>` ister. Agent kayıt endpoint'i ayrıca `X-Registration-Secret` ister. Agent runtime endpoint'leri Agent'a özel token kullanır.

| Endpoint | Amaç |
|---|---|
| `GET /healthz`, `GET /readyz` | Süreç sağlığı ve veritabanı hazır olma durumu |
| `/api/v1/projects` | Proje listeleme/oluşturma |
| `/api/v1/projects/{id}/deployments` | Geçmiş ve deployment kuyruğu |
| `/api/v1/deployments/{id}` | Deployment ayrıntısı |
| `/api/v1/deployments/{id}/logs` | Deployment logları |
| `/api/v1/deployments/{id}/rollback` | Rollback kuyruğa alma |
| `/api/v1/agents` ve `/api/v1/agents/register` | Agent listeleme ve kayıt |
| `/api/v1/credentials` | Credential yapılandırma durumu; secret değerlerini döndürmez |

Opsiyonel GitHub App endpoint'leri `/api/v1/github` altındadır. Credential yönetimi değerleri yalnızca bir kez döndürür; veritabanında hash olarak saklanır. Secret veya private key'leri commit etmeyin.

## Doğrulama ve geliştirme

CI Go testleri, statik analiz, binary/Control Plane image build ve dashboard build çalıştırır. Geliştirme kontrolleri:

```bash
gofmt -w cmd internal
go test -race ./...
go vet ./...
go build ./cmd/control-plane
go build ./cmd/agent
```

Dashboard için `cd apps/dashboard`, ardından `npm ci` ve `npm run build` çalıştırın. Katkılar ve odaklı PR'lar memnuniyetle karşılanır; hata düzeltmelerine tekrar üretim adımları ekleyin. Credential, token veya production env dosyalarını commit etmeyin.

## Lisans

MIT. Ayrıntılar için [LICENSE](LICENSE) dosyasına bakın.
