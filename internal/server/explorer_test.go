package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"usb-resetter/internal/drives"
	"usb-resetter/internal/reset"
)

func TestOpenExplorerNormalizesLetter(t *testing.T) {
	engine := reset.New(true, drives.NewDemoStore())
	srv := New(Config{Demo: true, Preview: true, Lister: drives.NewDemoStore(), Engine: engine})

	body, _ := json.Marshal(map[string]string{"letter": `e:\`})
	req := httptest.NewRequest(http.MethodPost, "/api/open-explorer", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["opened"] != "E" {
		t.Fatalf("opened = %v, want E", payload["opened"])
	}
	if payload["path"] != `E:\` {
		t.Fatalf("path = %v, want E:\\", payload["path"])
	}
}

func TestOpenExplorerRejectsMissingLetter(t *testing.T) {
	engine := reset.New(true, drives.NewDemoStore())
	srv := New(Config{Demo: true, Preview: true, Lister: drives.NewDemoStore(), Engine: engine})

	req := httptest.NewRequest(http.MethodPost, "/api/open-explorer", bytes.NewReader([]byte(`{}`)))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400: %s", rec.Code, rec.Body.String())
	}
}
