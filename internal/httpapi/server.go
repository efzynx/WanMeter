package httpapi

import (
	"crypto/subtle"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"wanmeter/internal/config"
	"wanmeter/internal/storage"
	"wanmeter/web"
)

// Server implements WanMeter's HTTP API and embedded dashboard.
type Server struct {
	store               *storage.Store
	loc                 *time.Location
	tzName              string
	pollInterval        time.Duration
	pollIntervalFn      func() time.Duration
	pollIntervalUpdater func(time.Duration)
	authToken           string
	basicUser           string
	basicPass           string
	version             string
	logger              *slog.Logger
	now                 func() time.Time
}

// New creates an HTTP server handler set.
func New(cfg config.Config, store *storage.Store, logger *slog.Logger, version string) *Server {
	loc := cfg.Location
	if loc == nil {
		loc = time.UTC
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{
		store:        store,
		loc:          loc,
		tzName:       cfg.Timezone,
		pollInterval: cfg.PollInterval,
		authToken:    cfg.AuthToken,
		basicUser:    cfg.AuthBasicUser,
		basicPass:    cfg.AuthBasicPass,
		version:      version,
		logger:       logger,
		now:          time.Now,
	}
}

// SetClock overrides the clock for tests.
func (s *Server) SetClock(fn func() time.Time) {
	if fn != nil {
		s.now = fn
	}
}

// SetPollIntervalProvider supplies the live collector polling interval.
func (s *Server) SetPollIntervalProvider(fn func() time.Duration) {
	s.pollIntervalFn = fn
}

// SetPollIntervalUpdater is called after the poll interval setting is saved.
func (s *Server) SetPollIntervalUpdater(fn func(time.Duration)) {
	s.pollIntervalUpdater = fn
}

func (s *Server) currentPollInterval() time.Duration {
	if s.pollIntervalFn != nil {
		if d := s.pollIntervalFn(); d > 0 {
			return d
		}
	}
	if s.pollInterval > 0 {
		return s.pollInterval
	}
	return 60 * time.Second
}

// Handler returns the full HTTP handler with security headers and auth.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/ready", s.handleReady)
	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/usage", s.handleUsage)
	mux.HandleFunc("/api/usage/daily", s.handleDaily)
	mux.HandleFunc("/api/usage/hourly", s.handleHourly)
	mux.HandleFunc("/api/usage/monthly", s.handleMonthly)
	mux.HandleFunc("/api/settings", s.handleSettings)
	mux.HandleFunc("/api/quota", s.handleQuota)
	mux.HandleFunc("/api/export.csv", s.handleExportCSV)
	mux.HandleFunc("/api/", s.handleAPINotFound)
	mux.HandleFunc("/", s.handleStatic)
	return s.withSecurity(s.withAuth(mux))
}

func (s *Server) withSecurity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'self'")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) authEnabled() bool {
	return s.authToken != "" || s.basicUser != ""
}

func (s *Server) withAuth(next http.Handler) http.Handler {
	if !s.authEnabled() {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.authorized(r) {
			w.Header().Set("WWW-Authenticate", `Basic realm="WanMeter", charset="UTF-8"`)
			writeError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) authorized(r *http.Request) bool {
	auth := r.Header.Get("Authorization")
	if s.authToken != "" {
		if strings.HasPrefix(auth, "Bearer ") {
			token := strings.TrimPrefix(auth, "Bearer ")
			if constantEqual(token, s.authToken) {
				return true
			}
		}
	}
	user, pass, ok := r.BasicAuth()
	if ok {
		if s.basicUser != "" && constantEqual(user, s.basicUser) && constantEqual(pass, s.basicPass) {
			return true
		}
		if s.authToken != "" && user != "" && constantEqual(pass, s.authToken) {
			return true
		}
	}
	return false
}

func constantEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only GET and HEAD are allowed")
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" {
		name = "index.html"
	}
	if !fs.ValidPath(name) || strings.Contains(name, "..") {
		http.NotFound(w, r)
		return
	}
	data, err := fs.ReadFile(web.FS(), name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ct := contentTypeFor(name)
	w.Header().Set("Content-Type", ct)
	if name == "index.html" {
		w.Header().Set("Cache-Control", "no-cache")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=300")
	}
	if r.Method == http.MethodHead {
		w.Header().Set("Content-Length", itoa(len(data)))
		return
	}
	_, _ = w.Write(data)
}

func contentTypeFor(name string) string {
	switch {
	case strings.HasSuffix(name, ".html"):
		return "text/html; charset=utf-8"
	case strings.HasSuffix(name, ".css"):
		return "text/css; charset=utf-8"
	case strings.HasSuffix(name, ".js"):
		return "text/javascript; charset=utf-8"
	case strings.HasSuffix(name, ".svg"):
		return "image/svg+xml"
	case strings.HasSuffix(name, ".ico"):
		return "image/x-icon"
	default:
		return "application/octet-stream"
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorEnvelope{Error: errorBody{Code: code, Message: message}})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(true)
	_ = enc.Encode(v)
}

func requireMethod(w http.ResponseWriter, r *http.Request, methods ...string) bool {
	for _, m := range methods {
		if r.Method == m {
			return true
		}
	}
	w.Header().Set("Allow", strings.Join(methods, ", "))
	writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	return false
}
