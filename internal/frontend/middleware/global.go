package middleware

import (
	"context"
	"net"
	"net/http"
	"strings"

	"github.com/ErdemOzgen/blackdagger/internal/logger"
	"github.com/go-chi/chi/v5/middleware"
)

func SetupGlobalMiddleware(handler http.Handler) http.Handler {
	next := handler
	next = middleware.RequestID(next)
	if appLogger != nil {
		next = logging(next)
	} else {
		next = middleware.Logger(next)
	}
	next = middleware.Recoverer(next)

	if authToken != nil {
		next = TokenAuth("restricted", authToken.Token)(next)
	}

	if authBasic != nil {
		next = BasicAuth(
			"restricted",
			map[string]string{authBasic.Username: authBasic.Password},
		)(next)
	}
	next = cors(prefixChecker(next))

	return next
}

type authCtxKey struct{}

type authCtx struct {
	authenticated bool
}

func withAuthenticated(ctx context.Context) context.Context {
	return context.WithValue(ctx, authCtxKey{}, &authCtx{authenticated: true})
}

func isAuthenticated(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	auth, ok := ctx.Value(authCtxKey{}).(*authCtx)
	return ok && auth.authenticated
}

var (
	defaultHandler http.Handler
	authBasic      *AuthBasic
	authToken      *AuthToken
	appLogger      logger.Logger
	basePath       string
)

type Options struct {
	Handler   http.Handler
	AuthBasic *AuthBasic
	AuthToken *AuthToken
	Logger    logger.Logger
	BasePath  string
}

type AuthBasic struct {
	Username string
	Password string
}

type AuthToken struct {
	Token string
}

func Setup(opts *Options) {
	defaultHandler = opts.Handler
	authBasic = opts.AuthBasic
	authToken = opts.AuthToken
	appLogger = opts.Logger
	basePath = opts.BasePath
}

func prefixChecker(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			// If the request does not come from a proxy and the path is the root
			// path, redirect to the base path when one is set for convenience.
			if basePath != "" && r.URL.Path == "/" {
				http.Redirect(w, r, basePath, http.StatusSeeOther)
				return
			}
			http.StripPrefix(basePath, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasPrefix(r.URL.Path, "/api") {
					next.ServeHTTP(w, r)
				} else {
					defaultHandler.ServeHTTP(w, r)
				}
			})).ServeHTTP(w, r)
		})
}

func cors(h http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			host, _, err := net.SplitHostPort(r.Host)
			if err != nil {
				host = r.Host
			}
			if authBasic == nil && authToken == nil && host != "localhost" && !net.ParseIP(host).IsLoopback() {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			w.Header().Add("Vary", "Origin")
			if origin := r.Header.Get("Origin"); origin != "" {
				scheme := "http://"
				if r.TLS != nil {
					scheme = "https://"
				}
				if origin != scheme+r.Host {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			}
			if r.Method != http.MethodOptions {
				h.ServeHTTP(w, r)
			}
		})
}
