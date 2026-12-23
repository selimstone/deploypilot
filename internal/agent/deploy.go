package agent

import (
 "context"
 "errors"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "strconv"
 "strings"
 "time"
)

type DeploymentTask struct {
 DeploymentID string `json:"deployment_id"`
 ProjectID string `json:"project_id"`
 RepositoryURL string `json:"repository_url"`
 CommitSHA string `json:"commit_sha"`
 ContainerPort int `json:"container_port"`
 HostPort int `json:"host_port"`
 HealthCheckPath string `json:"health_check_path"`
 GitHubInstallationID int64 `json:"github_installation_id"`
 ImageRef string `json:"image_ref"`
}
type RollbackTask struct {
 DeploymentID string `json:"deployment_id"`
 ProjectID string `json:"project_id"`
 TargetImageRef string `json:"target_image_ref"`
 TargetContainerName string `json:"target_container_name"`
 ContainerPort int `json:"container_port"`
 HostPort int `json:"host_port"`
 HealthCheckPath string `json:"health_check_path"`
}

var (
 idRE = regexp.MustCompile("(?i)^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$")
 shaRE = regexp.MustCompile("(?i)^[a-f0-9]{7,64}$")
 imageRE = regexp.MustCompile("^[a-z0-9][a-z0-9._/-]*:[a-z0-9][a-z0-9._-]*$")
 containerRE = regexp.MustCompile("^dp-[a-f0-9]{12}$")
)

