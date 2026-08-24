package httpapi

import (
	"aurora-campaign-coordinator/internal/service"
	"encoding/json"
	"net/http"
	"strings"
)

type Server struct {
	svc *service.Service
	mux *http.ServeMux
}

func New(svc *service.Service) *Server {
	s := &Server{svc: svc, mux: http.NewServeMux()}
	s.routes()
	return s
}
func (s *Server) Handler() http.Handler { return s.mux }
func (s *Server) routes() {
	s.mux.HandleFunc("/health", s.health)
	s.mux.HandleFunc("/catalog/targets", s.catalog)
	s.mux.HandleFunc("/demo/compose", s.demoCompose)
	s.mux.HandleFunc("/demo/compile", s.demoCompile)
	s.mux.HandleFunc("/demo/execute-seal", s.demoExecuteSeal)
	s.mux.HandleFunc("/campaigns", s.campaigns)
	s.mux.HandleFunc("/campaigns/", s.campaignAction)
	s.mux.HandleFunc("/insights/", s.insights)
}
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": "business_error", "message": err.Error()}})
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	health := s.svc.Health()
	writeJSON(w, 200, health)
}
func (s *Server) catalog(w http.ResponseWriter, r *http.Request) {
	entries := catalogEntries()
	writeJSON(w, 200, map[string]any{"kind": "catalog", "entries": entries, "request_id": requestID(r)})
}
func catalogEntries() []map[string]any {
	return []map[string]any{{"name": "vega", "band": "g"}, {"name": "sirius", "band": "r"}, {"name": "betelgeuse", "band": "i"}}
}
func (s *Server) campaigns(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, 405, errMethod)
	}
	var req struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, err)
		return
	}
	c, err := s.svc.Create(req.Title)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	writeJSON(w, 201, c)
}
func (s *Server) campaignAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		writeError(w, 404, errNotFound)
		return
	}
	id, action := parts[1], parts[2]
	if r.Method != "POST" {
		writeError(w, 405, errMethod)
		return
	}
	switch action {
	case "targets":
		s.addTarget(w, r, id)
	case "compile":
		s.compile(w, r, id)
	case "execute":
		s.execute(w, r, id)
	case "seal":
		s.seal(w, r, id)
	default:
		writeError(w, 404, errNotFound)
	}
}
