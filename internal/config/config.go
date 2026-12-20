package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/adrg/xdg"
	"github.com/spf13/viper"
)

// Config represents the configuration for the server.
type Config struct {
	Host                string // Server host
	Port                int    // Server port
	Debug               bool   // Enable debug mode (verbose logging)
	BasePath            string
	APIBasePath         string
	APIBaseURL          string   // Base URL for API
	WorkDir             string   // Default working directory
	DAGs                string   // Location of DAG files
	Executable          string   // Executable path
	IsBasicAuth         bool     // Enable basic auth
	BasicAuthUsername   string   // Basic auth username
	BasicAuthPassword   string   // Basic auth password
	LogEncodingCharset  string   // Log encoding charset
	LogDir              string   // Log directory
	DataDir             string   // Data directory
	SuspendFlagsDir     string   // Suspend flags directory
	AdminLogsDir        string   // Directory for admin logs
	BaseConfig          string   // Common config file for all DAGs.
	NavbarColor         string   // Navbar color for the web UI
	NavbarTitle         string   // Navbar title for the web UI
	Env                 sync.Map // Store environment variables
	TLS                 *TLS     // TLS configuration
	IsAuthToken         bool     // Enable auth token for API
	AuthToken           string   // Auth token for API
	LatestStatusToday   bool     // Show latest status today or the latest status
	LogFormat           string   // Log format
	RemoteNodes         []RemoteNode
	SkipInitialDAGPulls bool   // Skip initial DAG pulls
	DAGRepo             string // DAG repository URL prefix
	LogForwarding       *LogForwardingConfig
}

type LogForwardingConfig struct {
	Enabled           bool              `mapstructure:"enabled"`
	SinkType          string            `mapstructure:"sinkType"`
	HTTPURL           string            `mapstructure:"httpURL"`
	TimeoutSec        int               `mapstructure:"timeoutSec"`
	Headers           map[string]string `mapstructure:"headers"`
	IncludeStepOutput bool              `mapstructure:"includeStepOutput"`
	QueueSize         int               `mapstructure:"queueSize"`
	MaxRetries        int               `mapstructure:"maxRetries"`
	InitialBackoffMS  int               `mapstructure:"initialBackoffMS"`
	MaxBackoffMS      int               `mapstructure:"maxBackoffMS"`
	MonitorEnabled    bool              `mapstructure:"monitorEnabled"`
	SourcesDirectory  string            `mapstructure:"sourcesDirectory"`
	MonitorHost       string            `mapstructure:"monitorHost"`
	MonitorPort       int               `mapstructure:"monitorPort"`
	MonitorBasePath   string            `mapstructure:"monitorBasePath"`
}

type TLS struct {
	CertFile string
	KeyFile  string
}

type RemoteNode struct {
	Name              string `mapstructure:"name"`
	APIBaseURL        string `mapstructure:"apiBaseURL"`
	IsBasicAuth       bool   `mapstructure:"isBasicAuth"`
	BasicAuthUsername string `mapstructure:"basicAuthUsername"`
	BasicAuthPassword string `mapstructure:"basicAuthPassword"`
	IsAuthToken       bool   `mapstructure:"isAuthToken"`
	AuthToken         string `mapstructure:"authToken"`
	SkipTLSVerify     bool   `mapstructure:"skipTLSVerify"`
}

var configLock sync.Mutex

func Load() (*Config, error) {
	configLock.Lock()
	defer configLock.Unlock()

	// Set default values for config keys.
	if err := setupViper(); err != nil {
		return nil, err
	}

	// Populate viper with environment variables.
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read cfg file: %w", err)
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cfg file: %w", err)
	}

	// Load legacy environment variables if they exist.
	loadLegacyEnvs(&cfg)

	// Set environment variables specified in the config file.
	cfg.Env.Range(func(k, v any) bool {
		if err := os.Setenv(k.(string), v.(string)); err != nil {
			log.Printf("failed to set env variable %s: %v", k, err)
		}
		return true
	})

	return &cfg, nil
}

const (
	// Application name.
	appName = "blackdagger"
)

var (
	envPrefix = strings.ToUpper(appName)
)

