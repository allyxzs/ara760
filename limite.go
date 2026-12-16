package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Evento é uma requisição no instante T (segundos desde o início do teste).
type Evento struct {
	T       float64 `json:"t"`
	Cliente string  `json:"cliente,omitempty"`
	Rota    string  `json:"rota,omitempty"`
}

// Entrada descreve o limite e o tráfego a simular.
// O limite vale por chave cliente+rota.
type Entrada struct {
	Limite         int      `json:"limite"`
	JanelaSegundos float64  `json:"janela_segundos"`
	Eventos        []Evento `json:"eventos"`
	// Tempos é atalho: lista de instantes de um único cliente/rota.
	Tempos []float64 `json:"tempos,omitempty"`
}

type ResultadoAlgoritmo struct {
	Algoritmo        string   `json:"algoritmo"`
	Nome             string   `json:"nome"`
	Aceitas          int      `json:"aceitas"`
	Recusadas        int      `json:"recusadas"`
	TaxaAceitacao    float64  `json:"taxa_aceitacao_pct"`
	PrimeiroBloqueio *float64 `json:"primeiro_bloqueio_seg,omitempty"`
	MaiorRajada1s    int      `json:"maior_rajada_aceita_1s"`
	Decisoes         []bool   `json:"decisoes"`
}

type Relatorio struct {
	Limite          int                  `json:"limite"`
	JanelaSegundos  float64              `json:"janela_segundos"`
	TotalEventos    int                  `json:"total_eventos"`
	DuracaoSegundos float64              `json:"duracao_segundos"`
	Chaves          int                  `json:"chaves_cliente_rota"`
	Resultados      []ResultadoAlgoritmo `json:"resultados"`
	MaisPermissivo  string               `json:"mais_permissivo"`
	MaisRigido      string               `json:"mais_rigido"`
	Recomendacao    string               `json:"recomendacao"`
	Observacoes     []string             `json:"observacoes"`
}

func (e *Entrada) normalizar() error {
	if e.Limite == 0 {
		e.Limite = 10
	}
	if e.JanelaSegundos == 0 {
		e.JanelaSegundos = 10
	}
	if e.Limite < 0 {
		return fmt.Errorf("limite deve ser positivo")
	}
	if e.JanelaSegundos < 0 {
		return fmt.Errorf("janela_segundos deve ser positiva")
	}
	for _, t := range e.Tempos {
		e.Eventos = append(e.Eventos, Evento{T: t, Cliente: "cliente-1", Rota: "/"})
	}
	e.Tempos = nil
	if len(e.Eventos) == 0 {
		return fmt.Errorf("nenhum evento: informe eventos[] ou tempos[]")
	}
	for i := range e.Eventos {
		if e.Eventos[i].T < 0 || math.IsNaN(e.Eventos[i].T) || math.IsInf(e.Eventos[i].T, 0) {
			return fmt.Errorf("evento %d com t inválido", i)
		}
		if e.Eventos[i].Cliente == "" {
			e.Eventos[i].Cliente = "cliente-1"
		}
		if e.Eventos[i].Rota == "" {
			e.Eventos[i].Rota = "/"
		}
	}
	sort.SliceStable(e.Eventos, func(i, j int) bool { return e.Eventos[i].T < e.Eventos[j].T })
	return nil
}

func chave(ev Evento) string { return ev.Cliente + "|" + ev.Rota }

type estadoFixa struct {
	janela int64
	cont   int
}
type estadoToken struct {
	tokens   float64
	ultimo   float64
	iniciado bool
}
type estadoLeaky struct {
	nivel    float64
	ultimo   float64
	iniciado bool
}

const eps = 1e-9

func simularFixa(e Entrada) []bool {
	est := map[string]*estadoFixa{}
	out := make([]bool, len(e.Eventos))
	for i, ev := range e.Eventos {
		k := chave(ev)
		s, ok := est[k]
		if !ok {
			s = &estadoFixa{janela: -1}
			est[k] = s
		}
		j := int64(math.Floor(ev.T/e.JanelaSegundos + eps))
		if j != s.janela {
			s.janela, s.cont = j, 0
		}
		if s.cont < e.Limite {
			s.cont++
			out[i] = true
		}
	}
	return out
}

