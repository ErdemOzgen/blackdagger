// Command management serves the standalone, offline BlackDagger workspace.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/ErdemOzgen/blackdagger/internal/gottyview"
	m "github.com/ErdemOzgen/blackdagger/internal/management"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"time"
)

func main() { os.Exit(run()) }
func run() int {
	dir := flag.String("data", "", "workspace directory (defaults to user configuration)")
	port := flag.Int("port", 8080, "loopback port, 0 chooses an available port")
	base := flag.String("base", "/", "local URL prefix")
	container := flag.Bool("container", false, "private container with mounted access secret")
	noBrowser := flag.Bool("no-browser", false, "only print the local URL")
	viewer := flag.Bool("viewer", false, "read-only workspace")
	accessFile := flag.String("access-file", "", "private password file for local browser authentication")
	adminAccessFile := flag.String("admin-access-file", "", "private password file for dedicated administrator access")
	adminUser := flag.String("admin-user", "admin", "dedicated administrator username")
	keyFile := flag.String("mcp-key-file", "", "private file with a dedicated loopback MCP bearer key")
	review := flag.Bool("mcp-review", false, "allow HTTP MCP proposals subject to human approval")
	mcpScopes := flag.String("mcp-scopes", "", "optional comma-separated MCP read scopes: evidence,inventory,docs")
	flag.Parse()
	var key string
	var scopeEvidence, scopeInventory, scopeDocs bool
	if *mcpScopes != "" {
		for _, part := range strings.Split(*mcpScopes, ",") {
			switch strings.TrimSpace(part) {
			case "evidence":
				scopeEvidence = true
			case "inventory":
				scopeInventory = true
			case "docs":
				scopeDocs = true
			default:
				fmt.Println("INVALID_MCP_PROFILE")
				return 2
			}
		}
		if flag.Arg(0) != "mcp" && *keyFile == "" {
			fmt.Println("INVALID_MCP_PROFILE")
			return 2
		}
	}
	if *adminAccessFile != "" && (*viewer || *container || flag.Arg(0) != "") {
		fmt.Println("INVALID_ADMIN_PROFILE")
		return 2
	}
	if *adminUser != "" && !regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,62}$`).MatchString(*adminUser) {
		fmt.Println("INVALID_ADMIN_PROFILE")
		return 2
	}
	if *review && (*keyFile == "" || (*accessFile == "" && *adminAccessFile == "")) || *accessFile != "" && *container || *keyFile != "" && (*viewer || *container || flag.Arg(0) != "") {
		fmt.Println("INVALID_MCP_PROFILE")
		return 2
	}
	if *keyFile != "" {
		info, err := os.Lstat(*keyFile)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 256 || runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
			fmt.Println("PRIVATE_KEY_FILE_REQUIRED")
			return 2
		}
		raw, err := os.ReadFile(*keyFile)
		key = strings.TrimSpace(string(raw))
		if err != nil || !regexp.MustCompile("^[A-Za-z0-9._~+/-]{32,250}={0,2}$").MatchString(key) {
			fmt.Println("INVALID_MCP_KEY")
			return 2
		}
	}
	out := json.NewEncoder(os.Stdout)
	switch flag.Arg(0) {
	case "version":
		fmt.Println(m.Version)
		return 0
	case "validate":
		path := flag.Arg(1)
		v := m.ValidateFile(filepath.Dir(path), filepath.Base(path))
		out.Encode(v)
		if v.Code != "OK" {
			return 2
		}
		return 0
	case "quality":
		return m.Quality(flag.Arg(1), out)
	case "", "mcp", "summary", "stage-update", "import-v1":
	default:
		fmt.Println("UNSUPPORTED_EXECUTOR")
		return 2
	}
	if *dir == "" {
		cfg, err := os.UserConfigDir()
		if err != nil {
			return 2
		}
		*dir = filepath.Join(cfg, "BlackDagger", "workspace")
	}
	if flag.Arg(0) == "stage-update" {
		if m.StageUpdate(*dir, flag.Arg(1), flag.Arg(2)) != nil {
			fmt.Println("UPDATE_REJECTED")
			return 2
		}
		fmt.Println("STAGED_FOR_REVIEW")
		return 0
	}
	if flag.Arg(0) == "mcp" {
		return m.ServeMCPWithScopes(*dir, os.Stdin, os.Stdout, scopeEvidence, scopeInventory)
	}
	if flag.Arg(0) == "summary" {
		return m.SummaryCLI(*dir, out)
	}
	if !regexp.MustCompile(`^/([a-zA-Z0-9_-]+/)*$`).MatchString(*base) {
		fmt.Println("INVALID_BASE")
		return 2
	}
	bind := "127.0.0.1"
	password := ""
	adminPassword := ""
	if *accessFile != "" {
		info, err := os.Lstat(*accessFile)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 256 || runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
			fmt.Println("PRIVATE_ACCESS_FILE_REQUIRED")
			return 2
		}
		raw, err := os.ReadFile(*accessFile)
		password = strings.TrimSpace(string(raw))
		if err != nil || len(password) < 32 || password == key || strings.ContainsAny(password, "\r\n") {
			fmt.Println("INVALID_ACCESS")
			return 2
		}
	}
	if *adminAccessFile != "" {
		info, err := os.Lstat(*adminAccessFile)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 256 || runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
			fmt.Println("PRIVATE_ADMIN_ACCESS_FILE_REQUIRED")
			return 2
		}
		raw, err := os.ReadFile(*adminAccessFile)
		adminPassword = strings.TrimSpace(string(raw))
		if err != nil || len(adminPassword) < 32 || adminPassword == key || adminPassword == password || strings.ContainsAny(adminPassword, "\r\n") {
			fmt.Println("INVALID_ADMIN_ACCESS")
			return 2
		}
	}
	if *container {
		data, err := os.ReadFile("/run/secrets/access")
		password = strings.TrimSpace(string(data))
		if err != nil || len(password) < 32 {
			fmt.Println("AUTH_REQUIRED")
			return 2
		}
		if adminData, err := os.ReadFile("/run/secrets/admin_access"); err == nil {
			cand := strings.TrimSpace(string(adminData))
			if len(cand) < 32 || cand == password || strings.ContainsAny(cand, "\r\n") {
				fmt.Println("INVALID_ADMIN_ACCESS")
				return 2
			}
			adminPassword = cand
		}
		bind = "0.0.0.0"
	}
	if os.MkdirAll(*dir, 0700) != nil {
		fmt.Println("WORKSPACE_UNAVAILABLE")
		return 2
	}
	lock, e := os.OpenFile(filepath.Join(*dir, "instance.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		fmt.Println("WORKSPACE_UNAVAILABLE")
		return 2
	}
	defer lock.Close()
	if m.Lock(lock) != nil {
		fmt.Println("ALREADY_RUNNING")
		return 4
	}
	if flag.Arg(0) == "import-v1" {
		if m.ImportSnapshot(*dir, flag.Arg(1), flag.Arg(2)) != nil {
			fmt.Println("IMPORT_REJECTED")
			return 2
		}
		fmt.Println("IMPORTED")
		return 0
	}
	listener, e := net.Listen("tcp4", fmt.Sprintf("%s:%d", bind, *port))
	if e != nil {
		fmt.Println("PORT_UNAVAILABLE")
		return 5
	}
	defer listener.Close()
	if _, e = m.Open(*dir); e != nil {
		fmt.Println("WORKSPACE_UNAVAILABLE")
		return 2
	}
	host := fmt.Sprintf("127.0.0.1:%d", listener.Addr().(*net.TCPAddr).Port)
	app := m.New(*dir, host, *base)
	app.Password = password
	app.AdminUser = *adminUser
	app.AdminPassword = adminPassword
	app.SystemTerminal = gottyview.Enabled() && flag.Arg(0) == "" && !*viewer && (password != "" || adminPassword != "")
	app.MCPKey = key
	app.MCPReview = *review
	app.MCPEvidence = scopeEvidence
	app.MCPInventory = scopeInventory
	app.MCPDocs = scopeDocs
	if *viewer {
		app.Role = "viewer"
	}
	server := http.Server{Handler: app, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	server.BaseContext = func(net.Listener) context.Context { return ctx }
	done := make(chan struct{})
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(shutdown)
		close(done)
	}()
	url := "http://" + host + *base
	fmt.Println("BlackDagger", m.Version, "·", url)
	if !*noBrowser && !m.Browser(url) {
		fmt.Println("Open the local address above in your browser.")
	}
	fmt.Println("Press Ctrl+C to exit.")
	if e = server.Serve(listener); e != http.ErrServerClosed {
		return 1
	}
	<-done
	return 0
}
