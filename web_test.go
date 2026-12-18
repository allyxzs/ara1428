package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var h map[string]any
	json.Unmarshal(rec.Body.Bytes(), &h)
	if h["ok"] != true || h["agente"] != "ara1428" || h["porta"] != float64(14280) {
		t.Fatalf("health %v", h)
	}
}
func TestDemoAndCheck(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "battery") {
		t.Fatalf("demo %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/check", strings.NewReader(`{"planned_eva_min":60,"systems":[{"name":"o2","level_pct":90,"rate_pct_per_hour":10}]}`))
	handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"verdict": "GO"`) && !strings.Contains(rec.Body.String(), `"verdict":"GO"`) {
		t.Fatalf("check %d %s", rec.Code, rec.Body.String())
	}
}
