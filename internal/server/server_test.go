package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Pristen-Colasso/GOCONCUR/internal/analyzer"
	"github.com/Pristen-Colasso/GOCONCUR/internal/snapshot"
)

func setupTestServer(t *testing.T) (*Server, string, string) {
	t.Helper()

	storageDir := t.TempDir()
	snap, err := snapshot.Capture(t.Context(), "test-api", "0.1.0")
	if err != nil {
		t.Fatalf("capture test snapshot: %v", err)
	}
	if err := snapshot.Save(storageDir, snap); err != nil {
		t.Fatalf("save test snapshot: %v", err)
	}

	engine := analyzer.NewDiagnosticEngine(
		&analyzer.SustainedGoroutineGrowthRule{},
		&analyzer.HighWaitingRatioRule{},
	)
	srv := New(Config{
		Addr:           ":0",
		StorageDir:     storageDir,
		DiagEngine:     engine,
		AllowedOrigins: []string{"*"},
	})
	return srv, storageDir, snap.ID
}

func TestListSnapshotsHandler(t *testing.T) {
	srv, _, _ := setupTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/snapshots", nil)
	rec := httptest.NewRecorder()

	srv.httpServer.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	var summaries []snapshot.SnapshotSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &summaries); err != nil {
		t.Fatalf("decode snapshots response: %v", err)
	}
	if len(summaries) != 1 {
		t.Errorf("expected 1 snapshot, got %d", len(summaries))
	}
}

func TestGetSnapshotNotFoundHandler(t *testing.T) {
	srv, _, _ := setupTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/snapshots/nonexistent", nil)
	rec := httptest.NewRecorder()

	srv.httpServer.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestDiagnoseHandler(t *testing.T) {
	srv, _, _ := setupTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/diagnose", nil)
	rec := httptest.NewRecorder()

	srv.httpServer.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	var findings []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &findings); err != nil {
		t.Fatalf("decode diagnose response: %v", err)
	}
	if findings == nil {
		t.Fatal("expected JSON array of findings")
	}
}

func TestGetProfileHandler(t *testing.T) {
	srv, _, snapshotID := setupTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/snapshots/"+snapshotID+"/profile?type=goroutine", nil)
	rec := httptest.NewRecorder()

	srv.httpServer.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "text/plain" {
		t.Errorf("expected Content-Type text/plain, got %q", got)
	}
	if rec.Body.Len() == 0 {
		t.Error("expected non-empty goroutine profile")
	}
}

func TestCORSHeaders(t *testing.T) {
	srv, _, _ := setupTestServer(t)
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/snapshots", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	rec := httptest.NewRecorder()

	srv.httpServer.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Errorf("expected CORS origin header, got %q", got)
	}
}
