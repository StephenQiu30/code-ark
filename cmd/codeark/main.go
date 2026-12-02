package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/StephenQiu30/code-ark"
	"github.com/StephenQiu30/code-ark/internal/catalog"
	"github.com/StephenQiu30/code-ark/internal/preflight"
	"github.com/StephenQiu30/code-ark/internal/runtime"
	"github.com/StephenQiu30/code-ark/internal/server"
)

//go:embed all:dist
var embeddedWeb embed.FS

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "codeark: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cmd := "serve"
	if len(args) > 0 && args[0] != "" && args[0][0] != '-' {
		cmd = args[0]
		args = args[1:]
	}

	switch cmd {
	case "help", "-h", "--help":
		printUsage()
		return nil
	case "list":
		return cmdList()
	case "preflight":
		return cmdPreflight(ctx)
	case "up":
		return cmdUp(ctx, args)
	case "stop":
		return cmdStop(ctx, args)
	case "down":
		return cmdDown(ctx, args)
	case "status":
		return cmdStatus(ctx, args)
	case "logs":
		return cmdLogs(ctx, args)
	case "serve":
		return cmdServe(ctx, args)
	default:
		printUsage()
		return fmt.Errorf("unknown command %q", cmd)
	}
}

func printUsage() {
	fmt.Println(`Code Ark · 本地开发环境一键启动工具箱

用法:
  codeark [serve] [--addr 127.0.0.1:1231]   启动内置 Web 控制台与 API
  codeark list                              列出所有服务与场景预设
  codeark preflight                         检查 Docker、Compose v2 与默认端口占用
  codeark up <service|scene>...             按依赖顺序准备 .env、启动服务并探测就绪
  codeark stop <service|scene>...           停止服务（保留容器与数据）
  codeark down <service|scene>...           移除容器与网络（保留持久化数据）
  codeark status                            查看服务运行状态与探针结果
  codeark logs <service>                    查看指定服务最近日志`)
}

func cmdList() error {
	scenes := catalog.ListScenes()
	services := catalog.ListServices()
	fmt.Printf("== 场景预设 (%d) ==\n", len(scenes))
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	for _, sc := range scenes {
		fmt.Fprintf(w, "  %s\t%s\t%v\n", sc.ID, sc.Name, sc.Services)
	}
	_ = w.Flush()

	fmt.Printf("\n== 服务目录 (%d) ==\n", len(services))
	for _, s := range services {
		fmt.Fprintf(w, "  %s\t%s\t%s\tports=%v\n", s.ID, s.Category, s.Name, s.Ports)
	}
	return w.Flush()
}

func cmdPreflight(ctx context.Context) error {
	var ports []int
	for _, s := range catalog.ListServices() {
		ports = append(ports, s.Ports...)
	}
	rep := preflight.Check(ctx, ports)
	fmt.Printf("Docker:   ready=%v version=%s\n", rep.DockerReady, rep.DockerVersion)
	fmt.Printf("Compose:  ready=%v version=%s\n", rep.ComposeReady, rep.ComposeVersion)
	for _, issue := range rep.Issues {
		fmt.Printf("问题:     %s\n", issue)
	}
	for _, p := range rep.Ports {
		if !p.Available {
			fmt.Printf("端口占用: 127.0.0.1:%d\n", p.Port)
		}
	}
	return nil
}

func cmdUp(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("up", flag.ContinueOnError)
	dataDir := f.String("data-dir", "", "runtime workspace dir (default ~/.code-ark)")
	servicesDir := f.String("services-dir", "", "optional override path to services/ templates")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() == 0 {
		return fmt.Errorf("specify at least one service or scene ID (see `codeark list`)")
	}
	mgr, err := runtime.NewManager(*dataDir, *servicesDir, codeark.ServicesFS)
	if err != nil {
		return err
	}
	results, err := mgr.Up(ctx, f.Args(), true)
	for _, res := range results {
		fmt.Printf("[%s] ready=%v (%s)\n", res.ServiceID, res.Ready, res.Detail)
	}
	return err
}

func cmdStop(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("stop", flag.ContinueOnError)
	dataDir := f.String("data-dir", "", "runtime workspace dir")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() == 0 {
		return fmt.Errorf("specify at least one service or scene ID")
	}
	mgr, err := runtime.NewManager(*dataDir, "", codeark.ServicesFS)
	if err != nil {
		return err
	}
	return mgr.Stop(ctx, f.Args())
}

func cmdDown(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("down", flag.ContinueOnError)
	dataDir := f.String("data-dir", "", "runtime workspace dir")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() == 0 {
		return fmt.Errorf("specify at least one service or scene ID")
	}
	mgr, err := runtime.NewManager(*dataDir, "", codeark.ServicesFS)
	if err != nil {
		return err
	}
	return mgr.Down(ctx, f.Args())
}

func cmdStatus(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("status", flag.ContinueOnError)
	dataDir := f.String("data-dir", "", "runtime workspace dir")
	if err := f.Parse(args); err != nil {
		return err
	}
	mgr, err := runtime.NewManager(*dataDir, "", codeark.ServicesFS)
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	for _, st := range mgr.Status(ctx) {
		fmt.Fprintf(w, "%s\tprepared=%v\trunning=%v\tready=%v\t%s\n",
			st.Service.ID, st.Prepared, st.Running, st.Probe.Ready, st.Probe.Detail)
	}
	return w.Flush()
}

func cmdLogs(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("logs", flag.ContinueOnError)
	dataDir := f.String("data-dir", "", "runtime workspace dir")
	tail := f.Int("tail", 100, "number of lines")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 1 {
		return fmt.Errorf("specify exactly one service ID")
	}
	mgr, err := runtime.NewManager(*dataDir, "", codeark.ServicesFS)
	if err != nil {
		return err
	}
	out, err := mgr.Logs(ctx, f.Arg(0), *tail)
	fmt.Print(out)
	return err
}

func cmdServe(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := f.String("addr", "127.0.0.1:1231", "listen address")
	dataDir := f.String("data-dir", "", "runtime workspace dir")
	servicesDir := f.String("services-dir", "", "optional override path to services/ templates")
	if err := f.Parse(args); err != nil {
		return err
	}
	mgr, err := runtime.NewManager(*dataDir, *servicesDir, codeark.ServicesFS)
	if err != nil {
		return err
	}
	sub, err := fs.Sub(embeddedWeb, "dist")
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           server.NewHandler(mgr, sub),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()
	fmt.Printf("Code Ark 控制台已启动: http://%s\n", *addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
