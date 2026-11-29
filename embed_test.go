package codeark

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/StephenQiu30/code-ark/internal/catalog"
)

func TestServicesFSExcludesSecretsAndData(t *testing.T) {
	for _, svc := range catalog.ListServices() {
		composePath := "services/" + svc.DirName + "/docker-compose.yml"
		if _, err := fs.Stat(ServicesFS, composePath); err != nil {
			t.Fatalf("missing embedded compose file %s: %v", composePath, err)
		}
	}

	err := fs.WalkDir(ServicesFS, "services", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if name == ".env" || name == "data" || name == "logs" || strings.HasSuffix(name, "-data") {
			t.Fatalf("forbidden runtime artifact embedded: %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
