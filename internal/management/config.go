package management

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/ErdemOzgen/blackdagger/internal/atomicfile"
	"gopkg.in/yaml.v3"
)

const (
	DefaultPort       = 8080
	DefaultBase       = "/"
	DefaultConfigName = "blackdagger.yaml"
)

var (
	basePathRE = regexp.MustCompile(`^/([a-zA-Z0-9_-]+/)*$`)
	mcpKeyRE   = regexp.MustCompile(`^[A-Za-z0-9._~+/-]{32,250}={0,2}$`)
	adminUsrRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,62}$`)
)

// MCPConfig configures optional Model Context Protocol endpoints and scopes.
type MCPConfig struct {
	Enabled *bool    `yaml:"enabled,omitempty" json:"enabled"`
	KeyFile string   `yaml:"key_file,omitempty" json:"keyFile,omitempty"`
	Review  *bool    `yaml:"review,omitempty" json:"review"`
	Scopes  []string `yaml:"scopes,omitempty" json:"scopes"`
}

// Config represents the optional blackdagger.yaml workspace configuration file.
// Every field is optional; sensible zero-config defaults apply when omitted.
type Config struct {
	Data            string    `yaml:"data,omitempty" json:"data,omitempty"`
	Port            *int      `yaml:"port,omitempty" json:"port"`
	Base            string    `yaml:"base,omitempty" json:"base"`
	NoBrowser       *bool     `yaml:"no_browser,omitempty" json:"noBrowser"`
	Viewer          *bool     `yaml:"viewer,omitempty" json:"viewer"`
	SystemTerminal  *bool     `yaml:"system_terminal,omitempty" json:"systemTerminal"`
	HostShell       *bool     `yaml:"host_shell,omitempty" json:"hostShell"`
	AdminUser       string    `yaml:"admin_user,omitempty" json:"adminUser"`
	AccessFile      string    `yaml:"access_file,omitempty" json:"accessFile,omitempty"`
	AdminAccessFile string    `yaml:"admin_access_file,omitempty" json:"adminAccessFile,omitempty"`
	MCP             MCPConfig `yaml:"mcp,omitempty" json:"mcp"`
}

// ResolvedConfig holds the effective non-secret settings after applying
// defaults -> blackdagger.yaml -> environment variables -> CLI flags.
type ResolvedConfig struct {
	Mode            string   `json:"mode"`
	Data            string   `json:"data"`
	ConfigPath      string   `json:"configPath"`
	ConfigExists    bool     `json:"configExists"`
	Port            int      `json:"port"`
	PortExplicit    bool     `json:"portExplicit"`
	Base            string   `json:"base"`
	NoBrowser       bool     `json:"noBrowser"`
	Viewer          bool     `json:"viewer"`
	Container       bool     `json:"container"`
	SystemTerminal  bool     `json:"systemTerminal"`
	HostShell       bool     `json:"hostShell"`
	AdminUser       string   `json:"adminUser"`
	AccessFile      string   `json:"accessFile,omitempty"`
	AdminAccessFile string   `json:"adminAccessFile,omitempty"`
	MCPEnabled      bool     `json:"mcpEnabled"`
	MCPKeyFile      string   `json:"mcpKeyFile,omitempty"`
	MCPReview       bool     `json:"mcpReview"`
	MCPScopes       []string `json:"mcpScopes"`
}

// Provisioned holds paths and loaded values generated for zero-config start-all.
type Provisioned struct {
	ConfigPath      string
	ConfigCreated   bool
	AccessFile      string
	AdminAccessFile string
	MCPKeyFile      string
	ClientsDir      string
	OperatorKey     string
	AdminKey        string
	MCPKey          string
}

func boolPtr(v bool) *bool { return &v }
func intPtr(v int) *int    { return &v }

// DefaultAllInOneConfig returns the zero-config defaults for `blackdagger start-all`.
func DefaultAllInOneConfig() Config {
	return Config{
		Port:           intPtr(DefaultPort),
		Base:           DefaultBase,
		NoBrowser:      boolPtr(false),
		Viewer:         boolPtr(false),
		SystemTerminal: boolPtr(true),
		HostShell:      boolPtr(true),
		AdminUser:      defaultAdminUser,
		MCP: MCPConfig{
			Enabled: boolPtr(true),
			Review:  boolPtr(true),
			Scopes:  []string{"evidence", "inventory", "docs"},
		},
	}
}

// ValidateBase checks that the URL prefix starts and ends with / and has safe path segments.
func ValidateBase(base string) bool {
	return basePathRE.MatchString(base)
}

// ValidateAdminUser checks that the configured admin username is a safe identifier.
func ValidateAdminUser(name string) bool {
	return name != "" && adminUsrRE.MatchString(name)
}

// ParseScopes parses and deduplicates comma-separated or slice MCP scopes.
func ParseScopes(raw []string) (scopes []string, evidence, inventory, docs bool, err error) {
	seen := map[string]bool{}
	for _, entry := range raw {
		for _, part := range strings.Split(entry, ",") {
			name := strings.TrimSpace(part)
			if name == "" {
				continue
			}
			switch name {
			case "evidence":
				evidence = true
			case "inventory":
				inventory = true
			case "docs":
				docs = true
			default:
				return nil, false, false, false, fmt.Errorf("invalid MCP scope: %s", name)
			}
			if !seen[name] {
				seen[name] = true
				scopes = append(scopes, name)
			}
		}
	}
	return scopes, evidence, inventory, docs, nil
}

// ValidateConfig verifies that every populated field in Config is valid and safe.
func ValidateConfig(cfg Config) error {
	if cfg.Port != nil && (*cfg.Port < 0 || *cfg.Port > 65535) {
		return errors.New("INVALID_PORT")
	}
	if cfg.Base != "" && !ValidateBase(cfg.Base) {
		return errors.New("INVALID_BASE")
	}
	if cfg.AdminUser != "" && !ValidateAdminUser(cfg.AdminUser) {
		return errors.New("INVALID_ADMIN_PROFILE")
	}
	if _, _, _, _, err := ParseScopes(cfg.MCP.Scopes); err != nil {
		return errors.New("INVALID_MCP_PROFILE")
	}
	return nil
}

// LoadConfigFile reads and strictly parses a YAML configuration file.
// Returns (Config{}, false, nil) if the file does not exist.
func LoadConfigFile(path string) (Config, bool, error) {
	var cfg Config
	if path == "" {
		return cfg, false, nil
	}
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, false, nil
		}
		return cfg, false, err
	}
	if !info.Mode().IsRegular() || info.Size() > 64*1024 {
		return cfg, true, errors.New("INVALID_CONFIG")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg, true, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return cfg, true, nil
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return cfg, true, errors.New("INVALID_CONFIG")
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return cfg, true, errors.New("INVALID_CONFIG")
	}
	if err := ValidateConfig(cfg); err != nil {
		return cfg, true, err
	}
	return cfg, true, nil
}

// SaveConfigFile writes a clean, human-editable blackdagger.yaml atomically.
func SaveConfigFile(path string, cfg Config) error {
	if err := ValidateConfig(cfg); err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.WriteString("# BlackDagger unified configuration\n")
	buf.WriteString("# Edit this file or override any option with BLACKDAGGER_* env vars or CLI flags.\n\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(cfg); err != nil {
		return err
	}
	if err := enc.Close(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return atomicfile.Replace(path, buf.Bytes())
}

func parseEnvBool(v string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true, true
	case "0", "false", "no", "off":
		return false, true
	default:
		return false, false
	}
}

// ApplyEnvConfig overlays BLACKDAGGER_* environment variables onto a ResolvedConfig.
func ApplyEnvConfig(r *ResolvedConfig, getenv func(string) string) error {
	if v := strings.TrimSpace(getenv("BLACKDAGGER_PORT")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 65535 {
			return errors.New("INVALID_PORT")
		}
		r.Port = n
		r.PortExplicit = true
	}
	if v := strings.TrimSpace(getenv("BLACKDAGGER_BASE")); v != "" {
		if !ValidateBase(v) {
			return errors.New("INVALID_BASE")
		}
		r.Base = v
	}
	if v, ok := parseEnvBool(getenv("BLACKDAGGER_GOTTY_ENABLED")); ok {
		r.SystemTerminal = v
	}
	if v, ok := parseEnvBool(getenv("BLACKDAGGER_SYSTEM_TERMINAL")); ok {
		r.SystemTerminal = v
	}
	if v, ok := parseEnvBool(getenv("BLACKDAGGER_HOST_SHELL")); ok {
		r.HostShell = v
	}
	if v := strings.TrimSpace(getenv("BLACKDAGGER_ADMIN_USER")); v != "" {
		if !ValidateAdminUser(v) {
			return errors.New("INVALID_ADMIN_PROFILE")
		}
		r.AdminUser = v
	}
	if v, ok := parseEnvBool(getenv("BLACKDAGGER_MCP_ENABLED")); ok {
		r.MCPEnabled = v
	}
	if v, ok := parseEnvBool(getenv("BLACKDAGGER_MCP_REVIEW")); ok {
		r.MCPReview = v
	}
	if v := strings.TrimSpace(getenv("BLACKDAGGER_MCP_SCOPES")); v != "" {
		scopes, _, _, _, err := ParseScopes([]string{v})
		if err != nil {
			return errors.New("INVALID_MCP_PROFILE")
		}
		r.MCPScopes = scopes
	}
	if v, ok := parseEnvBool(getenv("BLACKDAGGER_NO_BROWSER")); ok {
		r.NoBrowser = v
	}
	if v, ok := parseEnvBool(getenv("BLACKDAGGER_VIEWER")); ok {
		r.Viewer = v
	}
	return nil
}

// ReadPrivateSecretFile validates ownership/mode (0600 on Unix) and reads a single-line secret.
func ReadPrivateSecretFile(path string, isMCP bool) (string, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 256 || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
		return "", errors.New("PRIVATE_FILE_REQUIRED")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", errors.New("INVALID_SECRET")
	}
	val := strings.TrimSpace(string(raw))
	if len(val) < 32 || strings.ContainsAny(val, "\r\n") {
		return "", errors.New("INVALID_SECRET")
	}
	if isMCP && !mcpKeyRE.MatchString(val) {
		return "", errors.New("INVALID_MCP_KEY")
	}
	return val, nil
}

func randomHexKey() (string, error) {
	var b [24]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func ensureSecretFile(path string, isMCP bool, avoid ...string) (string, error) {
	if _, err := os.Lstat(path); err == nil {
		val, readErr := ReadPrivateSecretFile(path, isMCP)
		if readErr != nil {
			return "", readErr
		}
		for _, other := range avoid {
			if other != "" && val == other {
				return "", errors.New("DUPLICATE_SECRET")
			}
		}
		return val, nil
	}
	for range 8 {
		val, err := randomHexKey()
		if err != nil {
			return "", err
		}
		dup := false
		for _, other := range avoid {
			if other != "" && val == other {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		if err := atomicfile.Replace(path, []byte(val+"\n")); err != nil {
			return "", err
		}
		return val, nil
	}
	return "", errors.New("SECRET_GENERATION_FAILED")
}

// ProvisionAllInOne ensures that a workspace has blackdagger.yaml and distinct
// 0600 secret files ready for zero-config `blackdagger start-all`.
// Existing files and explicit user overrides are always preserved.
func ProvisionAllInOne(dir string, resolved *ResolvedConfig) (*Provisioned, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	secretsDir := filepath.Join(dir, "secrets")
	if err := os.MkdirAll(secretsDir, 0700); err != nil {
		return nil, err
	}
	clientsDir := filepath.Join(dir, "clients")
	if err := os.MkdirAll(clientsDir, 0700); err != nil {
		return nil, err
	}
	out := &Provisioned{
		ConfigPath: resolved.ConfigPath,
		ClientsDir: clientsDir,
	}
	if out.ConfigPath == "" {
		out.ConfigPath = filepath.Join(dir, DefaultConfigName)
	}
	if _, err := os.Lstat(out.ConfigPath); os.IsNotExist(err) {
		starter := DefaultAllInOneConfig()
		if resolved.PortExplicit {
			starter.Port = intPtr(resolved.Port)
		}
		if resolved.Base != "" {
			starter.Base = resolved.Base
		}
		if resolved.AdminUser != "" {
			starter.AdminUser = resolved.AdminUser
		}
		starter.SystemTerminal = boolPtr(resolved.SystemTerminal)
		starter.HostShell = boolPtr(resolved.HostShell)
		starter.MCP.Enabled = boolPtr(resolved.MCPEnabled)
		starter.MCP.Review = boolPtr(resolved.MCPReview)
		starter.MCP.Scopes = append([]string(nil), resolved.MCPScopes...)
		if err := SaveConfigFile(out.ConfigPath, starter); err != nil {
			return nil, err
		}
		out.ConfigCreated = true
		resolved.ConfigExists = true
	}

	// Operator key
	if resolved.AccessFile != "" {
		k, err := ReadPrivateSecretFile(resolved.AccessFile, false)
		if err != nil {
			return nil, errors.New("PRIVATE_ACCESS_FILE_REQUIRED")
		}
		out.AccessFile = resolved.AccessFile
		out.OperatorKey = k
	} else {
		p := filepath.Join(secretsDir, "operator.key")
		k, err := ensureSecretFile(p, false)
		if err != nil {
			return nil, err
		}
		out.AccessFile = p
		out.OperatorKey = k
	}

	// Dedicated admin key
	if resolved.AdminAccessFile != "" {
		k, err := ReadPrivateSecretFile(resolved.AdminAccessFile, false)
		if err != nil {
			return nil, errors.New("PRIVATE_ADMIN_ACCESS_FILE_REQUIRED")
		}
		if k == out.OperatorKey {
			return nil, errors.New("INVALID_ADMIN_ACCESS")
		}
		out.AdminAccessFile = resolved.AdminAccessFile
		out.AdminKey = k
	} else {
		p := filepath.Join(secretsDir, "admin.key")
		k, err := ensureSecretFile(p, false, out.OperatorKey)
		if err != nil {
			return nil, err
		}
		out.AdminAccessFile = p
		out.AdminKey = k
	}

	// Dedicated MCP bearer key (only when MCP is enabled)
	if resolved.MCPEnabled {
		if resolved.MCPKeyFile != "" {
			k, err := ReadPrivateSecretFile(resolved.MCPKeyFile, true)
			if err != nil {
				return nil, errors.New("PRIVATE_KEY_FILE_REQUIRED")
			}
			if k == out.OperatorKey || k == out.AdminKey {
				return nil, errors.New("INVALID_MCP_KEY")
			}
			out.MCPKeyFile = resolved.MCPKeyFile
			out.MCPKey = k
		} else {
			p := filepath.Join(secretsDir, "mcp.key")
			k, err := ensureSecretFile(p, true, out.OperatorKey, out.AdminKey)
			if err != nil {
				return nil, err
			}
			out.MCPKeyFile = p
			out.MCPKey = k
		}
	}
	return out, nil
}

// WriteClientSnippets writes ready-to-use MCP client configurations under <dir>/clients/.
// Raw secrets are never embedded in JSON files; clients read BD_MCP_TOKEN from the environment.
func WriteClientSnippets(clientsDir, mcpURL, mcpKeyFile string) error {
	if clientsDir == "" || mcpURL == "" {
		return nil
	}
	if err := os.MkdirAll(clientsDir, 0700); err != nil {
		return err
	}
	claude := fmt.Sprintf(`{
  "mcpServers": {
    "blackdagger": {
      "type": "http",
      "url": %q,
      "headers": {
        "Authorization": "Bearer ${BD_MCP_TOKEN}"
      }
    }
  }
}
`, mcpURL)
	if err := atomicfile.Replace(filepath.Join(clientsDir, "claude-mcp.json"), []byte(claude)); err != nil {
		return err
	}
	generic := fmt.Sprintf(`{
  "mcpServers": {
    "blackdagger": {
      "url": %q,
      "headers": {
        "Authorization": "Bearer ${BD_MCP_TOKEN}"
      }
    }
  }
}
`, mcpURL)
	if err := atomicfile.Replace(filepath.Join(clientsDir, "generic-mcp.json"), []byte(generic)); err != nil {
		return err
	}
	codexSh := fmt.Sprintf(`#!/usr/bin/env sh
# Export the workspace MCP key and register BlackDagger in OpenAI Codex.
export BD_MCP_TOKEN="$(cat %q)"
codex mcp add blackdagger --url %q --bearer-token-env-var BD_MCP_TOKEN
`, mcpKeyFile, mcpURL)
	if err := atomicfile.Replace(filepath.Join(clientsDir, "codex-setup.sh"), []byte(codexSh)); err != nil {
		return err
	}
	codexPs1 := fmt.Sprintf(`# Export the workspace MCP key and register BlackDagger in OpenAI Codex (PowerShell).
$env:BD_MCP_TOKEN = (Get-Content -Raw %q).Trim()
codex mcp add blackdagger --url %q --bearer-token-env-var BD_MCP_TOKEN
`, mcpKeyFile, mcpURL)
	return atomicfile.Replace(filepath.Join(clientsDir, "codex-setup.ps1"), []byte(codexPs1))
}
