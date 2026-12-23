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
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultAPIBase = "https://api.github.com"
	apiVersion     = "2022-11-28"
)

var ErrNotConfigured = errors.New("GitHub App is not configured")

type Config struct {
	AppID                string
	PrivateKeyBase64     string
}

type Client struct {
	appID      string
	privateKey *rsa.PrivateKey
	httpClient *http.Client
	apiBase    string
	now        func() time.Time
}

type Installation struct {
	ID                 int64  `json:"id"`
	TargetType         string `json:"target_type"`
	RepositorySelection string `json:"repository_selection"`
	Account            struct {
		Login string `json:"login"`
		Type  string `json:"type"`
	} `json:"account"`
}

type Repository struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	FullName      string `json:"full_name"`
	Private       bool   `json:"private"`
	HTMLURL       string `json:"html_url"`
	DefaultBranch string `json:"default_branch"`
}

type InstallationToken struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

func New(cfg Config) (*Client, error) {
	appID := strings.TrimSpace(cfg.AppID)
	privateKeyValue := strings.TrimSpace(cfg.PrivateKeyBase64)
	if appID == "" && privateKeyValue == "" {
		return nil, nil
	}
	if appID == "" || privateKeyValue == "" {
		return nil, fmt.Errorf("GITHUB_APP_ID and GITHUB_APP_PRIVATE_KEY_BASE64 must be configured together")
	}
	if _, err := strconv.ParseInt(appID, 10, 64); err != nil {
		return nil, fmt.Errorf("GITHUB_APP_ID must be numeric")
	}

	keyBytes, err := base64.StdEncoding.DecodeString(privateKeyValue)
	if err != nil {
		keyBytes, err = base64.RawStdEncoding.DecodeString(privateKeyValue)
		if err != nil {
			return nil, fmt.Errorf("decode GitHub App private key: %w", err)
		}
	}
	block, _ := pem.Decode(keyBytes)
	if block == nil {
		return nil, fmt.Errorf("GitHub App private key is not valid PEM")
	}

	var privateKey *rsa.PrivateKey
	if parsed, parseErr := x509.ParsePKCS8PrivateKey(block.Bytes); parseErr == nil {
		var ok bool
		privateKey, ok = parsed.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("GitHub App private key must use RSA")
		}
	} else {
		privateKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse GitHub App RSA private key: %w", err)
		}
	}

	return &Client{
		appID:      appID,
		privateKey: privateKey,
		httpClient: &http.Client{Timeout: 20 * time.Second},
		apiBase:    defaultAPIBase,
		now:        time.Now,
	}, nil
}

func (c *Client) Configured() bool {
	return c != nil && c.privateKey != nil && c.appID != ""
}

func (c *Client) ListInstallations(ctx context.Context) ([]Installation, error) {
	if !c.Configured() {
		return nil, ErrNotConfigured
	}
	jwt, err := c.appJWT()
	if err != nil {
		return nil, err
	}

	var installations []Installation
	if err := c.doJSON(ctx, http.MethodGet, "/app/installations?per_page=100", "Bearer "+jwt, nil, &installations); err != nil {
		return nil, err
	}
	return installations, nil
}

func (c *Client) CreateInstallationToken(ctx context.Context, installationID int64) (InstallationToken, error) {
	if !c.Configured() {
		return InstallationToken{}, ErrNotConfigured
	}
	if installationID <= 0 {
		return InstallationToken{}, fmt.Errorf("installation ID must be positive")
	}
	jwt, err := c.appJWT()
	if err != nil {
		return InstallationToken{}, err
	}

	var token InstallationToken
	path := fmt.Sprintf("/app/installations/%d/access_tokens", installationID)
	if err := c.doJSON(ctx, http.MethodPost, path, "Bearer "+jwt, map[string]any{}, &token); err != nil {
		return InstallationToken{}, err
	}
	if token.Token == "" {
		return InstallationToken{}, fmt.Errorf("GitHub returned an empty installation token")
	}
	return token, nil
}

