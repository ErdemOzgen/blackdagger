// Command blackdagger serves the unified, cross-platform BlackDagger workspace.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/ErdemOzgen/blackdagger/internal/gottyview"
	m "github.com/ErdemOzgen/blackdagger/internal/management"
)

func main() { os.Exit(run()) }

var knownSubcommands = map[string]bool{
	"start-all":    true,
	"up":           true,
	"server":       true,
	"init":         true,
	"config":       true,
	"version":      true,
	"validate":     true,
	"quality":      true,
	"mcp":          true,
	"summary":      true,
	"stage-update": true,
	"import-v1":    true,
	"help":         true,
}

var boolFlagNames = map[string]bool{
	"container":          true,
	"no-browser":         true,
	"viewer":             true,
	"mcp-review":         true,
	"no-mcp":             true,
	"no-system-terminal": true,
	"host-shell":         true,
	"no-host-shell":      true,
	"no-review":          true,
	"h":                  true,
	"help":               true,
}

// reorderArgs allows flags to appear either before or after the subcommand
// (e.g. `blackdagger start-all --port 9090` or `blackdagger -port 9090 start-all`).
func reorderArgs(args []string) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && len(arg) > 1 {
			flags = append(flags, arg)
			name := strings.TrimLeft(arg, "-")
			if eq := strings.IndexByte(name, '='); eq >= 0 {
				continue
			}
			if !boolFlagNames[name] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		pos = append(pos, arg)
	}
	return append(flags, pos...)
}

func printHelp(out *os.File) {
	fmt.Fprintf(out, `BlackDagger %s — Unified cross-platform workflow workspace

Quick start (zero configuration):
  blackdagger start-all                 Start workspace, Admin System Terminal, HTTP MCP (17 tools) & Wiki
  blackdagger start-all --port 9090     Override port (or edit blackdagger.yaml)

Commands:
  start-all, up        Auto-provision workspace, credentials & clients, then start all features
  server               Start workspace server (uses flags, env vars, or blackdagger.yaml)
  init                 Initialize workspace, starter blackdagger.yaml, 0600 keys & MCP client snippets
  config               Print resolved effective configuration (sanitized JSON, no secrets)
  mcp                  Run stdio MCP server for Codex, Claude Code, or generic MCP clients
  validate <file>      Statically validate workflow YAML without saving or executing it
  summary              Print schema-2 JSON summary of the workspace
  quality <file>       Evaluate an offline report against quality gates
  import-v1 <dir> <m>  Import reviewed Classic history snapshot into an empty workspace
  stage-update <p> <s> Verify and stage a signed offline binary update
  version              Print BlackDagger version
  help                 Show this help message

Common flags (override blackdagger.yaml and BLACKDAGGER_* env vars):
  -data <dir>                 Workspace directory (defaults to user config dir)
  -config <file>              Path to blackdagger.yaml (default: <data>/blackdagger.yaml)
  -port <n>                   Loopback port (default: 8080; 0 picks a free port)
  -base <path>                URL base prefix (default: /)
  -no-browser                 Print local URL without launching browser
  -no-mcp                     Disable HTTP MCP in start-all mode
  -no-system-terminal         Disable System Terminal in start-all mode
  -host-shell                 Enable admin-only interactive web shell (PTY/ConPTY) in standard mode
  -no-host-shell              Disable interactive web shell in start-all mode
  -no-review                  Disable MCP review proposal tools in start-all mode
  -viewer                     Read-only summary browser mode
  -container                  Container mode using /run/secrets/access
  -access-file <file>         Custom operator password file (mode 0600, >=32 chars)
  -admin-access-file <file>   Custom dedicated admin password file (mode 0600, >=32 chars)
  -admin-user <name>          Dedicated admin username (default: admin)
  -mcp-key-file <file>        Custom HTTP MCP bearer key file (mode 0600, >=32 chars)
  -mcp-scopes <list>          Comma-separated MCP read scopes: evidence,inventory,docs
  -mcp-review                 Enable human-reviewed MCP proposals
`, m.Version)
}

