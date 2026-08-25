package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type incidentRequest struct {
	Component string `json:"component"`
	Severity  string `json:"severity"`
	Message   string `json:"message"`
}

func (s *Server) equipment(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"ring": s.runtime.RingState.Current(), "items": s.runtime.Equipment()})
}

func (s *Server) interlocks(writer http.ResponseWriter, request *http.Request) {
	ringValue := s.runtime.RingState.Current()
	writeJSON(writer, http.StatusOK, map[string]any{"ring": ringValue, "permits": s.runtime.Permits(), "blocked": s.runtime.InterlockFlow.Blocked(ringValue.ID)})
}

func (s *Server) incidents(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"items": s.runtime.Incidents()})
}

func (s *Server) createIncident(writer http.ResponseWriter, request *http.Request) {
	var input incidentRequest
	if err := readJSON(request, &input); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if input.Component == "" || input.Severity == "" || input.Message == "" {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "incident fields are required"})
		return
	}
	writeJSON(writer, http.StatusCreated, s.runtime.RecordIncident(input.Component, input.Severity, input.Message))
}

func (s *Server) resolveIncident(writer http.ResponseWriter, request *http.Request) {
	id := chi.URLParam(request, "id")
	if !s.runtime.ResolveIncident(id) {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "incident not found"})
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"id": id, "resolved": true})
}

func (s *Server) Paths() []string {
	return []string{"/healthz", "/api/dashboard", "/api/operations", "/api/equipment", "/api/interlocks", "/api/incidents", "/web/operations.html", "/web/equipment.html", "/web/interlocks.html", "/web/incidents.html"}
}
