package runtime

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/StephenQiu30/code-ark/internal/catalog"
	"github.com/StephenQiu30/code-ark/internal/probe"
)

// Manager manages service templates, .env generation, and Docker Compose lifecycle.
type Manager struct {
	DataDir     string
	ServicesDir string
	ServicesFS  fs.FS
}

// ServiceStatus describes the current runtime and probe state of one service.
type ServiceStatus struct {
	Service    catalog.ServiceSpec `json:"service"`
	Prepared   bool                `json:"prepared"`
	HasEnv     bool                `json:"hasEnv"`
	Running    bool                `json:"running"`
	Containers []string            `json:"containers,omitempty"`
	Probe      probe.Result        `json:"probe"`
}

// NewManager creates a Manager using CODEARK_HOME (or ~/.code-ark).
// When servicesDir is empty, templates are read from embeddedFS if provided,
// or from ./services when running inside the repository.
func NewManager(dataDir, servicesDir string, embeddedFS fs.FS) (*Manager, error) {
	if dataDir == "" {
		if env := os.Getenv("CODEARK_HOME"); env != "" {
			dataDir = env
		} else {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, fmt.Errorf("resolve home dir: %w", err)
			}
			dataDir = filepath.Join(home, ".code-ark")
		}
	}
	if servicesDir == "" && embeddedFS == nil {
		if wd, err := os.Getwd(); err == nil {
			cand := filepath.Join(wd, "services")
			if info, err := os.Stat(cand); err == nil && info.IsDir() {
				servicesDir = cand
			}
		}
	}
	return &Manager{DataDir: dataDir, ServicesDir: servicesDir, ServicesFS: embeddedFS}, nil
}

// ServiceDir returns the runtime directory for a service inside DataDir.
func (m *Manager) ServiceDir(svc catalog.ServiceSpec) string {
	return filepath.Join(m.DataDir, "services", svc.DirName)
}

// Prepare copies template files (preserving any existing .env) and generates .env if missing.
func (m *Manager) Prepare(svc catalog.ServiceSpec) (string, error) {
	dst := m.ServiceDir(svc)
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return "", err
	}

	switch {
	case m.ServicesDir != "":
		src := filepath.Join(m.ServicesDir, svc.DirName)
		if info, err := os.Stat(src); err == nil && info.IsDir() {
			if err := copyTemplateFS(os.DirFS(src), ".", dst); err != nil {
				return "", fmt.Errorf("copy template %s: %w", svc.ID, err)
			}
		}
	case m.ServicesFS != nil:
		sub, err := fs.Sub(m.ServicesFS, filepath.ToSlash(filepath.Join("services", svc.DirName)))
		if err != nil {
			return "", fmt.Errorf("open embedded template %s: %w", svc.ID, err)
		}
		if err := copyTemplateFS(sub, ".", dst); err != nil {
			return "", fmt.Errorf("copy embedded template %s: %w", svc.ID, err)
		}
	}

	if svc.NeedsEnv {
		envPath := filepath.Join(dst, ".env")
		if _, err := os.Stat(envPath); os.IsNotExist(err) {
			if err := generateEnv(svc, filepath.Join(dst, ".env.example"), envPath); err != nil {
				return "", fmt.Errorf("generate .env for %s: %w", svc.ID, err)
			}
		}
	}

	return dst, nil
}

// Up prepares and starts target services/scenes in dependency order, then runs native probes.
func (m *Manager) Up(ctx context.Context, targets []string, waitProbe bool) ([]probe.Result, error) {
	ordered, err := catalog.ResolveOrder(targets)
	if err != nil {
		return nil, err
	}
	var results []probe.Result
	for _, svc := range ordered {
		dir, err := m.Prepare(svc)
		if err != nil {
			return results, err
		}
		if err := runCompose(ctx, dir, "up", "-d"); err != nil {
			return results, fmt.Errorf("start %s: %w", svc.ID, err)
		}
		var res probe.Result
		if waitProbe {
			pctx, cancel := context.WithTimeout(ctx, 60*time.Second)
			res = probe.WaitReady(pctx, svc)
			cancel()
		} else {
			res = probe.Check(ctx, svc)
		}
		results = append(results, res)
	}
	return results, nil
}

// Stop stops target services/scenes without removing containers or volumes.
func (m *Manager) Stop(ctx context.Context, targets []string) error {
	ordered, err := catalog.ResolveOrder(targets)
	if err != nil {
		return err
	}
	for i := len(ordered) - 1; i >= 0; i-- {
		dir := m.ServiceDir(ordered[i])
		if _, err := os.Stat(filepath.Join(dir, "docker-compose.yml")); os.IsNotExist(err) {
			continue
		}
		if err := runCompose(ctx, dir, "stop"); err != nil {
			return fmt.Errorf("stop %s: %w", ordered[i].ID, err)
		}
	}
	return nil
}

// Down removes containers and networks for target services/scenes while preserving volumes/data.
func (m *Manager) Down(ctx context.Context, targets []string) error {
	ordered, err := catalog.ResolveOrder(targets)
	if err != nil {
		return err
	}
	for i := len(ordered) - 1; i >= 0; i-- {
		dir := m.ServiceDir(ordered[i])
		if _, err := os.Stat(filepath.Join(dir, "docker-compose.yml")); os.IsNotExist(err) {
			continue
		}
		if err := runCompose(ctx, dir, "down"); err != nil {
			return fmt.Errorf("down %s: %w", ordered[i].ID, err)
		}
	}
	return nil
}

