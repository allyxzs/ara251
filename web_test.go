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
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara251" || corpo["porta"] != float64(2510) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestPaginaEDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Mapas") ||
		!strings.Contains(rec.Body.String(), "2510") {
		t.Fatal("página inesperada")
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	var a Analise
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if a.TotalLugares != 10 || a.IndiceCobertura != 80 {
		t.Fatalf("demo da API inesperada: %+v", a)
	}
}

func TestPostAnalisar(t *testing.T) {
	bruto, _ := json.Marshal(demoEntrada())
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(
		http.MethodPost, "/api/analisar", strings.NewReader(string(bruto))))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var a Analise
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if a.IndiceCobertura != 80 {
		t.Fatalf("índice inesperado: %d", a.IndiceCobertura)
	}

	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(
		http.MethodPost, "/api/analisar", strings.NewReader("{}")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST inválido deveria dar 400, deu %d", rec.Code)
	}
}