func simularDeslizante(e Entrada) []bool {
	// Janela deslizante por registro (sliding log) das aceitas.
	est := map[string][]float64{}
	out := make([]bool, len(e.Eventos))
	for i, ev := range e.Eventos {
		k := chave(ev)
		var dentro []float64
		for _, t := range est[k] {
			if t > ev.T-e.JanelaSegundos+eps {
				dentro = append(dentro, t)
			}
		}
		if len(dentro) < e.Limite {
			dentro = append(dentro, ev.T)
			out[i] = true
		}
		est[k] = dentro
	}
	return out
}

func simularToken(e Entrada) []bool {
	taxa := float64(e.Limite) / e.JanelaSegundos // tokens por segundo
	est := map[string]*estadoToken{}
	out := make([]bool, len(e.Eventos))
	for i, ev := range e.Eventos {
		k := chave(ev)
		s, ok := est[k]
		if !ok {
			s = &estadoToken{tokens: float64(e.Limite), ultimo: ev.T, iniciado: true}
			est[k] = s
		}
		if ev.T > s.ultimo {
			s.tokens = math.Min(float64(e.Limite), s.tokens+(ev.T-s.ultimo)*taxa)
			s.ultimo = ev.T
		}
		if s.tokens >= 1-eps {
			s.tokens -= 1
			out[i] = true
		}
	}
	return out
}

func simularLeaky(e Entrada) []bool {
	// Balde que vaza a taxa constante: nível sobe 1 por aceita e
	// escoa limite/janela por segundo; cheio (nível == limite) recusa.
	taxa := float64(e.Limite) / e.JanelaSegundos
	est := map[string]*estadoLeaky{}
	out := make([]bool, len(e.Eventos))
	for i, ev := range e.Eventos {
		k := chave(ev)
		s, ok := est[k]
		if !ok {
			s = &estadoLeaky{ultimo: ev.T, iniciado: true}
			est[k] = s
		}
		if ev.T > s.ultimo {
			s.nivel = math.Max(0, s.nivel-(ev.T-s.ultimo)*taxa)
			s.ultimo = ev.T
		}
		if s.nivel < float64(e.Limite)-eps {
			s.nivel += 1
			out[i] = true
		}
	}
	return out
}

func resumir(alg, nome string, e Entrada, decisoes []bool) ResultadoAlgoritmo {
	r := ResultadoAlgoritmo{Algoritmo: alg, Nome: nome, Decisoes: decisoes}
	var aceitos []float64
	for i, ok := range decisoes {
		if ok {
			r.Aceitas++
			aceitos = append(aceitos, e.Eventos[i].T)
		} else {
			r.Recusadas++
			if r.PrimeiroBloqueio == nil {
				t := e.Eventos[i].T
				r.PrimeiroBloqueio = &t
			}
		}
	}
	if len(decisoes) > 0 {
		r.TaxaAceitacao = math.Round(1000*float64(r.Aceitas)/float64(len(decisoes))) / 10
	}
	// Maior nº de aceitas em qualquer janela de 1 segundo [t, t+1).
	j := 0
	for i, t := range aceitos {
		for aceitos[j] < t-1+eps && j < i {
			j++
		}
		// conta aceitos em (t-1, t]
		if n := i - j + 1; n > r.MaiorRajada1s {
			r.MaiorRajada1s = n
		}
	}
	return r
}

