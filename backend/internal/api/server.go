// Package api exposes the versioned REST API, the agent ingest protocol and
// optional static hosting for the built frontend.
package api

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mediahub/internal/config"
	"mediahub/internal/hub"
)

type Server struct {
	cfg       config.Config
	svc       *hub.Service
	mux       *http.ServeMux
	indexHTML string
	indexOK   bool
}

func NewServer(cfg config.Config, svc *hub.Service) *Server {
	s := &Server{cfg: cfg, svc: svc, mux: http.NewServeMux()}
	s.loadStatic()
	s.routes()
	return s
}

func (s *Server) loadStatic() {
	dir := s.cfg.StaticDir
	if dir == "" {
		return
	}
	index := filepath.Join(dir, "index.html")
	if b, err := os.ReadFile(index); err == nil {
		s.indexHTML = string(b)
		s.indexOK = true
		log.Printf("serving frontend from %s", dir)
	} else {
		log.Printf("static frontend not ready at %s (dev mode uses Vite)", dir)
	}
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /health", s.handleHealth)
	s.mux.HandleFunc("GET /api/v1/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/v1/system/info", s.handleSystemInfo)
	s.mux.HandleFunc("GET /api/v1/stats", s.handleStats)
	s.mux.HandleFunc("GET /api/v1/tags", s.handleTags)

	s.mux.HandleFunc("GET /api/v1/assets", s.handleListAssets)
	s.mux.HandleFunc("GET /api/v1/assets/{id}", s.handleGetAsset)
	s.mux.HandleFunc("PATCH /api/v1/assets/{id}", s.handlePatchAsset)

	s.mux.HandleFunc("GET /api/v1/nodes", s.handleListNodes)
	s.mux.HandleFunc("DELETE /api/v1/nodes/{id}", s.handleDeleteNode)

	s.mux.HandleFunc("GET /api/v1/sources", s.handleListSources)
	s.mux.HandleFunc("POST /api/v1/sources", s.handleCreateSource)
	s.mux.HandleFunc("DELETE /api/v1/sources/{id}", s.handleDeleteSource)
	s.mux.HandleFunc("POST /api/v1/sources/{id}/scan", s.handleScanSource)
	s.mux.HandleFunc("GET /api/v1/sources/{id}/status", s.handleSourceStatus)

	s.mux.HandleFunc("GET /api/v1/integrations", s.handleListIntegrations)
	s.mux.HandleFunc("POST /api/v1/integrations", s.handleCreateIntegration)
	s.mux.HandleFunc("DELETE /api/v1/integrations/{id}", s.handleDeleteIntegration)

	// Agent protocol (hash key / agent token protected)
	s.mux.HandleFunc("POST /api/v1/agent/register", s.handleAgentRegister)
	s.mux.HandleFunc("POST /api/v1/agent/heartbeat", s.handleAgentHeartbeat)
	s.mux.HandleFunc("POST /api/v1/agent/sync", s.handleAgentSync)

	// Catch-all for SPA / static assets; unknown /api/* paths are rejected inside handleStatic.
	s.mux.HandleFunc("/", s.handleStatic)
}

func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		status := &statusWriter{ResponseWriter: w, status: http.StatusOK}

		// Home Assistant ingress prefixes every request with /api/hassio_ingress/<token>.
		if prefix := ingressPrefix(r); prefix != "" {
			p := r.URL.Path
			if p == prefix {
				r.URL.Path = "/"
			} else if strings.HasPrefix(p, prefix+"/") {
				r.URL.Path = strings.TrimPrefix(p, prefix)
			}
		}

		s.setCORSHeaders(status, r)
		if r.Method == http.MethodOptions {
			status.WriteHeader(http.StatusNoContent)
			return
		}
		if !s.authorized(r) {
			writeError(status, http.StatusUnauthorized, "未授权")
			logRequest(r, status.status, started)
			return
		}
		status.Header().Set("X-Content-Type-Options", "nosniff")
		s.mux.ServeHTTP(status, r)
		logRequest(r, status.status, started)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	return w.ResponseWriter.Write(b)
}

func logRequest(r *http.Request, status int, started time.Time) {
	if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/health" {
		log.Printf("%s %s -> %d (%dms)", r.Method, r.URL.Path, status, time.Since(started).Milliseconds())
	}
}

func ingressPrefix(r *http.Request) string {
	prefix := strings.TrimRight(r.Header.Get("X-Ingress-Path"), "/")
	if !strings.HasPrefix(prefix, "/") || strings.ContainsAny(prefix, "<>\"' \t\r\n") {
		return ""
	}
	return prefix
}

func (s *Server) setCORSHeaders(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return
	}
	allowed := false
	for _, o := range s.cfg.CORSOrigins {
		if o == "*" || o == origin {
			allowed = true
			break
		}
	}
	if !allowed {
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Agent-Token")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	w.Header().Set("Vary", "Origin")
}

func (s *Server) authorized(r *http.Request) bool {
	path := r.URL.Path
	if strings.HasPrefix(path, "/api/v1/agent/") {
		if s.cfg.AgentToken == "" {
			return true
		}
		return r.Header.Get("X-Agent-Token") == s.cfg.AgentToken
	}
	if strings.HasPrefix(path, "/api/v1/") && s.cfg.APIToken != "" {
		auth := r.Header.Get("Authorization")
		return auth == "Bearer "+s.cfg.APIToken
	}
	return true
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusNotFound, "接口不存在")
		return
	}
	ancestors := s.cfg.FrameAncestors
	if len(ancestors) == 0 {
		ancestors = []string{"*"}
	}
	w.Header().Set("Content-Security-Policy", "frame-ancestors "+strings.Join(ancestors, " "))
	if !s.indexOK {
		writeJSON(w, http.StatusOK, map[string]any{
			"name":    "家庭资源中心",
			"message": "API 已就绪，前端尚未构建（开发模式请访问 Vite 5173）",
			"api":     "/api/v1",
		})
		return
	}
	reqPath := strings.TrimPrefix(r.URL.Path, "/")
	if reqPath != "" && !strings.HasPrefix(reqPath, "api/") {
		candidate := filepath.Join(s.cfg.StaticDir, filepath.FromSlash(reqPath))
		if absDir, err := filepath.Abs(s.cfg.StaticDir); err == nil {
			if absFile, err := filepath.Abs(candidate); err == nil && strings.HasPrefix(absFile, absDir+string(filepath.Separator)) {
				if st, err := os.Stat(absFile); err == nil && !st.IsDir() {
					http.ServeFile(w, r, absFile)
					return
				}
			}
		}
	}
	html := s.indexHTML
	if prefix := ingressPrefix(r); prefix != "" {
		html = strings.Replace(html, `<base href="/"`, `<base href="`+prefix+`/"`, 1)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write([]byte(html))
}

// ---------------- JSON helpers ----------------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeServiceError(w http.ResponseWriter, err error) {
	var he *hub.Error
	if errors.As(err, &he) {
		writeError(w, he.Status, he.Message)
		return
	}
	log.Printf("internal error: %v", err)
	writeError(w, http.StatusInternalServerError, "服务器内部错误")
}

func decodeBody(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 16<<20))
	if err := dec.Decode(dst); err != nil {
		return errors.New("请求体不是合法的 JSON")
	}
	return nil
}
