package probe

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/StephenQiu30/code-ark/internal/catalog"
)

// Result represents the outcome of a lightweight native probe.
type Result struct {
	ServiceID string `json:"serviceId"`
	Ready     bool   `json:"ready"`
	Detail    string `json:"detail"`
}

// Check runs a single native probe for the given service.
func Check(ctx context.Context, svc catalog.ServiceSpec) Result {
	switch svc.ProbeKind {
	case catalog.ProbeRedis:
		return checkRedis(ctx, svc.ID, svc.ProbeTarget)
	case catalog.ProbeHTTP:
		return checkHTTP(ctx, svc.ID, svc.ProbeTarget)
	default:
		return checkTCP(ctx, svc.ID, svc.ProbeTarget)
	}
}

// WaitReady polls the probe until it succeeds or ctx is cancelled.
func WaitReady(ctx context.Context, svc catalog.ServiceSpec) Result {
	ticker := time.NewTicker(1500 * time.Millisecond)
	defer ticker.Stop()

	for {
		res := Check(ctx, svc)
		if res.Ready {
			return res
		}
		select {
		case <-ctx.Done():
			return Result{ServiceID: svc.ID, Ready: false, Detail: fmt.Sprintf("等待就绪超时: %s", res.Detail)}
		case <-ticker.C:
		}
	}
}

func checkTCP(ctx context.Context, id, addr string) Result {
	d := net.Dialer{Timeout: 2 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return Result{ServiceID: id, Ready: false, Detail: err.Error()}
	}
	_ = conn.Close()
	return Result{ServiceID: id, Ready: true, Detail: "TCP 端口连通"}
}

func checkRedis(ctx context.Context, id, addr string) Result {
	d := net.Dialer{Timeout: 2 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return Result{ServiceID: id, Ready: false, Detail: err.Error()}
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := conn.Write([]byte("*1\r\n$4\r\nPING\r\n")); err != nil {
		return Result{ServiceID: id, Ready: false, Detail: err.Error()}
	}
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return Result{ServiceID: id, Ready: false, Detail: err.Error()}
	}
	if strings.HasPrefix(line, "+PONG") {
		return Result{ServiceID: id, Ready: true, Detail: "Redis PONG"}
	}
	return Result{ServiceID: id, Ready: false, Detail: strings.TrimSpace(line)}
}

func checkHTTP(ctx context.Context, id, url string) Result {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Result{ServiceID: id, Ready: false, Detail: err.Error()}
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return Result{ServiceID: id, Ready: false, Detail: err.Error()}
	}
	_ = resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 500 {
		return Result{ServiceID: id, Ready: true, Detail: fmt.Sprintf("HTTP %d", resp.StatusCode)}
	}
	return Result{ServiceID: id, Ready: false, Detail: fmt.Sprintf("HTTP %d", resp.StatusCode)}
}
