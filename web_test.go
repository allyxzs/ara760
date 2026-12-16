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
	rotas().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara760" || corpo["porta"] != float64(7600) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestAPIDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	rotas().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var rel Relatorio
	if err := json.Unmarshal(rec.Body.Bytes(), &rel); err != nil {
		t.Fatal(err)
	}
	if rel.TotalEventos != 45 || len(rel.Resultados) != 4 {
		t.Fatalf("demo api: %+v", rel)
	}
}

func TestAPISimular(t *testing.T) {
	corpo := `{"limite":2,"janela_segundos":10,"tempos":[0,0,0,0]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/simular", strings.NewReader(corpo))
	rotas().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status %d corpo %s", rec.Code, rec.Body.String())
	}
	var rel Relatorio
	if err := json.Unmarshal(rec.Body.Bytes(), &rel); err != nil {
		t.Fatal(err)
	}
	if rel.Resultados[0].Aceitas != 2 {
		t.Fatalf("aceitas=%d esperado 2", rel.Resultados[0].Aceitas)
	}
	// método errado e JSON inválido
	rec = httptest.NewRecorder()
	rotas().ServeHTTP(rec, httptest.NewRequest("GET", "/api/simular", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET simular status %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	rotas().ServeHTTP(rec, httptest.NewRequest("POST", "/api/simular", strings.NewReader("{quebrado")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("JSON inválido status %d", rec.Code)
	}
}

func TestPaginaTorneiraHidrometro(t *testing.T) {
	rec := httptest.NewRecorder()
	rotas().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	html := rec.Body.String()
	for _, termo := range []string{"torneira", "HIDRÔMETRO", "VAZÃO", "Rate Limit Lab", "/api/simular"} {
		if !strings.Contains(html, termo) {
			t.Fatalf("página sem %q", termo)
		}
	}
}
