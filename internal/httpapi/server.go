package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"edgeweave/internal/domain"
	"edgeweave/internal/workflow"
)

type Server struct {
	service *workflow.Service
	logger  *slog.Logger
	http    *http.Server
}

func New(service *workflow.Service, logger *slog.Logger) *Server {
	s := &Server{service: service, logger: logger}
	s.http = &http.Server{Handler: s.routes(), ReadHeaderTimeout: 3 * time.Second}
	return s
}

func (s *Server) Handler() http.Handler { return s.routes() }
func (s *Server) ListenAndServe(addr string) error {
	s.http.Addr = addr
	return s.http.ListenAndServe()
}
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/v1/releases", s.releases)
	mux.HandleFunc("/v1/releases/", s.release)
	return requestID(mux)
}

func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", r.Header.Get("X-Request-ID"))
		next.ServeHTTP(w, r)
	})
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) releases(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, map[string]any{"releases": s.service.List(r.URL.Query().Get("application"))})
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}
	var req CreateReleaseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}
	summary, err := s.service.Create(req.Plan, req.Actor, r.Header.Get("Idempotency-Key"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, SummaryResponse{Summary: summary})
}

func (s *Server) release(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		writeError(w, http.StatusNotFound, "发布不存在")
		return
	}
	id := parts[2]
	if len(parts) == 4 && parts[3] == "events" {
		s.handleEvents(w, r, id)
		return
	}
	if len(parts) == 4 && parts[3] == "commands" {
		s.handleCommand(w, r, id)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}
	release, err := s.service.Get(id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ReleaseResponse{Release: release})
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request, id string) {
	var since uint64
	_, _ = fmtUint(r.URL.Query().Get("since"), &since)
	result, err := s.service.Events(id, since)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, EventsResponse{Events: result})
}

func (s *Server) handleCommand(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}
	var req CommandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}
	options := []func(*domain.Command){}
	if req.WaveID != "" {
		options = append(options, workflow.WithWave(req.WaveID))
	}
	if req.NodeID != "" {
		options = append(options, workflow.WithNode(req.NodeID))
	}
	if req.Reason != "" {
		options = append(options, workflow.WithReason(req.Reason))
	}
	summary, err := workflow.NewCommandBus(s.service).Dispatch(r.Context(), req.CommandID, id, req.Kind, req.Actor, options...)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, SummaryResponse{Summary: summary})
}
