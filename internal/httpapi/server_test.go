package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"edgeweave/internal/domain"
	"edgeweave/internal/storage"
	"edgeweave/internal/workflow"
)

func TestHTTPCreateAndReadRelease(t *testing.T) {
	service, err := workflow.NewService(storage.New(filepath.Join(t.TempDir(), "data")), workflow.Simulator{})
	if err != nil {
		t.Fatal(err)
	}
	server := New(service, nil)
	body, _ := json.Marshal(CreateReleaseRequest{Actor: "http-test", Plan: domain.ReleasePlan{Application: "a", Version: "v", WaveSize: 1, Nodes: []domain.NodeInput{{Name: "n", Region: "r"}}}})
	create := httptest.NewRequest(http.MethodPost, "/v1/releases", bytes.NewReader(body))
	create.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, create)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", rec.Code, rec.Body.String())
	}
	var response SummaryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	read := httptest.NewRequest(http.MethodGet, "/v1/releases/"+response.Summary.ID, nil)
	rec = httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, read)
	if rec.Code != http.StatusOK {
		t.Fatalf("read status=%d", rec.Code)
	}
}