func run() int {
	fs := flag.NewFlagSet("blackdagger", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() { printHelp(os.Stdout) }

	dir := fs.String("data", "", "workspace directory (defaults to user configuration)")
	configFlag := fs.String("config", "", "path to optional blackdagger.yaml configuration file")
	port := fs.Int("port", m.DefaultPort, "loopback port, 0 chooses an available port")
	base := fs.String("base", m.DefaultBase, "local URL prefix")
	container := fs.Bool("container", false, "private container with mounted access secret")
	noBrowser := fs.Bool("no-browser", false, "only print the local URL")
	viewer := fs.Bool("viewer", false, "read-only workspace")
	accessFile := fs.String("access-file", "", "private password file for local browser authentication")
	adminAccessFile := fs.String("admin-access-file", "", "private password file for dedicated administrator access")
	adminUser := fs.String("admin-user", "admin", "dedicated administrator username")
	keyFile := fs.String("mcp-key-file", "", "private file with a dedicated loopback MCP bearer key")
	review := fs.Bool("mcp-review", false, "allow HTTP MCP proposals subject to human approval")
	mcpScopes := fs.String("mcp-scopes", "", "optional comma-separated MCP read scopes: evidence,inventory,docs")
	noMCP := fs.Bool("no-mcp", false, "disable HTTP MCP in start-all mode")
	noSysTerm := fs.Bool("no-system-terminal", false, "disable System Terminal in start-all mode")
	hostShellFlag := fs.Bool("host-shell", false, "enable admin-only interactive host shell (PTY/ConPTY)")
	noHostShell := fs.Bool("no-host-shell", false, "disable interactive host shell in start-all mode")
	noReview := fs.Bool("no-review", false, "disable MCP review tools in start-all mode")

	reordered := reorderArgs(os.Args[1:])
	if err := fs.Parse(reordered); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	setFlags := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { setFlags[f.Name] = true })

	subcmd := fs.Arg(0)
	if subcmd == "help" {
		printHelp(os.Stdout)
		return 0
	}
	if subcmd != "" && !knownSubcommands[subcmd] {
		fmt.Println("UNSUPPORTED_EXECUTOR")
		return 2
	}

	out := json.NewEncoder(os.Stdout)
	switch subcmd {
	case "version":
		fmt.Println(m.Version)
		return 0
	case "validate":
		path := fs.Arg(1)
		v := m.ValidateFile(filepath.Dir(path), filepath.Base(path))
		_ = out.Encode(v)
		if v.Code != "OK" {
			return 2
		}
		return 0
	case "quality":
		return m.Quality(fs.Arg(1), out)
	}

	allInOne := subcmd == "start-all" || subcmd == "up" || subcmd == "init"
	isServerMode := subcmd == "" || subcmd == "server" || subcmd == "start-all" || subcmd == "up"

	// Resolve workspace directory: CLI > BLACKDAGGER_DATA > config file > OS default.
	wsDir := *dir
	if wsDir == "" {
		wsDir = strings.TrimSpace(os.Getenv("BLACKDAGGER_DATA"))
	}
	explicitConfig := *configFlag != ""
	cfgPath := *configFlag
	if cfgPath == "" && wsDir != "" {
		cfgPath = filepath.Join(wsDir, m.DefaultConfigName)
	}
	if wsDir == "" {
		if cfgPath != "" {
			if preCfg, ok, err := m.LoadConfigFile(cfgPath); err == nil && ok && preCfg.Data != "" {
				wsDir = preCfg.Data
			}
		}
		if wsDir == "" {
			cfgRoot, err := os.UserConfigDir()
			if err != nil {
				return 2
			}
			wsDir = filepath.Join(cfgRoot, "BlackDagger", "workspace")
		}
		if cfgPath == "" {
			cfgPath = filepath.Join(wsDir, m.DefaultConfigName)
		}
	}

	if subcmd == "stage-update" {
		if m.StageUpdate(wsDir, fs.Arg(1), fs.Arg(2)) != nil {
			fmt.Println("UPDATE_REJECTED")
			return 2
		}
		fmt.Println("STAGED_FOR_REVIEW")
		return 0
	}
	if subcmd == "summary" {
		return m.SummaryCLI(wsDir, out)
	}

	// Build resolved configuration: defaults -> blackdagger.yaml -> env -> CLI flags.
	resolved := m.ResolvedConfig{
		Mode:           "standard",
		Data:           wsDir,
		ConfigPath:     cfgPath,
		Port:           m.DefaultPort,
		Base:           m.DefaultBase,
		AdminUser:      "admin",
		SystemTerminal: gottyview.Enabled(),
	}
	if allInOne {
		resolved.Mode = "all-in-one"
		resolved.SystemTerminal = true
		resolved.HostShell = true
		resolved.MCPEnabled = true
		resolved.MCPReview = true
		resolved.MCPScopes = []string{"evidence", "inventory", "docs"}
	}

	// Load blackdagger.yaml when present (or required when -config was explicitly supplied).
	shouldLoadConfig := allInOne || subcmd == "config" || subcmd == "server" || subcmd == "mcp" || explicitConfig
	if shouldLoadConfig {
		fileCfg, exists, err := m.LoadConfigFile(cfgPath)
		if err != nil {
			fmt.Println(err.Error())
			return 2
		}
		if explicitConfig && !exists {
			fmt.Println("INVALID_CONFIG")
			return 2
		}
		resolved.ConfigExists = exists
		if exists {
			if fileCfg.Port != nil {
				resolved.Port = *fileCfg.Port
				resolved.PortExplicit = true
			}
			if fileCfg.Base != "" {
				resolved.Base = fileCfg.Base
			}
			if fileCfg.NoBrowser != nil {
				resolved.NoBrowser = *fileCfg.NoBrowser
			}
			if fileCfg.Viewer != nil {
				resolved.Viewer = *fileCfg.Viewer
			}
			if fileCfg.SystemTerminal != nil {
				resolved.SystemTerminal = *fileCfg.SystemTerminal
			}
			if fileCfg.HostShell != nil {
				resolved.HostShell = *fileCfg.HostShell
			}
			if fileCfg.AdminUser != "" {
				resolved.AdminUser = fileCfg.AdminUser
			}
			if fileCfg.AccessFile != "" {
				resolved.AccessFile = fileCfg.AccessFile
			}
			if fileCfg.AdminAccessFile != "" {
				resolved.AdminAccessFile = fileCfg.AdminAccessFile
			}
			if fileCfg.MCP.Enabled != nil {
				resolved.MCPEnabled = *fileCfg.MCP.Enabled
			}
			if fileCfg.MCP.KeyFile != "" {
				resolved.MCPKeyFile = fileCfg.MCP.KeyFile
			}
			if fileCfg.MCP.Review != nil {
				resolved.MCPReview = *fileCfg.MCP.Review
			}
			if fileCfg.MCP.Scopes != nil {
				resolved.MCPScopes = append([]string(nil), fileCfg.MCP.Scopes...)
			}
		}
	}

	// Apply BLACKDAGGER_* environment variables.
	if err := m.ApplyEnvConfig(&resolved, os.Getenv); err != nil {
		fmt.Println(err.Error())
		return 2
	}

	// Apply explicit CLI flags (highest precedence).
	if setFlags["port"] {
		resolved.Port = *port
		resolved.PortExplicit = true
	}
	if setFlags["base"] {
		resolved.Base = *base
	}
	if setFlags["no-browser"] {
		resolved.NoBrowser = *noBrowser
	}
	if setFlags["viewer"] {
		resolved.Viewer = *viewer
	}
	if setFlags["container"] {
		resolved.Container = *container
	}
	if setFlags["access-file"] {
		resolved.AccessFile = *accessFile
	}
	if setFlags["admin-access-file"] {
		resolved.AdminAccessFile = *adminAccessFile
	}
	if setFlags["admin-user"] {
		resolved.AdminUser = *adminUser
	}
	if setFlags["mcp-key-file"] {
		resolved.MCPKeyFile = *keyFile
		resolved.MCPEnabled = *keyFile != ""
	}
	if setFlags["mcp-review"] {
		resolved.MCPReview = *review
	}
	if setFlags["mcp-scopes"] {
		scopes, _, _, _, err := m.ParseScopes([]string{*mcpScopes})
		if err != nil {
			fmt.Println("INVALID_MCP_PROFILE")
			return 2
		}
		resolved.MCPScopes = scopes
	}
	if *noMCP {
		resolved.MCPEnabled = false
		resolved.MCPReview = false
		resolved.MCPKeyFile = ""
	}
	if *noSysTerm {
		resolved.SystemTerminal = false
		resolved.HostShell = false
	}
	if setFlags["host-shell"] {
		resolved.HostShell = *hostShellFlag
		if *hostShellFlag {
			resolved.SystemTerminal = true
		}
	}
	if *noHostShell {
		resolved.HostShell = false
	}
	if resolved.Container || resolved.Viewer {
		resolved.HostShell = false
	}
	if *noReview {
		resolved.MCPReview = false
	}

	// Validate parsed scopes & flags.
	_, scopeEvidence, scopeInventory, scopeDocs, err := m.ParseScopes(resolved.MCPScopes)
	if err != nil {
		fmt.Println("INVALID_MCP_PROFILE")
		return 2
	}
	if subcmd == "mcp" {
		if setFlags["admin-access-file"] || setFlags["mcp-key-file"] {
			fmt.Println("INVALID_MCP_PROFILE")
			return 2
		}
		return m.ServeMCPWithScopes(wsDir, os.Stdin, os.Stdout, scopeEvidence, scopeInventory)
	}
	if subcmd == "config" {
		_ = out.Encode(resolved)
		return 0
	}
	if resolved.AdminUser != "" && !m.ValidateAdminUser(resolved.AdminUser) {
		fmt.Println("INVALID_ADMIN_PROFILE")
		return 2
	}
	if !m.ValidateBase(resolved.Base) {
		fmt.Println("INVALID_BASE")
		return 2
	}
	if !allInOne {
		if setFlags["mcp-scopes"] && resolved.MCPKeyFile == "" {
			fmt.Println("INVALID_MCP_PROFILE")
			return 2
		}
		if resolved.AdminAccessFile != "" && (resolved.Viewer || resolved.Container || !isServerMode) {
			fmt.Println("INVALID_ADMIN_PROFILE")
			return 2
		}
		if (resolved.MCPReview && (resolved.MCPKeyFile == "" || (resolved.AccessFile == "" && resolved.AdminAccessFile == ""))) ||
			(resolved.AccessFile != "" && resolved.Container) ||
			(resolved.MCPKeyFile != "" && (resolved.Viewer || resolved.Container || !isServerMode)) {
			fmt.Println("INVALID_MCP_PROFILE")
			return 2
		}
	} else {
		if resolved.Viewer || resolved.Container {
			fmt.Println("INVALID_ADMIN_PROFILE")
			return 2
		}
	}

	if subcmd == "init" {
		prov, err := m.ProvisionAllInOne(wsDir, &resolved)
		if err != nil {
			fmt.Println(err.Error())
			return 2
		}
		if _, err := m.Open(wsDir); err != nil {
			fmt.Println("WORKSPACE_UNAVAILABLE")
			return 2
		}
		if resolved.MCPEnabled {
			mcpURL := fmt.Sprintf("http://127.0.0.1:%d%smcp", resolved.Port, resolved.Base)
			_ = m.WriteClientSnippets(prov.ClientsDir, mcpURL, prov.MCPKeyFile)
		}
		_ = out.Encode(map[string]any{
			"status":        "INITIALIZED",
			"version":       m.Version,
			"workspace":     wsDir,
			"configPath":    prov.ConfigPath,
			"configCreated": prov.ConfigCreated,
			"clientsDir":    prov.ClientsDir,
			"mcpEnabled":    resolved.MCPEnabled,
			"mcpScopes":     resolved.MCPScopes,
			"adminUser":     resolved.AdminUser,
		})
		return 0
	}

	bind := "127.0.0.1"
	password := ""
	adminPassword := ""
	mcpKey := ""
	autoProvisioned := false
	var prov *m.Provisioned

	if allInOne {
		var provErr error
		prov, provErr = m.ProvisionAllInOne(wsDir, &resolved)
		if provErr != nil {
			fmt.Println(provErr.Error())
			return 2
		}
		password = prov.OperatorKey
		adminPassword = prov.AdminKey
		mcpKey = prov.MCPKey
		autoProvisioned = resolved.AccessFile == "" && resolved.AdminAccessFile == ""
	} else {
		if resolved.MCPKeyFile != "" {
			k, err := m.ReadPrivateSecretFile(resolved.MCPKeyFile, true)
			if err != nil {
				if err.Error() == "INVALID_MCP_KEY" {
					fmt.Println("INVALID_MCP_KEY")
				} else {
					fmt.Println("PRIVATE_KEY_FILE_REQUIRED")
				}
				return 2
			}
			mcpKey = k
		}
		if resolved.AccessFile != "" {
			k, err := m.ReadPrivateSecretFile(resolved.AccessFile, false)
			if err != nil {
				if err.Error() == "PRIVATE_FILE_REQUIRED" {
					fmt.Println("PRIVATE_ACCESS_FILE_REQUIRED")
				} else {
					fmt.Println("INVALID_ACCESS")
				}
				return 2
			}
			if k == mcpKey {
				fmt.Println("INVALID_ACCESS")
				return 2
			}
			password = k
		}
		if resolved.AdminAccessFile != "" {
			k, err := m.ReadPrivateSecretFile(resolved.AdminAccessFile, false)
			if err != nil {
				if err.Error() == "PRIVATE_FILE_REQUIRED" {
					fmt.Println("PRIVATE_ADMIN_ACCESS_FILE_REQUIRED")
				} else {
					fmt.Println("INVALID_ADMIN_ACCESS")
				}
				return 2
			}
			if k == mcpKey || k == password {
				fmt.Println("INVALID_ADMIN_ACCESS")
				return 2
			}
			adminPassword = k
		}
		if resolved.Container {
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
	}

	if os.MkdirAll(wsDir, 0700) != nil {
		fmt.Println("WORKSPACE_UNAVAILABLE")
		return 2
	}
	lock, e := os.OpenFile(filepath.Join(wsDir, "instance.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		fmt.Println("WORKSPACE_UNAVAILABLE")
		return 2
	}
	defer lock.Close()
	if m.Lock(lock) != nil {
		fmt.Println("ALREADY_RUNNING")
		return 4
	}
	if subcmd == "import-v1" {
		if m.ImportSnapshot(wsDir, fs.Arg(1), fs.Arg(2)) != nil {
			fmt.Println("IMPORT_REJECTED")
			return 2
		}
		fmt.Println("IMPORTED")
		return 0
	}

	listener, e := openListener(bind, resolved.Port, allInOne && !resolved.PortExplicit)
	if e != nil {
		fmt.Println("PORT_UNAVAILABLE")
		return 5
	}
	defer listener.Close()
	if _, e = m.Open(wsDir); e != nil {
		fmt.Println("WORKSPACE_UNAVAILABLE")
		return 2
	}

	actualPort := listener.Addr().(*net.TCPAddr).Port
	host := fmt.Sprintf("127.0.0.1:%d", actualPort)
	app := m.New(wsDir, host, resolved.Base)
	app.Mode = resolved.Mode
	app.ConfigPath = resolved.ConfigPath
	app.AutoProvisioned = autoProvisioned
	app.ConfigPort = actualPort
	app.NoBrowser = resolved.NoBrowser
	app.Password = password
	app.AdminUser = resolved.AdminUser
	app.AdminPassword = adminPassword
	app.Container = resolved.Container
	app.SystemTerminal = resolved.SystemTerminal && isServerMode && !resolved.Viewer && (password != "" || adminPassword != "")
	app.HostShell = resolved.HostShell && app.SystemTerminal && !resolved.Container
	app.MCPKey = mcpKey
	app.MCPReview = resolved.MCPReview && mcpKey != ""
	app.MCPEvidence = scopeEvidence && mcpKey != ""
	app.MCPInventory = scopeInventory && mcpKey != ""
	app.MCPDocs = scopeDocs && mcpKey != ""
	if resolved.Viewer {
		app.Role = "viewer"
	}

	server := http.Server{Handler: app, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	server.BaseContext = func(net.Listener) context.Context { return ctx }
	done := make(chan struct{})
	go func() {
		<-ctx.Done()
		app.CloseShells()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
		close(done)
	}()

	url := "http://" + host + resolved.Base
	fmt.Println("BlackDagger", m.Version, "·", url)
	if allInOne && prov != nil {
		bootURL := url + "api/v2/bootstrap?token=" + app.IssueBootstrap("admin", resolved.AdminUser)
		if mcpKey != "" {
			_ = m.WriteClientSnippets(prov.ClientsDir, url+"mcp", prov.MCPKeyFile)
		}
		if !resolved.NoBrowser && !m.Browser(bootURL) {
			fmt.Println("Open the instant sign-in address below in your browser (single-use, 2m):")
			fmt.Println("Quick open :", bootURL)
		} else if resolved.NoBrowser {
			fmt.Println("Quick open :", bootURL)
		}
		fmt.Println("Workspace  :", wsDir)
		fmt.Println("Config     :", prov.ConfigPath)
		fmt.Printf("Admin      : user=%s (key file: %s)\n", resolved.AdminUser, prov.AdminAccessFile)
		fmt.Printf("Operator   : user=operator (key file: %s)\n", prov.AccessFile)
		if app.HostShell {
			fmt.Println("Host Shell : enabled (Admin WebSocket PTY; disable with --no-host-shell or Connections)")
		}
		if mcpKey != "" {
			fmt.Printf("HTTP MCP   : %smcp (key file: %s)\n", url, prov.MCPKeyFile)
			fmt.Printf("Clients    : %s (claude-mcp.json, generic-mcp.json, codex-setup.sh)\n", prov.ClientsDir)
		}
	} else if !resolved.NoBrowser && !m.Browser(url) {
		fmt.Println("Open the local address above in your browser.")
	}
	fmt.Println("Press Ctrl+C to exit.")
	if e = server.Serve(listener); e != http.ErrServerClosed {
		return 1
	}
	<-done
	return 0
}

func openListener(bind string, port int, allowFallback bool) (net.Listener, error) {
	ln, err := net.Listen("tcp4", fmt.Sprintf("%s:%d", bind, port))
	if err == nil || !allowFallback {
		return ln, err
	}
	for p := port + 1; p <= port+10 && p <= 65535; p++ {
		if alt, altErr := net.Listen("tcp4", fmt.Sprintf("%s:%d", bind, p)); altErr == nil {
			return alt, nil
		}
	}
	return net.Listen("tcp4", fmt.Sprintf("%s:0", bind))
}
