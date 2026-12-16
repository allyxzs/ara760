package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"
const porta = 7600

func uso() {
	fmt.Print(`ARA 760 — Rate Limit Lab (torneira com hidrômetro)
Limites testados antes do pico: janela fixa/deslizante, token e leaky bucket
sob o mesmo tráfego, comparados lado a lado. Nada sai da máquina.

Uso:
  ara760 demo                          simulação determinística de exemplo
  ara760 simular exemplo/trafego.json  simula tráfego de um arquivo JSON
  ara760 simular --json arquivo.json   relatório em JSON (sem arquivo: stdin)
  ara760 grafico [arquivo]             gera assets/grafico.svg (ou stdout)
  ara760 serve                         interface web em http://127.0.0.1:7600
  ara760 --version | --help
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Println("ara760", versao)
	case "--help", "-h", "ajuda":
		uso()
	case "demo":
		fmt.Print(RelatorioDemo().ResumoTexto())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "simular":
		rest := args[1:]
		jsonOut := false
		var arquivos []string
		for _, a := range rest {
			if a == "--json" {
				jsonOut = true
			} else {
				arquivos = append(arquivos, a)
			}
		}
		var dados []byte
		var err error
		if len(arquivos) > 0 && arquivos[0] != "-" {
			dados, err = os.ReadFile(arquivos[0])
		} else {
			dados, err = io.ReadAll(os.Stdin)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao ler tráfego:", err)
			os.Exit(1)
		}
		var entrada Entrada
		if err := json.Unmarshal(dados, &entrada); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			os.Exit(1)
		}
		rel, err := Simular(entrada)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		if jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(rel)
		} else {
			fmt.Print(rel.ResumoTexto())
		}
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		uso()
		os.Exit(1)
	}
}