// Status returns runtime and probe status for all 17 services.
func (m *Manager) Status(ctx context.Context) []ServiceStatus {
	all := catalog.ListServices()
	out := make([]ServiceStatus, 0, len(all))
	for _, svc := range all {
		dir := m.ServiceDir(svc)
		_, composeErr := os.Stat(filepath.Join(dir, "docker-compose.yml"))
		_, envErr := os.Stat(filepath.Join(dir, ".env"))
		prepared := composeErr == nil
		st := ServiceStatus{
			Service:  svc,
			Prepared: prepared,
			HasEnv:   envErr == nil,
			Probe:    probe.Check(ctx, svc),
		}
		if prepared {
			if names, running := composePS(ctx, dir); running {
				st.Running = true
				st.Containers = names
			}
		}
		out = append(out, st)
	}
	return out
}

// Logs returns recent docker compose logs for a single service.
func (m *Manager) Logs(ctx context.Context, serviceID string, tail int) (string, error) {
	svc, ok := catalog.FindService(serviceID)
	if !ok {
		return "", fmt.Errorf("unknown service %q", serviceID)
	}
	dir := m.ServiceDir(svc)
	if _, err := os.Stat(filepath.Join(dir, "docker-compose.yml")); os.IsNotExist(err) {
		return "", fmt.Errorf("service %q is not initialized in %s", serviceID, dir)
	}
	cmd := exec.CommandContext(ctx, "docker", "compose", "logs", "--no-color", fmt.Sprintf("--tail=%d", tail))
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("docker compose logs: %w", err)
	}
	return string(out), nil
}

func runCompose(ctx context.Context, dir string, args ...string) error {
	fullArgs := append([]string{"compose"}, args...)
	cmd := exec.CommandContext(ctx, "docker", fullArgs...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func composePS(ctx context.Context, dir string) ([]string, bool) {
	cctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, "docker", "compose", "ps", "--format", "json")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil || len(strings.TrimSpace(string(out))) == 0 {
		return nil, false
	}
	var names []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		var row struct {
			Name  string `json:"Name"`
			State string `json:"State"`
		}
		if err := json.Unmarshal([]byte(line), &row); err == nil && strings.EqualFold(row.State, "running") {
			names = append(names, row.Name)
		}
	}
	return names, len(names) > 0
}

func copyTemplateFS(srcFS fs.FS, root, dst string) error {
	return fs.WalkDir(srcFS, root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == "." {
			return nil
		}
		base := filepath.Base(path)
		// Never copy or overwrite user runtime .env or local data/log dirs.
		if base == ".env" || base == "data" || base == "logs" || strings.HasSuffix(base, "-data") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, filepath.FromSlash(path))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := fs.ReadFile(srcFS, path)
		if err != nil {
			return err
		}
		perm := fs.FileMode(0o644)
		if strings.HasSuffix(base, ".sh") {
			perm = 0o755
		}
		return os.WriteFile(target, data, perm)
	})
}

func generateEnv(svc catalog.ServiceSpec, examplePath, envPath string) error {
	rules := make(map[string]catalog.EnvRule, len(svc.EnvRules))
	for _, r := range svc.EnvRules {
		rules[r.Key] = r
	}

	var lines []string
	seen := map[string]bool{}
	if raw, err := os.ReadFile(examplePath); err == nil {
		for _, line := range strings.Split(string(raw), "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") || !strings.Contains(line, "=") {
				lines = append(lines, line)
				continue
			}
			k, v, _ := strings.Cut(line, "=")
			key := strings.TrimSpace(k)
			seen[key] = true
			if rule, ok := rules[key]; ok {
				lines = append(lines, fmt.Sprintf("%s=%s", key, evalRule(rule)))
			} else if isPlaceholder(v) {
				lines = append(lines, fmt.Sprintf("%s=%s", key, randomHex(12)))
			} else {
				lines = append(lines, line)
			}
		}
	}

	for _, r := range svc.EnvRules {
		if !seen[r.Key] {
			lines = append(lines, fmt.Sprintf("%s=%s", r.Key, evalRule(r)))
		}
	}

	content := strings.TrimRight(strings.Join(lines, "\n"), "\n") + "\n"
	return os.WriteFile(envPath, []byte(content), 0o600)
}

func isPlaceholder(v string) bool {
	low := strings.ToLower(strings.TrimSpace(v))
	return strings.Contains(low, "your_") || strings.Contains(low, "change_me") || strings.Contains(low, "changeme")
}

func evalRule(r catalog.EnvRule) string {
	switch r.Kind {
	case "literal":
		return r.Default
	case "base64_32":
		buf := make([]byte, 32)
		_, _ = rand.Read(buf)
		return base64.StdEncoding.EncodeToString(buf)
	case "hex_32":
		return randomHex(16)
	default:
		return randomHex(12)
	}
}

func randomHex(nBytes int) string {
	buf := make([]byte, nBytes)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