// Simular roda os quatro algoritmos sobre o mesmo tráfego.
func Simular(entrada Entrada) (Relatorio, error) {
	e := entrada
	// cópia profunda dos eventos para não mutar o chamador
	e.Eventos = append([]Evento(nil), entrada.Eventos...)
	e.Tempos = append([]float64(nil), entrada.Tempos...)
	if err := e.normalizar(); err != nil {
		return Relatorio{}, err
	}
	chaves := map[string]bool{}
	for _, ev := range e.Eventos {
		chaves[chave(ev)] = true
	}
	rel := Relatorio{
		Limite: e.Limite, JanelaSegundos: e.JanelaSegundos,
		TotalEventos: len(e.Eventos), Chaves: len(chaves),
		DuracaoSegundos: e.Eventos[len(e.Eventos)-1].T - e.Eventos[0].T,
		Resultados: []ResultadoAlgoritmo{
			resumir("janela_fixa", "Janela fixa", e, simularFixa(e)),
			resumir("janela_deslizante", "Janela deslizante", e, simularDeslizante(e)),
			resumir("token_bucket", "Token bucket", e, simularToken(e)),
			resumir("leaky_bucket", "Leaky bucket", e, simularLeaky(e)),
		},
	}
	mais, menos := rel.Resultados[0], rel.Resultados[0]
	for _, r := range rel.Resultados[1:] {
		if r.Aceitas > mais.Aceitas {
			mais = r
		}
		if r.Aceitas < menos.Aceitas {
			menos = r
		}
	}
	rel.MaisPermissivo, rel.MaisRigido = mais.Nome, menos.Nome
	fixa, desl := rel.Resultados[0], rel.Resultados[1]
	if fixa.Aceitas > desl.Aceitas {
		rel.Observacoes = append(rel.Observacoes, fmt.Sprintf(
			"Efeito de fronteira: a janela fixa aceitou %d a mais que a deslizante — rajada no fim de uma janela + começo da próxima pode passar até 2× o limite.",
			fixa.Aceitas-desl.Aceitas))
	}
	if rel.Resultados[2].MaiorRajada1s > e.Limite {
		rel.Observacoes = append(rel.Observacoes, "Token bucket deixou passar rajada maior que o limite em 1s (balde cheio acumulado).")
	}
	if menos.Recusadas == 0 {
		rel.Recomendacao = "Nenhum algoritmo recusou: o limite está folgado para este tráfego — aperte limite/janela ou teste uma rajada maior antes do pico."
		rel.Observacoes = append(rel.Observacoes, "Tráfego abaixo do limite em todos os algoritmos.")
	} else {
		rel.Recomendacao = "Para API pública, token bucket costuma equilibrar rajada legítima e proteção; janela deslizante é a mais fiel ao limite; leaky bucket suaviza a saída para o backend; janela fixa é simples, mas vaza na fronteira."
	}
	return rel, nil
}

func (r Relatorio) ResumoTexto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 760 — Rate Limit Lab · limite %d a cada %gs por cliente+rota\n", r.Limite, r.JanelaSegundos)
	fmt.Fprintf(&b, "Tráfego: %d requisições em %gs · %d chave(s) cliente+rota\n\n", r.TotalEventos, r.DuracaoSegundos, r.Chaves)
	fmt.Fprintf(&b, "%-20s %8s %9s %9s %16s %12s\n", "Algoritmo", "Aceitas", "Recusadas", "Aceitação", "1º bloqueio", "Rajada/1s")
	for _, x := range r.Resultados {
		bloq := "—"
		if x.PrimeiroBloqueio != nil {
			bloq = fmt.Sprintf("t=%.1fs", *x.PrimeiroBloqueio)
		}
		fmt.Fprintf(&b, "%-20s %8d %9d %8.1f%% %16s %12d\n", x.Nome, x.Aceitas, x.Recusadas, x.TaxaAceitacao, bloq, x.MaiorRajada1s)
	}
	fmt.Fprintf(&b, "\nMais permissivo: %s · Mais rígido: %s\n", r.MaisPermissivo, r.MaisRigido)
	for _, o := range r.Observacoes {
		fmt.Fprintf(&b, "• %s\n", o)
	}
	fmt.Fprintf(&b, "Recomendação: %s\n", r.Recomendacao)
	return b.String()
}
