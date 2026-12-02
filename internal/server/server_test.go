package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/StephenQiu30/code-ark/internal/runtime"
)

func TestHealthAndCatalogEndpoints(t *testing.T) {
	mgr, err := runtime.NewManager(t.TempDir(), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	web := fstest.MapFS{
		"index.html": {Data: []byte("<html>Code Ark</html>")},
	}
	h := NewHandler(mgr, web)

	req := httptest.NewRequest(http.MethodGet, "/api/catalog", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var payload struct {
		Services []any `json:"services"`
		Scenes   []any `json:"scenes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Services) != 18 || len(payload.Scenes) != 7 {
		t.Fatalf("unexpected catalog counts: %d services, %d scenes", len(payload.Services), len(payload.Scenes))
	}

	rootReq := httptest.NewRequest(http.MethodGet, "/", nil)
	rootRec := httptest.NewRecorder()
	h.ServeHTTP(rootRec, rootReq)
	if rootRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /, got %d", rootRec.Code)
	}
}
