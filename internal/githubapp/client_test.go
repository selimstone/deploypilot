package githubapp

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testPrivateKey(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal RSA key: %v", err)
	}
	encoded := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	return base64.StdEncoding.EncodeToString(encoded)
}

func TestNewOptionalAndRequiredConfig(t *testing.T) {
	client, err := New(Config{})
	if err != nil || client != nil {
		t.Fatalf("empty config should disable GitHub App integration, client=%v err=%v", client, err)
	}
	if _, err := New(Config{AppID: "123"}); err == nil {
		t.Fatal("partial config must be rejected")
	}
	if _, err := New(Config{AppID: "not-a-number", PrivateKeyBase64: testPrivateKey(t)}); err == nil {
		t.Fatal("non-numeric App ID must be rejected")
	}
	client, err = New(Config{AppID: "123456", PrivateKeyBase64: testPrivateKey(t)})
	if err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	if !client.Configured() {
		t.Fatal("configured client reports disabled")
	}
}

func TestGitHubAppInstallationAndRepositoryFlow(t *testing.T) {
	privateKey := testPrivateKey(t)
	installationID := int64(987654)
	token := "ghs-test-installation-token"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/vnd.github+json" {
			t.Errorf("unexpected Accept header: %q", r.Header.Get("Accept"))
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/app/installations":
			if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
				t.Errorf("App JWT not provided to installations endpoint")
			}
			_, _ = w.Write([]byte(`[{"id":987654,"target_type":"User","repository_selection":"selected","account":{"login":"selimstone","type":"User"}}]`))
		case r.Method == http.MethodPost && r.URL.Path == "/app/installations/987654/access_tokens":
			if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
				t.Errorf("App JWT not provided to token endpoint")
			}
			_, _ = w.Write([]byte(`{"token":"ghs-test-installation-token","expires_at":"2026-12-23T21:00:00Z"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/installation/repositories" && r.URL.Query().Get("page") == "":
			if r.Header.Get("Authorization") != "Bearer "+token {
				t.Errorf("installation token not provided to repositories endpoint")
			}
			w.Header().Set("Link", fmt.Sprintf(`<%s/installation/repositories?per_page=100&page=2>; rel="next"`, serverURL(r)))
			_, _ = w.Write([]byte(`{"repositories":[{"id":1,"name":"deploypilot","full_name":"selimstone/deploypilot","private":false,"html_url":"https://github.com/selimstone/deploypilot","default_branch":"main"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/installation/repositories" && r.URL.Query().Get("page") == "2":
			if r.Header.Get("Authorization") != "Bearer "+token {
				t.Errorf("installation token missing on second repository page")
			}
			_, _ = w.Write([]byte(`{"repositories":[{"id":2,"name":"private-app","full_name":"selimstone/private-app","private":true,"html_url":"https://github.com/selimstone/private-app","default_branch":"trunk"}]}`))
		default:
			t.Errorf("unexpected GitHub API request: %s %s", r.Method, r.URL.String())
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := New(Config{AppID: "123456", PrivateKeyBase64: privateKey})
	if err != nil {
		t.Fatalf("create client: %v", err)
	}
	client.apiBase = server.URL
	client.httpClient = server.Client()
	client.now = func() time.Time { return time.Date(2026, 12, 23, 20, 0, 0, 0, time.UTC) }

	installations, err := client.ListInstallations(context.Background())
	if err != nil {
		t.Fatalf("list installations: %v", err)
	}
	if len(installations) != 1 || installations[0].ID != installationID || installations[0].Account.Login != "selimstone" {
		t.Fatalf("unexpected installations: %+v", installations)
	}

	repositories, err := client.ListRepositories(context.Background(), installationID)
	if err != nil {
		t.Fatalf("list installation repositories: %v", err)
	}
	if len(repositories) != 2 || repositories[1].FullName != "selimstone/private-app" || !repositories[1].Private {
		t.Fatalf("repository pagination failed: %+v", repositories)
	}

	jwt, err := client.appJWT()
	if err != nil {
		t.Fatalf("create App JWT: %v", err)
	}
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		t.Fatalf("malformed JWT: %q", jwt)
	}
	unsigned := parts[0] + "." + parts[1]
	digest := sha256.Sum256([]byte(unsigned))
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		t.Fatalf("decode JWT signature: %v", err)
	}
	if err := rsa.VerifyPKCS1v15(&client.privateKey.PublicKey, crypto.SHA256, digest[:], signature); err != nil {
		t.Fatalf("JWT signature invalid: %v", err)
	}
	var claims map[string]any
	payload, _ := base64.RawURLEncoding.DecodeString(parts[1])
	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Fatalf("decode JWT claims: %v", err)
	}
	if claims["iss"] != "123456" {
		t.Fatalf("unexpected JWT issuer: %+v", claims)
	}
}

func serverURL(r *http.Request) string {
	return "http://" + r.Host
}
