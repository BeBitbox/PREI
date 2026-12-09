package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testServer() *server {
	return &server{version: "test", token: "abc123", host: "127.0.0.1:4321"}
}

func do(t *testing.T, h http.Handler, host, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "http://"+host+path, nil)
	req.Host = host
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestIndexRequiresTokenAndHost(t *testing.T) {
	s := testServer()
	h := s.handler()

	if rec := do(t, h, s.host, "/abc123/"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "PREI") {
		t.Fatalf("index: code %d", rec.Code)
	}
	if rec := do(t, h, s.host, "/wrong/"); rec.Code != http.StatusNotFound {
		t.Errorf("wrong token: code %d", rec.Code)
	}
	if rec := do(t, h, s.host, "/"); rec.Code != http.StatusNotFound {
		t.Errorf("no token: code %d", rec.Code)
	}
	// DNS rebinding: right path, foreign Host header.
	if rec := do(t, h, "evil.example:4321", "/abc123/"); rec.Code != http.StatusForbidden {
		t.Errorf("foreign host: code %d", rec.Code)
	}
}

func TestStatusEndpoint(t *testing.T) {
	s := testServer()
	rec := do(t, s.handler(), s.host, "/abc123/api/status")
	if rec.Code != http.StatusOK {
		t.Fatalf("code %d", rec.Code)
	}
	var body struct {
		Assessment struct {
			Overall  string `json:"overall"`
			Headline string `json:"headline"`
		} `json:"assessment"`
		Report struct {
			SchemaVersion int `json:"schema_version"`
		} `json:"report"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Assessment.Overall == "" || body.Assessment.Headline == "" || body.Report.SchemaVersion != 1 {
		t.Errorf("unexpected body: %+v", body)
	}
	if !s.visited {
		t.Error("request should mark the page as visited")
	}
}