func setupViper() error {
	homeDir := getHomeDir()

	var xdgCfg XDGConfig
	xdgCfg.DataHome = xdg.DataHome
	xdgCfg.ConfigHome = filepath.Join(homeDir, ".config")
	if v := os.Getenv("XDG_CONFIG_HOME"); v != "" {
		xdgCfg.ConfigHome = v
	}

	r := newResolver("BLACKDAGGER_HOME", filepath.Join(homeDir, ".blackdagger"), xdgCfg)

	viper.AddConfigPath(r.configDir)

	// Check if viper already used a config file (provided with --config flag)
	if viper.GetViper().ConfigFileUsed() == "" {
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	viper.SetEnvPrefix(envPrefix)
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))

	// Bind environment variables with config keys.
	bindEnvs()

	// Set default values for config keys.
	viper.SetDefault("dags", r.dagsDir)
	viper.SetDefault("suspendFlagsDir", r.suspendFlagsDir)
	viper.SetDefault("dataDir", r.dataDir)
	viper.SetDefault("logDir", r.logsDir)
	viper.SetDefault("adminLogsDir", r.adminLogsDir)
	viper.SetDefault("baseConfig", r.baseConfigFile)
	viper.SetDefault("latestStatusToday", true)
	viper.SetDefault("skipInitialDAGPulls", true)
	viper.SetDefault("dagRepo", "https://github.com/ErdemOzgen/blackdagger-")
	viper.SetDefault("logForwarding.enabled", false)
	viper.SetDefault("logForwarding.sinkType", "http")
	viper.SetDefault("logForwarding.timeoutSec", 5)
	viper.SetDefault("logForwarding.includeStepOutput", false)
	viper.SetDefault("logForwarding.queueSize", 256)
	viper.SetDefault("logForwarding.maxRetries", 3)
	viper.SetDefault("logForwarding.initialBackoffMS", 100)
	viper.SetDefault("logForwarding.maxBackoffMS", 2000)
	viper.SetDefault("logForwarding.monitorEnabled", false)
	viper.SetDefault("logForwarding.monitorHost", "127.0.0.1")
	viper.SetDefault("logForwarding.monitorPort", 8091)
	viper.SetDefault("logForwarding.monitorBasePath", "/log-forwarding")
	// Logging configurations
	viper.SetDefault("logLevel", "info")
	viper.SetDefault("logFormat", "text")

	// Other defaults
	viper.SetDefault("host", "127.0.0.1")
	viper.SetDefault("port", "8080")
	viper.SetDefault("navbarTitle", "Blackdagger")
	viper.SetDefault("apiBaseURL", "/api/v1")
	viper.SetDefault("basePath", "")

	// Set executable path
	// This is used for invoking the workflow process on the server.
	return setExecutableDefault()
}

func getHomeDir() string {
	dir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("could not determine home directory: %v", err)
		return ""
	}
	return dir
}

func setExecutableDefault() error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}
	viper.SetDefault("executable", executable)
	return nil
}