func (c *Client) Deploy(ctx context.Context, taskID string, p DeploymentTask, gitToken string) (map[string]any, error) {
 if !idRE.MatchString(p.ProjectID) || !idRE.MatchString(p.DeploymentID) || !shaRE.MatchString(p.CommitSHA) || !validRepo(p.RepositoryURL) || !imageRE.MatchString(p.ImageRef) || p.ContainerPort < 1 || p.ContainerPort > 65535 || p.HostPort < 0 || p.HostPort > 65535 || !strings.HasPrefix(p.HealthCheckPath, "/") || strings.Contains(p.HealthCheckPath, "..") {
  return nil, fmt.Errorf("invalid deployment task configuration")
 }
 if p.GitHubInstallationID < 0 || (p.GitHubInstallationID > 0 && !validGitHubToken(gitToken)) || (p.GitHubInstallationID == 0 && gitToken != "") {
  return nil, fmt.Errorf("invalid GitHub installation credential for deployment")
 }
 c.event(ctx, taskID, "", "info", "Preparing source checkout")
 dir, err := os.MkdirTemp(c.cfg.WorkDir, "deploypilot-")
 if err != nil { return nil, err }
 defer os.RemoveAll(dir)
 taskCtx, cancel := context.WithTimeout(ctx, 25*time.Minute)
 defer cancel()

 gitAuthDir := ""
 gitEnv := []string{"GIT_TERMINAL_PROMPT=0"}
 if gitToken != "" {
  gitAuthDir, err = os.MkdirTemp(c.cfg.WorkDir, "deploypilot-git-auth-")
  if err != nil { return nil, fmt.Errorf("create temporary Git credential directory: %w", err) }
  defer os.RemoveAll(gitAuthDir)
  if err := os.Chmod(gitAuthDir, 0o700); err != nil { return nil, fmt.Errorf("secure temporary Git credential directory: %w", err) }
  credentials := "https://x-access-token:" + gitToken + "@github.com\n"
  credentialsPath := filepath.Join(gitAuthDir, ".git-credentials")
  if err := os.WriteFile(credentialsPath, []byte(credentials), 0o600); err != nil {
   return nil, fmt.Errorf("write temporary Git credentials: %w", err)
  }
  gitEnv = append(gitEnv,
   "HOME="+gitAuthDir,
   "GIT_CONFIG_NOSYSTEM=1",
   "GIT_CONFIG_COUNT=1",
   "GIT_CONFIG_KEY_0=credential.helper",
   "GIT_CONFIG_VALUE_0=store",
  )
 }

 if out, err := runWithEnv(taskCtx, "", gitEnv, "git", "clone", "--depth=1", p.RepositoryURL, dir); err != nil {
  return nil, cmdErr("git clone", out, err)
 }
 if out, err := runWithEnv(taskCtx, dir, gitEnv, "git", "fetch", "--depth=1", "origin", p.CommitSHA); err != nil {
  return nil, cmdErr("git fetch", out, err)
 }
 if gitAuthDir != "" {
  if err := os.RemoveAll(gitAuthDir); err != nil {
   return nil, fmt.Errorf("remove temporary Git credentials: %w", err)
  }
  gitAuthDir = ""
 }
 if out, err := run(taskCtx, dir, "git", "checkout", "--detach", p.CommitSHA); err != nil { return nil, cmdErr("git checkout", out, err) }
 if st, err := os.Stat(filepath.Join(dir, "Dockerfile")); err != nil || st.IsDir() { return nil, fmt.Errorf("repository root Dockerfile is required") }
 c.event(taskCtx, taskID, "", "info", "Building Docker image")
 if out, err := run(taskCtx, dir, "docker", "build", "--pull", "-t", p.ImageRef, "."); err != nil { return nil, cmdErr("docker build", out, err) }
 c.event(taskCtx, taskID, "built", "info", "Docker image built successfully")
 old, err := projectContainers(taskCtx, p.ProjectID)
 if err != nil { return nil, err }
 if err = stop(taskCtx, old); err != nil {
  if restoreErr := restartContainers(old); restoreErr != nil {
   return nil, errors.Join(err, fmt.Errorf("restart previous containers: %w", restoreErr))
  }
  return nil, err
 }
 name := "dp-" + strings.ReplaceAll(p.DeploymentID, "-", "")[:12]
 args := []string{"run", "-d", "--name", name, "--restart", "unless-stopped", "--label", "com.deploypilot.project_id=" + p.ProjectID, "--label", "com.deploypilot.deployment_id=" + p.DeploymentID}
 c.event(taskCtx, taskID, "deploying", "info", "Replacing project container")
 if p.HostPort == 0 { args = append(args, "-p", fmt.Sprintf("0.0.0.0::%d", p.ContainerPort)) } else { args = append(args, "-p", fmt.Sprintf("0.0.0.0:%d:%d", p.HostPort, p.ContainerPort)) }
 args = append(args, p.ImageRef)
 if out, err := run(taskCtx, "", "docker", args...); err != nil {
  deployErr := cmdErr("docker run", out, err)
  if restoreErr := restartContainers(old); restoreErr != nil {
   return nil, errors.Join(deployErr, fmt.Errorf("restart previous containers: %w", restoreErr))
  }
  return nil, deployErr
 }
 port := p.HostPort
 if port == 0 {
  port, err = getPort(taskCtx, name, p.ContainerPort)
  if err != nil {
   cleanupErr := restore(name, old)
   if cleanupErr != nil {
    return nil, errors.Join(err, fmt.Errorf("deployment cleanup failed: %w", cleanupErr))
   }
   return nil, err
  }
 }
 if err = health(taskCtx, port, p.HealthCheckPath, 90*time.Second); err != nil {
  cleanupErr := restore(name, old)
  if cleanupErr != nil {
   return nil, errors.Join(fmt.Errorf("health check failed: %w", err), fmt.Errorf("deployment cleanup failed: %w", cleanupErr))
  }
  return nil, fmt.Errorf("health check failed; previous container restarted: %w", err)
 }
 public := publicURL(c.cfg.PublicHost, port)
 c.event(taskCtx, taskID, "deploying", "info", "Health check passed; application is available at " + public)
 return map[string]any{"image_ref": p.ImageRef, "container_name": name, "public_url": public}, nil
}

