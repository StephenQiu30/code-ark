package runtime

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/StephenQiu30/code-ark/internal/catalog"
)

func TestPreparePreservesExistingEnvAndGeneratesMissing(t *testing.T) {
	tmp := t.TempDir()
	svcDir := filepath.Join(tmp, "services-src", "nacos-start-local")
	if err := os.MkdirAll(svcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(svcDir, "docker-compose.yml"), []byte("services: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(svcDir, ".env.example"), []byte("NACOS_AUTH_TOKEN=your_token\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	mgr, err := NewManager(filepath.Join(tmp, "data"), filepath.Join(tmp, "services-src"), nil)
	if err != nil {
		t.Fatal(err)
	}
	svc, _ := catalog.FindService("nacos")
	dir, err := mgr.Prepare(svc)
	if err != nil {
		t.Fatalf("Prepare error = %v", err)
	}

	envBytes, err := os.ReadFile(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatalf("read generated .env: %v", err)
	}
	if strings.Contains(string(envBytes), "your_token") {
		t.Fatalf("expected placeholder to be replaced, got %s", envBytes)
	}

	// Ensure existing .env is never overwritten.
	custom := "NACOS_AUTH_TOKEN=keep-user-secret\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(custom), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.Prepare(svc); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, ".env"))
	if string(after) != custom {
		t.Fatalf("expected existing .env preserved, got %s", after)
	}
}