func bindEnvs() {
	_ = viper.BindEnv("basePath", "BASE_PATH")
	// Server configurations
	_ = viper.BindEnv("logEncodingCharset", "BLACKDAGGER_LOG_ENCODING_CHARSET")
	_ = viper.BindEnv("navbarColor", "BLACKDAGGER_NAVBAR_COLOR")
	_ = viper.BindEnv("navbarTitle", "BLACKDAGGER_NAVBAR_TITLE")
	_ = viper.BindEnv("apiBaseURL", "BLACKDAGGER_API_BASE_URL")

	// Basic authentication
	_ = viper.BindEnv("isBasicAuth", "BLACKDAGGER_IS_BASICAUTH")
	_ = viper.BindEnv("basicAuthUsername", "BLACKDAGGER_BASICAUTH_USERNAME")
	_ = viper.BindEnv("basicAuthPassword", "BLACKDAGGER_BASICAUTH_PASSWORD")

	// TLS configurations
	_ = viper.BindEnv("tls.certFile", "BLACKDAGGER_CERT_FILE")
	_ = viper.BindEnv("tls.keyFile", "BLACKDAGGER_KEY_FILE")

	// Auth Token
	_ = viper.BindEnv("isAuthToken", "BLACKDAGGER_IS_AUTHTOKEN")
	_ = viper.BindEnv("authToken", "BLACKDAGGER_AUTHTOKEN")

	// Executables
	_ = viper.BindEnv("executable", "BLACKDAGGER_EXECUTABLE")

	// Directories and files
	_ = viper.BindEnv("dags", "BLACKDAGGER_DAGS_DIR")
	_ = viper.BindEnv("workDir", "BLACKDAGGER_WORK_DIR")
	_ = viper.BindEnv("baseConfig", "BLACKDAGGER_BASE_CONFIG")
	_ = viper.BindEnv("logDir", "BLACKDAGGER_LOG_DIR")
	_ = viper.BindEnv("dataDir", "BLACKDAGGER_DATA_DIR")
	_ = viper.BindEnv("suspendFlagsDir", "BLACKDAGGER_SUSPEND_FLAGS_DIR")
	_ = viper.BindEnv("adminLogsDir", "BLACKDAGGER_ADMIN_LOG_DIR")

	// Miscellaneous
	_ = viper.BindEnv("latestStatusToday", "BLACKDAGGER_LATEST_STATUS")
	_ = viper.BindEnv("skipInitialDAGPulls", "BLACKDAGGER_SKIP_INITIAL_DAG_PULLS")
	_ = viper.BindEnv("dagRepo", "BLACKDAGGER_DAG_REPO")
	_ = viper.BindEnv("logForwarding.enabled", "BLACKDAGGER_LOG_FORWARDING_ENABLED")
	_ = viper.BindEnv("logForwarding.sinkType", "BLACKDAGGER_LOG_FORWARDING_SINK_TYPE")
	_ = viper.BindEnv("logForwarding.httpURL", "BLACKDAGGER_LOG_FORWARDING_HTTP_URL")
	_ = viper.BindEnv("logForwarding.timeoutSec", "BLACKDAGGER_LOG_FORWARDING_TIMEOUT_SEC")
	_ = viper.BindEnv("logForwarding.includeStepOutput", "BLACKDAGGER_LOG_FORWARDING_INCLUDE_STEP_OUTPUT")
	_ = viper.BindEnv("logForwarding.queueSize", "BLACKDAGGER_LOG_FORWARDING_QUEUE_SIZE")
	_ = viper.BindEnv("logForwarding.maxRetries", "BLACKDAGGER_LOG_FORWARDING_MAX_RETRIES")
	_ = viper.BindEnv("logForwarding.initialBackoffMS", "BLACKDAGGER_LOG_FORWARDING_INITIAL_BACKOFF_MS")
	_ = viper.BindEnv("logForwarding.maxBackoffMS", "BLACKDAGGER_LOG_FORWARDING_MAX_BACKOFF_MS")
	_ = viper.BindEnv("logForwarding.monitorEnabled", "BLACKDAGGER_LOG_FORWARDING_MONITOR_ENABLED")
	_ = viper.BindEnv("logForwarding.sourcesDirectory", "BLACKDAGGER_LOG_FORWARDING_SOURCES_DIRECTORY")
	_ = viper.BindEnv("logForwarding.monitorHost", "BLACKDAGGER_LOG_FORWARDING_MONITOR_HOST")
	_ = viper.BindEnv("logForwarding.monitorPort", "BLACKDAGGER_LOG_FORWARDING_MONITOR_PORT")
	_ = viper.BindEnv("logForwarding.monitorBasePath", "BLACKDAGGER_LOG_FORWARDING_MONITOR_BASE_PATH")
}

func loadLegacyEnvs(cfg *Config) {
	// Load old environment variables if they exist.
	if v := os.Getenv("BLACKDAGGER__ADMIN_NAVBAR_COLOR"); v != "" {
		log.Println("BLACKDAGGER__ADMIN_NAVBAR_COLOR is deprecated. Use BLACKDAGGER_NAVBAR_COLOR instead.")
		cfg.NavbarColor = v
	}
	if v := os.Getenv("BLACKDAGGER__ADMIN_NAVBAR_TITLE"); v != "" {
		log.Println("BLACKDAGGER__ADMIN_NAVBAR_TITLE is deprecated. Use BLACKDAGGER_NAVBAR_TITLE instead.")
		cfg.NavbarTitle = v
	}
	if v := os.Getenv("BLACKDAGGER__ADMIN_PORT"); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			log.Println("BLACKDAGGER__ADMIN_PORT is deprecated. Use BLACKDAGGER_PORT instead.")
			cfg.Port = i
		}
	}
	if v := os.Getenv("BLACKDAGGER__ADMIN_HOST"); v != "" {
		log.Println("BLACKDAGGER__ADMIN_HOST is deprecated. Use BLACKDAGGER_HOST instead.")
		cfg.Host = v
	}
	if v := os.Getenv("BLACKDAGGER__DATA"); v != "" {
		log.Println("BLACKDAGGER__DATA is deprecated. Use BLACKDAGGER_DATA_DIR instead.")
		cfg.DataDir = v
	}
	if v := os.Getenv("BLACKDAGGER__SUSPEND_FLAGS_DIR"); v != "" {
		log.Println("BLACKDAGGER__SUSPEND_FLAGS_DIR is deprecated. Use BLACKDAGGER_SUSPEND_FLAGS_DIR instead.")
		cfg.SuspendFlagsDir = v
	}
	if v := os.Getenv("BLACKDAGGER__ADMIN_LOGS_DIR"); v != "" {
		log.Println("BLACKDAGGER__ADMIN_LOGS_DIR is deprecated. Use BLACKDAGGER_ADMIN_LOG_DIR instead.")
		cfg.AdminLogsDir = v
	}
}