func (c *Client) Rollback(ctx context.Context, taskID string, p RollbackTask) (map[string]any, error) {
 if !idRE.MatchString(p.ProjectID) || !idRE.MatchString(p.DeploymentID) || !imageRE.MatchString(p.TargetImageRef) || !containerRE.MatchString(p.TargetContainerName) || p.ContainerPort < 1 || p.ContainerPort > 65535 || p.HostPort < 0 || p.HostPort > 65535 || !strings.HasPrefix(p.HealthCheckPath, "/") || strings.Contains(p.HealthCheckPath, "..") {
  return nil, fmt.Errorf("invalid rollback task")
 }
 c.event(ctx, taskID, "rolling_back", "warn", "Restoring previous healthy container")
 current, err := projectContainers(ctx, p.ProjectID)
 if err != nil { return nil, err }
 if err = stop(ctx, current); err != nil {
  if restoreErr := restartContainers(current); restoreErr != nil {
   return nil, errors.Join(err, fmt.Errorf("restart current containers: %w", restoreErr))
  }
  return nil, err
 }
 if out, err := run(ctx, "", "docker", "start", p.TargetContainerName); err != nil {
  rollbackErr := cmdErr("docker start rollback target", out, err)
  if restoreErr := recoverRollback(p.TargetContainerName, current); restoreErr != nil {
   return nil, errors.Join(rollbackErr, fmt.Errorf("restart current containers: %w", restoreErr))
  }
  return nil, rollbackErr
 }
 port := p.HostPort
 if port == 0 {
  port, err = getPort(ctx, p.TargetContainerName, p.ContainerPort)
  if err != nil {
   if restoreErr := recoverRollback(p.TargetContainerName, current); restoreErr != nil {
    return nil, errors.Join(err, fmt.Errorf("restore active deployment: %w", restoreErr))
   }
   return nil, err
  }
 }
 if err = health(ctx, port, p.HealthCheckPath, 60*time.Second); err != nil {
  if restoreErr := recoverRollback(p.TargetContainerName, current); restoreErr != nil {
   return nil, errors.Join(err, fmt.Errorf("restore active deployment: %w", restoreErr))
  }
  return nil, err
 }
 public := publicURL(c.cfg.PublicHost, port)
 c.event(ctx, taskID, "rolling_back", "info", "Previous container passed health check")
 return map[string]any{"image_ref": p.TargetImageRef, "container_name": p.TargetContainerName, "public_url": public}, nil
}

func run(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
 return runWithEnv(ctx, dir, nil, name, args...)
}

func runWithEnv(ctx context.Context, dir string, extraEnv []string, name string, args ...string) ([]byte, error) {
 cmd := exec.CommandContext(ctx, name, args...)
 if dir != "" { cmd.Dir = dir }
 if len(extraEnv) > 0 {
  overrides := make(map[string]string, len(extraEnv))
  for _, entry := range extraEnv {
   key, value, ok := strings.Cut(entry, "=")
   if ok && key != "" { overrides[key] = value }
  }
  env := make([]string, 0, len(os.Environ())+len(overrides))
  for _, entry := range os.Environ() {
   key, _, ok := strings.Cut(entry, "=")
   if ok {
    if _, replace := overrides[key]; replace { continue }
   }
   env = append(env, entry)
  }
  for key, value := range overrides { env = append(env, key+"="+value) }
  cmd.Env = env
 }
 out, err := cmd.CombinedOutput()
 if len(out) > 24000 { out = out[len(out)-24000:] }
 return out, err
}

