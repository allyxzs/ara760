package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func tempos(ts ...float64) Entrada {
	return Entrada{Limite: 3, JanelaSegundos: 10, Tempos: ts}
}

func aceitas(t *testing.T, e Entrada, idx int) int {
	t.Helper()
	rel, err := Simular(e)
	if err != nil {
		t.Fatal(err)
	}
	return rel.Resultados[idx].Aceitas
}

func TestJanelaFixaFronteira(t *testing.T) {
	// 3 no fim da janela + 3 no começo da próxima: fixa aceita as 6.
	e := tempos(9.7, 9.8, 9.9, 10.0, 10.1, 10.2)
	if got := aceitas(t, e, 0); got != 6 {
		t.Fatalf("fixa aceitas=%d, esperado 6", got)
	}
	if got := aceitas(t, e, 1); got != 3 {
		t.Fatalf("deslizante aceitas=%d, esperado 3", got)
	}
}

func TestJanelaDeslizanteExpira(t *testing.T) {
	// Após 10s as aceitas saem da janela deslizante.
	e := tempos(0, 0, 0, 5, 10.1, 10.2, 10.3)
	if got := aceitas(t, e, 1); got != 6 {
		t.Fatalf("deslizante aceitas=%d, esperado 6", got)
	}
}

func TestTokenBucketRecarrega(t *testing.T) {
	// Capacidade 3, recarga 0,3/s: rajada de 5 aceita 3; em t=10, 3 de novo.
	e := tempos(0, 0, 0, 0, 0, 10, 10, 10, 10)
	if got := aceitas(t, e, 2); got != 6 {
		t.Fatalf("token aceitas=%d, esperado 6", got)
	}
}

func TestLeakyBucketVaza(t *testing.T) {
	// Nível cheio recusa; depois de vazar, volta a aceitar.
	e := tempos(0, 0, 0, 0, 10, 10, 10, 10)
	if got := aceitas(t, e, 3); got != 6 {
		t.Fatalf("leaky aceitas=%d, esperado 6", got)
	}
}

func TestPorClienteERota(t *testing.T) {
	e := Entrada{Limite: 1, JanelaSegundos: 10, Eventos: []Evento{
		{T: 0, Cliente: "a", Rota: "/login"},
		{T: 0, Cliente: "b", Rota: "/login"},
		{T: 0, Cliente: "a", Rota: "/busca"},
		{T: 0, Cliente: "a", Rota: "/login"},
	}}
	rel, err := Simular(e)
	if err != nil {
		t.Fatal(err)
	}
	if rel.Chaves != 3 {
		t.Fatalf("chaves=%d, esperado 3", rel.Chaves)
	}
	for _, r := range rel.Resultados {
		if r.Aceitas != 3 || r.Recusadas != 1 {
			t.Fatalf("%s aceitas=%d recusadas=%d", r.Nome, r.Aceitas, r.Recusadas)
		}
	}
}

func TestDemoDeterministica(t *testing.T) {
	a, b := RelatorioDemo(), RelatorioDemo()
	if a.ResumoTexto() != b.ResumoTexto() {
		t.Fatal("demo não determinística")
	}
	esperado := []int{40, 30, 32, 34}
	if a.TotalEventos != 45 {
		t.Fatalf("total=%d", a.TotalEventos)
	}
	for i, r := range a.Resultados {
		if r.Aceitas != esperado[i] {
			t.Fatalf("%s aceitas=%d esperado %d", r.Nome, r.Aceitas, esperado[i])
		}
	}
	if !strings.Contains(a.ResumoTexto(), "Efeito de fronteira") {
		t.Fatal("demo deveria mostrar efeito de fronteira")
	}
}

func TestExemploIgualDemo(t *testing.T) {
	dados, err := os.ReadFile("exemplo/trafego.json")
	if err != nil {
		t.Fatal(err)
	}
	var e Entrada
	if err := json.Unmarshal(dados, &e); err != nil {
		t.Fatal(err)
	}
	rel, err := Simular(e)
	if err != nil {
		t.Fatal(err)
	}
	if rel.ResumoTexto() != RelatorioDemo().ResumoTexto() {
		t.Fatal("exemplo/trafego.json diverge da demo")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("grafico não determinístico")
	}
	if !strings.Contains(GraficoSVG(), "ARA 760") {
		t.Fatal("grafico sem título")
	}
	dados, err := os.ReadFile("assets/grafico.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(dados) != GraficoSVG() {
		t.Fatal("assets/grafico.svg desatualizado; rode make grafico")
	}
}

func TestValidacao(t *testing.T) {
	for _, e := range []Entrada{
		{Limite: -1, JanelaSegundos: 10, Tempos: []float64{0}},
		{Limite: 1, JanelaSegundos: -5, Tempos: []float64{0}},
		{Limite: 1, JanelaSegundos: 10},
		{Limite: 1, JanelaSegundos: 10, Tempos: []float64{-1}},
	} {
		if _, err := Simular(e); err == nil {
			t.Fatalf("esperava erro para %+v", e)
		}
	}
}

func TestSemBloqueioRecomendaApertar(t *testing.T) {
	rel, err := Simular(tempos(0, 20, 40))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rel.Recomendacao, "folgado") {
		t.Fatalf("recomendação inesperada: %s", rel.Recomendacao)
	}
	for _, r := range rel.Resultados {
		if r.PrimeiroBloqueio != nil {
			t.Fatalf("%s não deveria bloquear", r.Nome)
		}
	}
}
