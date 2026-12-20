package management

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestConfigLoadSaveAndEnvPrecedence(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, DefaultConfigName)

	// Missing file returns exists=false, no error.
	if _, exists, err := LoadConfigFile(cfgPath); err != nil || exists {
		t.Fatalf("expected missing config without error, got exists=%v err=%v", exists, err)
	}

	// Unknown field is strictly rejected.
	if err := os.WriteFile(cfgPath, []byte("unknown_option: true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := LoadConfigFile(cfgPath); err == nil {
		t.Fatal("expected unknown field in blackdagger.yaml to be rejected")
	}

	// Valid save + reload.
	cfg := DefaultAllInOneConfig()
	cfg.Port = intPtr(9191)
	cfg.Base = "/bd/"
	if err := SaveConfigFile(cfgPath, cfg); err != nil {
		t.Fatalf("SaveConfigFile: %v", err)
	}
	loaded, exists, err := LoadConfigFile(cfgPath)
	if err != nil || !exists {
		t.Fatalf("LoadConfigFile: exists=%v err=%v", exists, err)
	}
	if loaded.Port == nil || *loaded.Port != 9191 || loaded.Base != "/bd/" || len(loaded.MCP.Scopes) != 3 {
		t.Fatalf("unexpected loaded config: %+v", loaded)
	}

	// Env overlay overrides file defaults.
	resolved := ResolvedConfig{
		Mode:           "all-in-one",
		Port:           *loaded.Port,
		Base:           loaded.Base,
		SystemTerminal: true,
		MCPEnabled:     true,
		MCPReview:      true,
		MCPScopes:      loaded.MCP.Scopes,
	}
	envMap := map[string]string{
		"BLACKDAGGER_PORT":          "9292",
		"BLACKDAGGER_BASE":          "/custom/",
		"BLACKDAGGER_GOTTY_ENABLED": "false",
		"BLACKDAGGER_MCP_SCOPES":    "evidence,docs",
		"BLACKDAGGER_MCP_REVIEW":    "false",
	}
	if err := ApplyEnvConfig(&resolved, func(k string) string { return envMap[k] }); err != nil {
		t.Fatalf("ApplyEnvConfig: %v", err)
	}
	if resolved.Port != 9292 || resolved.Base != "/custom/" || resolved.SystemTerminal || resolved.MCPReview || len(resolved.MCPScopes) != 2 {
		t.Fatalf("unexpected env-overridden config: %+v", resolved)
	}
}

func TestProvisionAllInOneIdempotentAndPrivate(t *testing.T) {
	dir := t.TempDir()
	resolved := ResolvedConfig{
		Mode:           "all-in-one",
		Data:           dir,
		ConfigPath:     filepath.Join(dir, DefaultConfigName),
		Port:           8080,
		Base:           "/",
		AdminUser:      "admin",
		SystemTerminal: true,
		MCPEnabled:     true,
		MCPReview:      true,
		MCPScopes:      []string{"evidence", "inventory", "docs"},
	}

	first, err := ProvisionAllInOne(dir, &resolved)
	if err != nil {
		t.Fatalf("first ProvisionAllInOne: %v", err)
	}
	if !first.ConfigCreated {
		t.Fatal("expected starter blackdagger.yaml to be created on first run")
	}
	if len(first.OperatorKey) < 32 || len(first.AdminKey) < 32 || len(first.MCPKey) < 32 {
		t.Fatal("expected >=32 char generated keys")
	}
	if first.OperatorKey == first.AdminKey || first.OperatorKey == first.MCPKey || first.AdminKey == first.MCPKey {
		t.Fatal("expected all three generated secrets to be distinct")
	}
	if runtime.GOOS != "windows" {
		for _, p := range []string{first.AccessFile, first.AdminAccessFile, first.MCPKeyFile} {
			info, err := os.Stat(p)
			if err != nil || info.Mode().Perm() != 0600 {
				t.Fatalf("expected 0600 permissions on %s, got %v %v", p, info, err)
			}
		}
	}

	// Write client snippets and verify NO raw secret leaks into generated JSON.
	if err := WriteClientSnippets(first.ClientsDir, "http://127.0.0.1:8080/mcp", first.MCPKeyFile); err != nil {
		t.Fatalf("WriteClientSnippets: %v", err)
	}
	for _, name := range []string{"claude-mcp.json", "generic-mcp.json", "codex-setup.sh", "codex-setup.ps1"} {
		raw, err := os.ReadFile(filepath.Join(first.ClientsDir, name))
		if err != nil {
			t.Fatalf("missing client snippet %s: %v", name, err)
		}
		if strings.Contains(string(raw), first.MCPKey) || strings.Contains(string(raw), first.AdminKey) || strings.Contains(string(raw), first.OperatorKey) {
			t.Fatalf("raw secret leaked into client snippet %s", name)
		}
	}

	// Second call reuses existing secrets and preserves existing blackdagger.yaml.
	second, err := ProvisionAllInOne(dir, &resolved)
	if err != nil {
		t.Fatalf("second ProvisionAllInOne: %v", err)
	}
	if second.ConfigCreated {
		t.Fatal("expected existing blackdagger.yaml to be preserved")
	}
	if second.OperatorKey != first.OperatorKey || second.AdminKey != first.AdminKey || second.MCPKey != first.MCPKey {
		t.Fatal("expected existing secret keys to be reused across restarts")
	}
}