func (c *Client) ListRepositories(ctx context.Context, installationID int64) ([]Repository, error) {
	token, err := c.CreateInstallationToken(ctx, installationID)
	if err != nil {
		return nil, err
	}

	repositories := make([]Repository, 0)
	nextPath := "/installation/repositories?per_page=100"
	for page := 0; nextPath != ""; page++ {
		if page >= 20 {
			return nil, fmt.Errorf("GitHub installation repository list exceeded 2000 entries")
		}
		var response struct {
			Repositories []Repository `json:"repositories"`
		}
		nextURL, err := c.doJSONWithNext(ctx, http.MethodGet, nextPath, "Bearer "+token.Token, nil, &response)
		if err != nil {
			return nil, err
		}
		repositories = append(repositories, response.Repositories...)
		nextPath = nextURL
	}
	return repositories, nil
}

func (c *Client) GetRepository(ctx context.Context, installationID int64, fullName string) (Repository, error) {
	fullName = strings.TrimSpace(fullName)
	parts := strings.Split(fullName, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return Repository{}, fmt.Errorf("repository must use owner/name format")
	}
	repositories, err := c.ListRepositories(ctx, installationID)
	if err != nil {
		return Repository{}, err
	}
	for _, repository := range repositories {
		if strings.EqualFold(repository.FullName, fullName) {
			return repository, nil
		}
	}
	return Repository{}, fmt.Errorf("repository %q is not available to this GitHub App installation", fullName)
}

func (c *Client) appJWT() (string, error) {
	if !c.Configured() {
		return "", ErrNotConfigured
	}
	now := c.now()
	header, err := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	claims, err := json.Marshal(map[string]any{
		"iat": now.Add(-60 * time.Second).Unix(),
		"exp": now.Add(9 * time.Minute).Unix(),
		"iss": c.appID,
	})
	if err != nil {
		return "", err
	}

	encoding := base64.RawURLEncoding
	unsigned := encoding.EncodeToString(header) + "." + encoding.EncodeToString(claims)
	digest := sha256.Sum256([]byte(unsigned))
	signature, err := rsa.SignPKCS1v15(rand.Reader, c.privateKey, crypto.SHA256, digest[:])
	if err != nil {
		return "", fmt.Errorf("sign GitHub App JWT: %w", err)
	}
	return unsigned + "." + encoding.EncodeToString(signature), nil
}

func (c *Client) doJSON(ctx context.Context, method, path, authorization string, body any, output any) error {
	_, err := c.doJSONWithNext(ctx, method, path, authorization, body, output)
	return err
}

func (c *Client) doJSONWithNext(ctx context.Context, method, path, authorization string, body any, output any) (string, error) {
	var requestBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return "", fmt.Errorf("encode GitHub request: %w", err)
		}
		requestBody = strings.NewReader(string(encoded))
	}

	requestURL := path
	if !strings.HasPrefix(requestURL, "https://") {
		if !strings.HasPrefix(requestURL, "/") {
			requestURL = "/" + requestURL
		}
		requestURL = strings.TrimRight(c.apiBase, "/") + requestURL
	}

	req, err := http.NewRequestWithContext(ctx, method, requestURL, requestBody)
	if err != nil {
		return "", fmt.Errorf("create GitHub request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", apiVersion)
	req.Header.Set("User-Agent", "DeployPilot-Control-Plane")
	req.Header.Set("Authorization", authorization)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	response, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request GitHub API: %w", err)
	}
	defer response.Body.Close()

	responseBytes, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		return "", fmt.Errorf("read GitHub response: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		message := strings.TrimSpace(string(responseBytes))
		if len(message) > 1000 {
			message = message[:1000]
		}
		return "", fmt.Errorf("GitHub API returned HTTP %d: %s", response.StatusCode, message)
	}
	if output != nil && len(responseBytes) > 0 {
		if err := json.Unmarshal(responseBytes, output); err != nil {
			return "", fmt.Errorf("decode GitHub response: %w", err)
		}
	}
	return nextPage(response.Header.Get("Link")), nil
}

func nextPage(linkHeader string) string {
	for _, part := range strings.Split(linkHeader, ",") {
		segments := strings.Split(part, ";")
		if len(segments) < 2 || !strings.Contains(segments[1], `rel="next"`) {
			continue
		}
		target := strings.TrimSpace(segments[0])
		target = strings.TrimPrefix(target, "<")
		target = strings.TrimSuffix(target, ">")
		parsed, err := url.Parse(target)
		if err != nil {
			return ""
		}
		return parsed.RequestURI()
	}
	return ""
}
