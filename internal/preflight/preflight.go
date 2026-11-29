package preflight

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"time"
)

// PortStatus reports whether a local loopback port is available.
type PortStatus struct {
	Port      int  `json:"port"`
	Available bool `json:"available"`
}

// Report summarizes local Docker, Compose, and port readiness.
type Report struct {
	DockerReady    bool         `json:"dockerReady"`
	DockerVersion  string       `json:"dockerVersion,omitempty"`
	ComposeReady   bool         `json:"composeReady"`
	ComposeVersion string       `json:"composeVersion,omitempty"`
	Issues         []string     `json:"issues,omitempty"`
	Ports          []PortStatus `json:"ports,omitempty"`
}

// Check inspects local Docker daemon, Compose v2, and optional ports.
func Check(ctx context.Context, ports []int) Report {
	var rep Report

	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if out, err := exec.CommandContext(cctx, "docker", "info", "--format", "{{.ServerVersion}}").CombinedOutput(); err == nil {
		rep.DockerReady = true
		rep.DockerVersion = strings.TrimSpace(string(out))
	} else {
		rep.Issues = append(rep.Issues, fmt.Sprintf("Docker 不可用或未启动: %v", err))
	}

	if out, err := exec.CommandContext(cctx, "docker", "compose", "version", "--short").CombinedOutput(); err == nil {
		rep.ComposeReady = true
		rep.ComposeVersion = strings.TrimSpace(string(out))
	} else {
		rep.Issues = append(rep.Issues, fmt.Sprintf("Docker Compose v2 不可用: %v", err))
	}

	for _, p := range ports {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
		avail := err == nil
		if ln != nil {
			_ = ln.Close()
		}
		rep.Ports = append(rep.Ports, PortStatus{Port: p, Available: avail})
	}

	return rep
}
