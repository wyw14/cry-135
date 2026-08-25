package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type operationRequest struct {
	Action string  `json:"action"`
	Number int     `json:"number"`
	Value  float64 `json:"value"`
}

func defaultReadTimeout() time.Duration {
	return 5 * time.Second
}

func defaultWriteTimeout() time.Duration {
	return 15 * time.Second
}

func defaultIdleTimeout() time.Duration {
	return 60 * time.Second
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func readJSON(request *http.Request, value any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, 1024*1024))
	decoder.DisallowUnknownFields()
	return decoder.Decode(value)
}

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Health())
}

func (s *Server) dashboard(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Dashboard())
}

func (s *Server) operations(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"ring": s.runtime.RingState.Current(), "items": s.runtime.Operations()})
}

func (s *Server) createOperation(writer http.ResponseWriter, request *http.Request) {
	var input operationRequest
	if err := readJSON(request, &input); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	value, err := s.runOperation(input)
	if err != nil {
		s.runtime.RecordIncident("operations-api", "warning", err.Error())
		writeJSON(writer, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) runOperation(input operationRequest) (any, error) {
	switch input.Action {
	case "prepare":
		return s.runtime.PrepareRing(input.Number)
	case "stabilize-pressure":
		return s.runtime.StabilizePressure()
	case "start-excavation":
		return s.runtime.StartExcavation()
	case "suspend-excavation":
		return s.runtime.SuspendExcavation()
	case "switch-slurry-bypass":
		return s.runtime.Slurry.SwitchToBypass()
	case "begin-assembly":
		return s.runtime.BeginAssembly()
	case "lock-segments":
		return s.runtime.LockAllSegments(input.Value)
	case "complete-grout":
		return s.runtime.CompleteGrouting(input.Value)
	case "complete-survey":
		return s.runtime.CompleteSurvey()
	case "complete-ring":
		return s.runtime.CompleteRing()
	case "demonstrate":
		return s.runtime.RunDemonstration(input.Number)
	default:
		return nil, errors.New("unknown operation action")
	}
}