// GitHub installation tokens can be either the legacy opaque format or the
// newer stateless JWT format (about 520 characters, with dots). Treat them
// as opaque credentials: validate only the documented prefix, a safe
// credential alphabet, and a generous upper bound for HTTP/header handling.
func validGitHubToken(token string) bool {
 if len(token) < 40 || len(token) > 8192 || !strings.HasPrefix(token, "ghs_") {
  return false
 }
 for i := 0; i < len(token); i++ {
  ch := token[i]
  if !(ch >= 'a' && ch <= 'z') && !(ch >= 'A' && ch <= 'Z') &&
   !(ch >= '0' && ch <= '9') && ch != '_' && ch != '-' && ch != '.' {
   return false
  }
 }
 return true
}
func cmdErr(name string, out []byte, err error) error { return fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(out))) }
func projectContainers(ctx context.Context, id string) ([]string, error) {
 out, err := run(ctx, "", "docker", "ps", "-q", "--filter", "label=com.deploypilot.project_id="+id)
 if err != nil { return nil, cmdErr("docker ps", out, err) }
 values := strings.Split(strings.TrimSpace(string(out)), "\n")
 result := make([]string, 0, len(values))
 for _, value := range values { if value = strings.TrimSpace(value); value != "" { result = append(result, value) } }
 return result, nil
}
func stop(ctx context.Context, ids []string) error { for _, id := range ids { if out, err := run(ctx, "", "docker", "stop", "--time", "10", id); err != nil { return cmdErr("docker stop", out, err) } }; return nil }
func start(ctx context.Context, ids []string) error { for _, id := range ids { if out, err := run(ctx, "", "docker", "start", id); err != nil { return cmdErr("docker start", out, err) } }; return nil }
// Cleanup uses an independent bounded context so a canceled or expired deployment
// task cannot prevent recovery of the previously running containers.
func restartContainers(ids []string) error {
 ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
 defer cancel()
 return start(ctx, ids)
}

func restore(name string, old []string) error {
 ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
 defer cancel()
 var cleanupErr error
 if out, err := run(ctx, "", "docker", "rm", "-f", name); err != nil {
  cleanupErr = errors.Join(cleanupErr, cmdErr("docker remove failed deployment container", out, err))
 }
 if err := start(ctx, old); err != nil {
  cleanupErr = errors.Join(cleanupErr, fmt.Errorf("restart previous containers: %w", err))
 }
 return cleanupErr
}

func recoverRollback(target string, current []string) error {
 ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
 defer cancel()
 _, _ = run(ctx, "", "docker", "stop", target)
 return start(ctx, current)
}
func getPort(ctx context.Context, name string, containerPort int) (int, error) {
 out, err := run(ctx, "", "docker", "port", name, fmt.Sprintf("%d/tcp", containerPort))
 if err != nil { return 0, cmdErr("docker port", out, err) }
 for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") { _, portText, splitErr := net.SplitHostPort(strings.TrimSpace(line)); if splitErr == nil { port, parseErr := strconv.Atoi(portText); if parseErr == nil && port > 0 && port <= 65535 { return port, nil } } }
 return 0, fmt.Errorf("Docker did not report a published port")
}
func health(ctx context.Context, port int, path string, timeout time.Duration) error {
 client := &http.Client{Timeout: 3*time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
 target := fmt.Sprintf("http://127.0.0.1:%d%s", port, path)
 deadline := time.Now().Add(timeout)
 var last error
 for time.Now().Before(deadline) {
  req, _ := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
  resp, err := client.Do(req)
  if err == nil { _, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096)); _ = resp.Body.Close(); if resp.StatusCode >= 200 && resp.StatusCode < 300 { return nil }; last = fmt.Errorf("health endpoint returned HTTP %d", resp.StatusCode) } else { last = err }
  select { case <-ctx.Done(): return ctx.Err(); case <-time.After(2*time.Second): }
 }
 if last == nil { last = fmt.Errorf("health check timed out") }
 return last
}
func publicURL(host string, port int) string {
 ip := net.ParseIP(strings.Trim(host, "[]"))
 if ip != nil && strings.Contains(host, ":") { return "http://[" + ip.String() + "]:" + strconv.Itoa(port) }
 return "http://" + net.JoinHostPort(host, strconv.Itoa(port))
}
func validRepo(raw string) bool {
 u, err := url.ParseRequestURI(raw)
 if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "github.com") || u.User != nil || u.RawQuery != "" || u.Fragment != "" { return false }
 parts := strings.Split(strings.Trim(u.Path, "/"), "/")
 return len(parts) == 2 && parts[0] != "" && parts[1] != ""
}
