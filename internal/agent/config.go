package agent

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"time"
)

type Config struct {
	Name            string
	Hostname        string
	ControlPlaneURL string
	Token           string
	PublicHost      string
	PublicBaseURL   string
	PollInterval    time.Duration
	WorkDir         string
}

func LoadConfig() (Config, error) {
	controlPlaneURL := strings.TrimRight(strings.TrimSpace(os.Getenv("CONTROL_PLANE_URL")), "/")
	token := strings.TrimSpace(os.Getenv("AGENT_TOKEN"))
	host := strings.TrimSpace(os.Getenv("AGENT_PUBLIC_HOST"))
	publicBaseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("AGENT_PUBLIC_BASE_URL")), "/")

	if controlPlaneURL == "" || token == "" || (host == "" && publicBaseURL == "") {
		return Config{}, fmt.Errorf("CONTROL_PLANE_URL, AGENT_TOKEN and either AGENT_PUBLIC_HOST or AGENT_PUBLIC_BASE_URL are required")
	}

	parsedControlPlaneURL, err := url.Parse(controlPlaneURL)
	if err != nil || parsedControlPlaneURL.Host == "" ||
		(parsedControlPlaneURL.Scheme != "https" &&
			!(parsedControlPlaneURL.Scheme == "http" &&
				(parsedControlPlaneURL.Hostname() == "localhost" ||
					net.ParseIP(parsedControlPlaneURL.Hostname()) != nil && net.ParseIP(parsedControlPlaneURL.Hostname()).IsLoopback()))) {
		return Config{}, fmt.Errorf("CONTROL_PLANE_URL must use HTTPS (HTTP only for loopback)")
	}

	if host != "" {
		host = strings.TrimPrefix(strings.TrimPrefix(host, "https://"), "http://")
		if strings.ContainsAny(host, "/?#@ \t\r\n") ||
			strings.Contains(host, ":") && net.ParseIP(strings.Trim(host, "[]")) == nil {
			return Config{}, fmt.Errorf("AGENT_PUBLIC_HOST must be a hostname or IP without a port")
		}
	}

	if publicBaseURL != "" {
		parsedBaseURL, err := url.Parse(publicBaseURL)
		if err != nil || parsedBaseURL.Scheme != "https" || parsedBaseURL.Hostname() == "" ||
			parsedBaseURL.User != nil || parsedBaseURL.Port() != "" ||
			(parsedBaseURL.Path != "" && parsedBaseURL.Path != "/") ||
			parsedBaseURL.RawQuery != "" || parsedBaseURL.Fragment != "" {
			return Config{}, fmt.Errorf("AGENT_PUBLIC_BASE_URL must be an HTTPS origin without a port, path, query or fragment")
		}
	}

	pollInterval := 5 * time.Second
	if raw := os.Getenv("AGENT_POLL_INTERVAL"); raw != "" {
		value, err := time.ParseDuration(raw)
		if err != nil || value < time.Second || value > time.Minute {
			return Config{}, fmt.Errorf("AGENT_POLL_INTERVAL must be 1s to 1m")
		}
		pollInterval = value
	}

	name := strings.TrimSpace(os.Getenv("AGENT_NAME"))
	hostname, _ := os.Hostname()
	if name == "" {
		name = hostname
	}

	workDir := strings.TrimSpace(os.Getenv("AGENT_WORK_DIR"))
	if workDir == "" {
		workDir = os.TempDir()
	}
	if err := os.MkdirAll(workDir, 0o700); err != nil {
		return Config{}, fmt.Errorf("create agent work directory: %w", err)
	}

	return Config{
		Name:            name,
		Hostname:        hostname,
		ControlPlaneURL: controlPlaneURL,
		Token:           token,
		PublicHost:      host,
		PublicBaseURL:   publicBaseURL,
		PollInterval:    pollInterval,
		WorkDir:         workDir,
	}, nil
}
