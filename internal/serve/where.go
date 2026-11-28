package serve

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"

	"github.com/cruzambrociogl/archdoc/internal/core"
	"github.com/cruzambrociogl/archdoc/internal/semantic"
)

// Where AI runs, for Enhance with AI (the platform's docs/local-version.md §14.4, §18): what is chosen,
// by whom, and what this machine has — each provider with whether its key is set where archdoc
// started, never the key, and the local model servers with their models. Looking asks only the servers on this machine which models they have, and carries
// nothing from the repository. Only where the app can update: a published site has no AI to run.

func (s *Server) registerWhere() {
	s.mux.HandleFunc("GET /api/ai", s.aiWhere)
	s.mux.HandleFunc("GET /api/ai/enhanced", s.aiEnhanced)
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
		Where    string `json:"where"`
		Provider string `json:"provider"`
		URL      string `json:"url"`
		Model    string `json:"model"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		refuse(w, http.StatusBadRequest, "the body is not a choice of where AI runs")
		return
	}
	if err := semantic.Choose(semantic.Choice{Where: body.Where, Provider: body.Provider, URL: body.URL, Model: body.Model}); err != nil {
		code := http.StatusBadRequest
		if errors.Is(err, semantic.ErrSetByEnvironment) {
			code = http.StatusConflict
		}
		refuse(w, code, err.Error())
		return
	}
	send(w, map[string]any{"choice": semantic.Current(), "ready": semantic.Ready()})
}

// enhancedFile and memoryFile are package archdoc's EnhancedFile and the explanations' memory, beside
// the model.
const (
	enhancedFile = "enhanced.json"
	memoryFile   = "interpretations.json"
	// labelsFile is the descriptions a model wrote, remembered against what each was written about.
	labelsFile = "labels.json"
)

// aiEnhanced is what the button shows on every page (the platform's docs/local-version.md §14.3): the
// enhancements so far, newest first; what AI wrote of the latest version, and which model wrote each;
// and what is missing since — parts nothing has been written about. Read from files and the history
// alone: it looks at no server, and sends nothing.
func (s *Server) aiEnhanced(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	out := map[string]any{"history": []json.RawMessage{}}
	if b, err := os.ReadFile(filepath.Join(s.root, ".archdoc", enhancedFile)); err == nil {
		var list []json.RawMessage
		if json.Unmarshal(b, &list) == nil {
			out["history"] = list
		}
	}
	h, err := s.open()
	if err != nil {
		send(w, out)
		return
	}
	defer h.Close()
	v, err := h.Latest()
	if err != nil || v == nil {
		send(w, out)
		return
	}
	m := v.Model

	type written struct {
		Count int            `json:"count"`
		Of    int            `json:"of,omitempty"`
		Stale int            `json:"stale,omitempty"`
		By    map[string]int `json:"by"`
	}
	desc := written{By: map[string]int{}}
	parts := written{By: map[string]int{}}
	names := map[string]string{}
	for _, n := range m.Nodes {
		names[n.ID] = n.Name
		if n.Kind == core.Component {
			parts.Of++
		}
		if n.Description != "" && n.DescProv.Origin == core.Semantic {
			desc.Count++
			desc.By[n.DescProv.Note]++
		}
	}
	for _, x := range m.Explanations {
		if x.Stale {
			parts.Stale++
			continue
		}
		parts.Count++
		parts.By[x.Prov.Note]++
	}
	out["descriptions"], out["parts"] = desc, parts

	if b, err := os.ReadFile(filepath.Join(s.root, ".archdoc", interpretationFile)); err == nil {
		var it struct {
			Fingerprint string            `json:"fingerprint"`
			Features    []json.RawMessage `json:"features"`
			Review      []json.RawMessage `json:"review"`
			Calls       []struct {
				Model string `json:"model"`
			} `json:"calls"`
		}
		if json.Unmarshal(b, &it) == nil {
			by := []string{}
			for _, c := range it.Calls {
				if !slices.Contains(by, c.Model) {
					by = append(by, c.Model)
				}
			}
			out["system"] = map[string]any{"current": it.Fingerprint != "" && it.Fingerprint == v.Fingerprint, "by": by,
				"features": len(it.Features), "review": len(it.Review)}
		}
	}

	// Missing: the parts an enhancement would ask about now — new, or changed since their answer.
	mem := semantic.Memory{}
	if b, err := os.ReadFile(filepath.Join(s.root, ".archdoc", memoryFile)); err == nil {
		_ = json.Unmarshal(b, &mem)
	}
	missing := []map[string]string{}
	for _, p := range semantic.ExplainPlan(m, mem, "", 0) {
		missing = append(missing, map[string]string{"id": p.Element, "name": names[p.Element]})
	}
	out["missing"] = map[string]any{"parts": missing}
	send(w, out)
}
