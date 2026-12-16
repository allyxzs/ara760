package main

import "math"

// EntradaDemo é determinística e idêntica a exemplo/trafego.json
// (conferido em teste). Limite 10/10s, um cliente em /login:
// rajada inicial, encostada na fronteira da janela e fluxo constante.
func EntradaDemo() Entrada {
	var ev []Evento
	add := func(t float64) {
		ev = append(ev, Evento{T: math.Round(t*10) / 10, Cliente: "cliente-1", Rota: "/login"})
	}
	for i := 0; i < 15; i++ { // rajada t=0,0..1,4
		add(float64(i) * 0.1)
	}
	for i := 0; i < 10; i++ { // fim da janela t=19,0..19,9
		add(19 + float64(i)*0.1)
	}
	for i := 0; i < 10; i++ { // começo da próxima t=20,0..20,9 (fronteira!)
		add(20 + float64(i)*0.1)
	}
	for i := 0; i < 10; i++ { // constante 1/s t=35..44
		add(35 + float64(i))
	}
	return Entrada{Limite: 10, JanelaSegundos: 10, Eventos: ev}
}

func RelatorioDemo() Relatorio {
	rel, err := Simular(EntradaDemo())
	if err != nil {
		panic(err)
	}
	return rel
}
