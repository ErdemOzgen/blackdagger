package server

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/ErdemOzgen/blackdagger/internal/config"
	"github.com/ErdemOzgen/blackdagger/internal/frontend/gen/restapi"
	"github.com/ErdemOzgen/blackdagger/internal/gottyview"
	"github.com/ErdemOzgen/blackdagger/internal/logger"
	"github.com/go-openapi/loads"
	flags "github.com/jessevdk/go-flags"

	"github.com/ErdemOzgen/blackdagger/internal/frontend/gen/restapi/operations"
	pkgmiddleware "github.com/ErdemOzgen/blackdagger/internal/frontend/middleware"

	"github.com/go-chi/chi/v5"
)

type Server struct {
	systemTerminal bool
	started        time.Time
	funcsConfig    funcsConfig
	host           string
	port           int
	basicAuth      *BasicAuth
	adminAuth      *BasicAuth
	adminLogsDir   string
	auditMu        sync.Mutex
	authToken      *AuthToken
	tls            *config.TLS
	logger         logger.Logger
	server         *restapi.Server
	handlers       []Handler
	assets         fs.FS
}

type NewServerArgs struct {
	Host         string
	Port         int
	BasicAuth    *BasicAuth
	AdminAuth    *BasicAuth
	AdminLogsDir string
	AuthToken    *AuthToken
	TLS          *config.TLS
	Logger       logger.Logger
	Handlers     []Handler
	AssetsFS     fs.FS
	BasePath     string

	// Configuration for the frontend
	NavbarColor string
	NavbarTitle string
	APIBaseURL  string
	RemoteNodes []string
}

type BasicAuth struct {
	Username string
	Password string
}

type AuthToken struct {
	Token string
}

type Handler interface {
	Configure(api *operations.BlackdaggerAPI)
}

func New(params NewServerArgs) *Server {
	adminAuth := params.AdminAuth
	if adminAuth == nil {
		if u, p := os.Getenv("BLACKDAGGER_ADMIN_USERNAME"), os.Getenv("BLACKDAGGER_ADMIN_PASSWORD"); u != "" && p != "" {
			adminAuth = &BasicAuth{Username: u, Password: p}
		}
	}
	return &Server{
		host:         params.Host,
		port:         params.Port,
		basicAuth:    params.BasicAuth,
		adminAuth:    adminAuth,
		adminLogsDir: params.AdminLogsDir,
		authToken:    params.AuthToken,
		tls:          params.TLS,
		logger:       params.Logger,
		handlers:     params.Handlers,
		assets:       params.AssetsFS,
		funcsConfig: funcsConfig{
			NavbarColor: params.NavbarColor,
			NavbarTitle: params.NavbarTitle,
			BasePath:    params.BasePath,
			APIBaseURL:  params.APIBaseURL,
			RemoteNodes: params.RemoteNodes,
		},
	}
}

func (svr *Server) Shutdown() {
	if svr.server == nil {
		return
	}
	err := svr.server.Shutdown()
	if err != nil {
		svr.logger.Warn("Server shutdown", "error", err)
	}
}

func (svr *Server) Serve(ctx context.Context) error { return svr.ServeReady(ctx, nil) }
func (svr *Server) ServeReady(ctx context.Context, ready func(context.Context)) error {
	if svr.host == "localhost" {
		svr.host = "127.0.0.1"
	}
	if (svr.basicAuth != nil && (svr.basicAuth.Username == "" || svr.basicAuth.Password == "")) || (svr.authToken != nil && svr.authToken.Token == "") || (!net.ParseIP(svr.host).IsLoopback() && svr.authToken == nil && svr.basicAuth == nil) {
		return errors.New("non-loopback or incomplete authentication configuration")
	}

	svr.started = time.Now()
	svr.systemTerminal = gottyview.Enabled() && (svr.adminAuth != nil || svr.basicAuth != nil) && (net.ParseIP(svr.host).IsLoopback() || svr.tls != nil)

	middlewareOptions := &pkgmiddleware.Options{
		Handler:  svr.defaultRoutes(chi.NewRouter()),
		BasePath: svr.funcsConfig.BasePath,
		Logger:   svr.logger,
	}
	if svr.authToken != nil {
		middlewareOptions.AuthToken = &pkgmiddleware.AuthToken{
			Token: svr.authToken.Token,
		}
	}
	if svr.basicAuth != nil {
		middlewareOptions.AuthBasic = &pkgmiddleware.AuthBasic{
			Username: svr.basicAuth.Username,
			Password: svr.basicAuth.Password,
		}
	}
	pkgmiddleware.Setup(middlewareOptions)

	swaggerSpec, err := loads.Analyzed(restapi.SwaggerJSON, "")
	if err != nil {
		svr.logger.Error("Failed to load API spec", "error", err)
		return err
	}
	api := operations.NewBlackdaggerAPI(swaggerSpec)
	api.Logger = svr.logger.Infof
	for _, h := range svr.handlers {
		h.Configure(api)
	}

	svr.server = restapi.NewServer(api)
	defer svr.Shutdown()

	svr.server.Host = svr.host
	svr.server.Port = svr.port
	svr.server.ConfigureAPI()

	if svr.tls != nil {
		svr.server.TLSCertificate = flags.Filename(svr.tls.CertFile)
		svr.server.TLSCertificateKey = flags.Filename(svr.tls.KeyFile)
		svr.server.EnabledListeners = []string{"https"}
		svr.server.TLSHost = svr.host
		svr.server.TLSPort = svr.port
	}

	if err := svr.server.Listen(); err != nil {
		return err
	}
	run, stop := signal.NotifyContext(ctx, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer stop()
	if ready != nil {
		ready(run)
	}
	go func() { <-run.Done(); svr.Shutdown() }()
	err = svr.server.Serve()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