func TestBootstrapUnlockAndConfigAPI(t *testing.T) {
	dir := t.TempDir()
	if _, err := Open(dir); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	app := New(dir, "127.0.0.1:8080", "/local/")
	app.now = func() time.Time { return now }
	app.Mode = "all-in-one"
	app.AutoProvisioned = true
	app.ConfigPort = 8080
	app.Password = strings.Repeat("a", 40)
	app.AdminUser = "admin"
	app.AdminPassword = strings.Repeat("b", 40)
	app.MCPKey = strings.Repeat("c", 40)
	app.SystemTerminal = true
	app.MCPReview = true
	app.MCPEvidence = true
	app.MCPInventory = true
	app.MCPDocs = true

	// Unauthenticated request to root must fail with 401.
	r0 := httptest.NewRequest("GET", "http://127.0.0.1:8080/local/", nil)
	w0 := httptest.NewRecorder()
	app.ServeHTTP(w0, r0)
	if w0.Code != 401 {
		t.Fatalf("expected 401 unauthenticated, got %d", w0.Code)
	}

	// Invalid bootstrap token returns 401.
	rBad := httptest.NewRequest("GET", "http://127.0.0.1:8080/local/api/v2/bootstrap?token=wrong", nil)
	wBad := httptest.NewRecorder()
	app.ServeHTTP(wBad, rBad)
	if wBad.Code != 401 {
		t.Fatalf("expected 401 for bad bootstrap token, got %d", wBad.Code)
	}

	// Valid single-use bootstrap token redirects with admin cookie.
	tok := app.IssueBootstrap("admin", "admin")
	rBoot := httptest.NewRequest("GET", "http://127.0.0.1:8080/local/api/v2/bootstrap?token="+tok, nil)
	wBoot := httptest.NewRecorder()
	app.ServeHTTP(wBoot, rBoot)
	if wBoot.Code != http.StatusSeeOther || wBoot.Header().Get("Location") != "/local/" {
		t.Fatalf("expected 303 redirect to /local/, got %d loc=%q", wBoot.Code, wBoot.Header().Get("Location"))
	}
	var bdCookie *http.Cookie
	for _, c := range wBoot.Result().Cookies() {
		if c.Name == "bd" {
			bdCookie = c
		}
	}
	if bdCookie == nil || !bdCookie.HttpOnly || bdCookie.SameSite != http.SameSiteStrictMode {
		t.Fatalf("expected HttpOnly SameSiteStrict bd cookie, got %+v", bdCookie)
	}

	// Reusing the same bootstrap token must fail with 401.
	rReuse := httptest.NewRequest("GET", "http://127.0.0.1:8080/local/api/v2/bootstrap?token="+tok, nil)
	wReuse := httptest.NewRecorder()
	app.ServeHTTP(wReuse, rReuse)
	if wReuse.Code != 401 {
		t.Fatalf("expected 401 on bootstrap token reuse, got %d", wReuse.Code)
	}

	// Cookie-only request (no BasicAuth header!) accesses root, health, and GET/POST config.
	rHealth := httptest.NewRequest("GET", "http://127.0.0.1:8080/local/api/v2/health", nil)
	rHealth.AddCookie(bdCookie)
	wHealth := httptest.NewRecorder()
	app.ServeHTTP(wHealth, rHealth)
	if wHealth.Code != 200 {
		t.Fatalf("expected 200 cookie health, got %d %s", wHealth.Code, wHealth.Body.String())
	}
	var h map[string]any
	if err := json.Unmarshal(wHealth.Body.Bytes(), &h); err != nil {
		t.Fatal(err)
	}
	if h["role"] != "admin" || h["canAdmin"] != true || h["systemTerminal"] != true {
		t.Fatalf("unexpected cookie health payload: %+v", h)
	}

	// Admin updates workspace configuration via POST api/v2/config.
	body := `{"port":9095,"base":"/bd/","systemTerminal":true,"mcpEnabled":true,"mcpReview":false,"mcpScopes":["evidence","docs"]}`
	rSave := httptest.NewRequest("POST", "http://127.0.0.1:8080/local/api/v2/config", bytes.NewBufferString(body))
	rSave.AddCookie(bdCookie)
	rSave.Header.Set("Origin", "http://127.0.0.1:8080")
	rSave.Header.Set("Content-Type", "application/json")
	wSave := httptest.NewRecorder()
	app.ServeHTTP(wSave, rSave)
	if wSave.Code != 200 {
		t.Fatalf("expected 200 POST config, got %d %s", wSave.Code, wSave.Body.String())
	}
	// Verify zero secrets in response and file saved on disk.
	if strings.Contains(wSave.Body.String(), app.Password) || strings.Contains(wSave.Body.String(), app.AdminPassword) || strings.Contains(wSave.Body.String(), app.MCPKey) {
		t.Fatal("secret leaked in POST api/v2/config response")
	}
	savedCfg, exists, err := LoadConfigFile(filepath.Join(dir, DefaultConfigName))
	if err != nil || !exists || savedCfg.Port == nil || *savedCfg.Port != 9095 || savedCfg.Base != "/bd/" || *savedCfg.MCP.Review {
		t.Fatalf("unexpected saved blackdagger.yaml: exists=%v err=%v cfg=%+v", exists, err, savedCfg)
	}

	// Operator (maintainer) must be denied POST api/v2/config when admin is separated.
	rOpRoot := httptest.NewRequest("GET", "http://127.0.0.1:8080/local/", nil)
	rOpRoot.SetBasicAuth("operator", app.Password)
	wOpRoot := httptest.NewRecorder()
	app.ServeHTTP(wOpRoot, rOpRoot)
	var opCookie *http.Cookie
	for _, c := range wOpRoot.Result().Cookies() {
		if c.Name == "bd" {
			opCookie = c
		}
	}
	rOpSave := httptest.NewRequest("POST", "http://127.0.0.1:8080/local/api/v2/config", bytes.NewBufferString(body))
	rOpSave.SetBasicAuth("operator", app.Password)
	rOpSave.AddCookie(opCookie)
	rOpSave.Header.Set("Origin", "http://127.0.0.1:8080")
	rOpSave.Header.Set("Content-Type", "application/json")
	wOpSave := httptest.NewRecorder()
	app.ServeHTTP(wOpSave, rOpSave)
	if wOpSave.Code != 404 && wOpSave.Code != 403 {
		t.Fatalf("expected operator denied POST config, got %d", wOpSave.Code)
	}

	// MCP bearer key must be refused on api/v2/config.
	rMCP := httptest.NewRequest("GET", "http://127.0.0.1:8080/local/api/v2/config", nil)
	rMCP.Header.Set("Authorization", "Bearer "+app.MCPKey)
	wMCP := httptest.NewRecorder()
	app.ServeHTTP(wMCP, rMCP)
	if wMCP.Code != 404 && wMCP.Code != 401 && wMCP.Code != 403 {
		t.Fatalf("expected MCP bearer key refused on config, got %d", wMCP.Code)
	}

	// Expired bootstrap token must fail with 401.
	tok2 := app.IssueBootstrap("admin", "admin")
	now = now.Add(bootstrapTTL + time.Second)
	rExp := httptest.NewRequest("GET", "http://127.0.0.1:8080/local/api/v2/bootstrap?token="+tok2, nil)
	wExp := httptest.NewRecorder()
	app.ServeHTTP(wExp, rExp)
	if wExp.Code != 401 {
		t.Fatalf("expected 401 for expired bootstrap token, got %d", wExp.Code)
	}
}
