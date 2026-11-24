package serve

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/cruzambrociogl/archdoc/internal/semantic"
)

// Where AI runs, for Enhance with AI (the platform's docs/local-version.md §14.4): what is chosen, by
// whom, and what this machine has — a key where archdoc started, and the local model servers with
// their models. Looking asks only the servers on this machine which models they have, and carries
// nothing from the repository. Only where the app can update: a published site has no AI to run.

func (s *Server) registerWhere() {
	s.mux.HandleFunc("GET /api/ai", s.aiWhere)
	s.mux.HandleFunc("/api/ai/where", s.action(s.aiChoose))
}

// aiWhere is where AI runs now, and what was found.
func (s *Server) aiWhere(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.update == nil {
		send(w, map[string]any{"can": false})
		return
	}
	send(w, map[string]any{"can": true, "choice": semantic.Current(), "found": semantic.Look(r.Context()), "ready": semantic.Ready()})
}

// aiChoose remembers where AI runs, for this machine — refused when the environment decides.
func (s *Server) aiChoose(w http.ResponseWriter, r *http.Request) {
	if s.update == nil {
		refuse(w, http.StatusForbidden, switchedOff)
		return
	}
	var body struct {
		Where string `json:"where"`
		URL   string `json:"url"`
		Model string `json:"model"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		refuse(w, http.StatusBadRequest, "the body is not a choice of where AI runs")
		return
	}
	if err := semantic.Choose(body.Where, body.URL, body.Model); err != nil {
		code := http.StatusBadRequest
		if errors.Is(err, semantic.ErrSetByEnvironment) {
			code = http.StatusConflict
		}
		refuse(w, code, err.Error())
		return
	}
	send(w, map[string]any{"choice": semantic.Current(), "ready": semantic.Ready()})
}
