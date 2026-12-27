package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
	"github.com/Pristen-Colasso/GOCONCUR/internal/snapshot"
)

// writeJSON writes a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
	}
}

// writeError writes a structured JSON error response.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (s *Server) serveStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	snap, err := snapshot.Capture(ctx, "goconcur-api", "0.3.0")
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to capture status: %v", err))
		return
	}

	view := snap.ToView()
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) serveListSnapshots(w http.ResponseWriter, r *http.Request) {
	summaries, err := snapshot.List(s.cfg.StorageDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to list snapshots: %v", err))
		return
	}

	if summaries == nil {
		summaries = []snapshot.SnapshotSummary{} // Return empty array, not null
	}
	writeJSON(w, http.StatusOK, summaries)
}

func (s *Server) serveGetSnapshot(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "Snapshot ID is required")
		return
	}

	snap, err := snapshot.Load(s.cfg.StorageDir, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, "Snapshot not found")
			return
		}
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to load snapshot: %v", err))
		return
	}

	writeJSON(w, http.StatusOK, snap)
}

func (s *Server) serveCompareSnapshots(w http.ResponseWriter, r *http.Request) {
	idA := r.URL.Query().Get("id1")
	idB := r.URL.Query().Get("id2")

	if idA == "" || idB == "" {
		writeError(w, http.StatusBadRequest, "Both id1 and id2 query parameters are required")
		return
	}

	snapA, err := snapshot.Load(s.cfg.StorageDir, idA)
	if err != nil {
		writeError(w, http.StatusNotFound, fmt.Sprintf("Snapshot A not found: %v", err))
		return
	}

	snapB, err := snapshot.Load(s.cfg.StorageDir, idB)
	if err != nil {
		writeError(w, http.StatusNotFound, fmt.Sprintf("Snapshot B not found: %v", err))
		return
	}

	comp, err := snapshot.Compare(snapA, snapB)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to compare: %v", err))
		return
	}

	writeJSON(w, http.StatusOK, comp)
}

func (s *Server) serveDiagnose(w http.ResponseWriter, r *http.Request) {
	if s.cfg.DiagEngine == nil {
		writeError(w, http.StatusInternalServerError, "Diagnostic engine not configured")
		return
	}

	summaries, err := snapshot.List(s.cfg.StorageDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to list snapshots: %v", err))
		return
	}

	var views []*model.SnapshotView
	for _, sum := range summaries {
		snap, err := snapshot.Load(s.cfg.StorageDir, sum.ID)
		if err != nil {
			continue // Skip unreadable snapshots
		}
		views = append(views, snap.ToView())
	}

	findings, err := s.cfg.DiagEngine.Analyze(views)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("Analysis failed: %v", err))
		return
	}

	if findings == nil {
		findings = []model.Finding{}
	}
	writeJSON(w, http.StatusOK, findings)
}

func (s *Server) serveGetProfile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "Snapshot ID is required")
		return
	}

	profileType := r.URL.Query().Get("type")
	if profileType == "" {
		profileType = "goroutine" // Default
	}

	snap, err := snapshot.Load(s.cfg.StorageDir, id)
	if err != nil {
		writeError(w, http.StatusNotFound, fmt.Sprintf("Snapshot not found: %v", err))
		return
	}

	var data []byte
	var contentType string

	switch profileType {
	case "goroutine":
		if snap.GoroutineProfile == nil {
			writeError(w, http.StatusNotFound, "Goroutine profile not available")
			return
		}
		data = snap.GoroutineProfile.Data
		contentType = "text/plain"
	case "mutex":
		if snap.MutexProfile == nil {
			writeError(w, http.StatusNotFound, "Mutex profile not available")
			return
		}
		data = snap.MutexProfile.Data
		contentType = "text/plain"
	case "block":
		if snap.BlockProfile == nil {
			writeError(w, http.StatusNotFound, "Block profile not available")
			return
		}
		data = snap.BlockProfile.Data
		contentType = "text/plain"
	default:
		writeError(w, http.StatusBadRequest, "Invalid profile type. Use 'goroutine', 'mutex', or 'block'")
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}
