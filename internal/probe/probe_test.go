package probe

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/StephenQiu30/code-ark/internal/catalog"
)

func TestHTTPAndTCPProbes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	res := Check(context.Background(), catalog.ServiceSpec{
		ID:          "test-http",
		ProbeKind:   catalog.ProbeHTTP,
		ProbeTarget: srv.URL,
	})
	if !res.Ready {
		t.Fatalf("expected HTTP probe ready, got %+v", res)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	tcpRes := Check(context.Background(), catalog.ServiceSpec{
		ID:          "test-tcp",
		ProbeKind:   catalog.ProbeTCP,
		ProbeTarget: ln.Addr().String(),
	})
	if !tcpRes.Ready {
		t.Fatalf("expected TCP probe ready, got %+v", tcpRes)
	}
}
