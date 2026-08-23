package httpapi

import (
	"aurora-campaign-coordinator/internal/campaign"
	"errors"
	"net/http"
	"strings"
)

var errMethod = errors.New("method not allowed")
var errNotFound = errors.New("route not found")

func (s *Server) addTarget(w http.ResponseWriter, r *http.Request, id string) {
	var target campaign.Target
	if err := decodeBody(r, &target); err != nil {
		writeError(w, 400, err)
		return
	}
	c, err := s.svc.AddTarget(id, target)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	writeJSON(w, 200, c)
}
func (s *Server) compile(w http.ResponseWriter, r *http.Request, id string) {
	var req struct {
		MoonAvoidance bool `json:"moon_avoidance"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, 400, err)
		return
	}
	c, err := s.svc.Compile(id, req.MoonAvoidance)
	if err != nil {
		writeError(w, 422, err)
		return
	}
	writeJSON(w, 200, c)
}
func (s *Server) execute(w http.ResponseWriter, r *http.Request, id string) {
	c, err := s.svc.Execute(id)
	if err != nil {
		writeError(w, 422, err)
		return
	}
	if len(c.Plan) != len(c.Runs) {
		writeError(w, 422, errors.New("execution ledger is incomplete"))
		return
	}
	for i := range c.Plan {
		if c.Plan[i].Sequence != c.Runs[i].Sequence {
			writeError(w, 422, errors.New("execution ledger order does not match plan"))
			return
		}
	}
	writeJSON(w, 200, c)
}
func (s *Server) seal(w http.ResponseWriter, r *http.Request, id string) {
	c, a, err := s.svc.Seal(id)
	if err != nil {
		writeError(w, 422, err)
		return
	}
	writeJSON(w, 200, map[string]any{"campaign": c, "artifact": a})
}
func (s *Server) demoCompose(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, 405, errMethod)
		return
	}
	c, err := s.svc.DemoCompose()
	if err != nil {
		writeError(w, 422, err)
		return
	}
	writeJSON(w, 200, map[string]any{"status": "draft", "campaign": c.Summary()})
}
func (s *Server) demoCompile(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, 405, errMethod)
		return
	}
	c, err := s.svc.DemoCompile()
	if err != nil {
		writeError(w, 422, err)
		return
	}
	writeJSON(w, 200, map[string]any{"status": "compiled", "campaign": c.Summary()})
}
func (s *Server) demoExecuteSeal(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, 405, errMethod)
		return
	}
	c, digest, err := s.svc.DemoExecuteSeal()
	if err != nil {
		writeError(w, 422, err)
		return
	}
	writeJSON(w, 200, map[string]any{"status": "sealed", "campaign": c.Summary(), "artifact_digest": digest})
}

func (s *Server) insights(w http.ResponseWriter, r *http.Request) {
	if !methodAllowed(r, http.MethodGet) {
		writeError(w, http.StatusMethodNotAllowed, errMethod)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/insights/")
	insight, err := s.svc.Insights(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, insight)
}
