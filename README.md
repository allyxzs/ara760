# ARA 760 — Rate Limit Lab

![Demo do ARA 760: abrindo a torneira e lendo o hidrômetro](assets/demo.gif)

<img src="assets/logo.svg" alt="Logo do ARA 760: torneira de latão e hidrômetro" width="120">

**Limites testados antes do pico.** Antes de o tráfego de verdade chegar,
abra a torneira aqui: o ARA 760 roda o mesmo tráfego por quatro algoritmos
de rate limit — **janela fixa, janela deslizante, token bucket e leaky
bucket** — e compara quantas requisições passam, quantas levam 429, quando
começa o bloqueio e qual a maior rajada aceita em 1 segundo.

Tudo local e privado: Go só com biblioteca padrão, zero dependências,
servidor apenas em `127.0.0.1:7600`, sem rede externa, sem CDN, sem telemetria.

## O que ele mostra

- **Efeito de fronteira** da janela fixa: rajada no fim de uma janela +
  começo da próxima pode passar até 2× o limite.
- **Janela deslizante** (registro das aceitas): a mais fiel ao limite.
- **Token bucket**: balde que recarrega a `limite/janela` por segundo —
  tolera rajada legítima acumulada.
- **Leaky bucket**: balde que vaza a taxa constante — suaviza a saída
  para o backend.
- O limite vale **por chave cliente+rota**; a recomendação final resume
  qual algoritmo combina com cada situação.

## Demo (saída real)

```console
$ ./bin/ara760 demo
ARA 760 — Rate Limit Lab · limite 10 a cada 10s por cliente+rota
Tráfego: 45 requisições em 44s · 1 chave(s) cliente+rota

Algoritmo             Aceitas Recusadas Aceitação      1º bloqueio    Rajada/1s
Janela fixa                40         5     88.9%           t=1.0s           10
Janela deslizante          30        15     66.7%           t=1.0s           10
Token bucket               32        13     71.1%           t=1.1s           10
Leaky bucket               34        11     75.6%           t=1.2s           10

Mais permissivo: Janela fixa · Mais rígido: Janela deslizante
• Efeito de fronteira: a janela fixa aceitou 10 a mais que a deslizante — rajada no fim de uma janela + começo da próxima pode passar até 2× o limite.
Recomendação: Para API pública, token bucket costuma equilibrar rajada legítima e proteção; janela deslizante é a mais fiel ao limite; leaky bucket suaviza a saída para o backend; janela fixa é simples, mas vaza na fronteira.
```

A demo é determinística: rajada inicial, 10 requisições encostadas no fim
da janela (t=19,0–19,9s), 10 no começo da próxima (t=20,0–20,9s) e fluxo
constante de 1/s. É exatamente o tráfego de
[`exemplo/trafego.json`](exemplo/trafego.json).

![Print da interface: torneira de latão, hidrômetro e medidor de vazão](assets/print.png)

![Gráfico de vazão por algoritmo gerado pelo próprio código](assets/grafico.svg)

## Como rodar

Requer Go 1.22+.

```bash
./bin/ara760 demo                             # simulação de exemplo
./bin/ara760 simular exemplo/trafego.json     # seu tráfego, em texto
./bin/ara760 simular --json exemplo/trafego.json
./bin/ara760 grafico assets/grafico.svg       # gráfico SVG determinístico
./bin/ara760 serve                            # http://127.0.0.1:7600
./bin/ara760 --version
```

Na interface web — parede de azulejos, torneira de latão com volante
vermelho, hidrômetro de ponteiro e dígitos e medidor de vazão — você
ajusta limite e janela, escolhe o cenário (demo/fronteira, rajada,
constante, pico + gotejo) e abre a torneira: o registro gira, o ponteiro
do hidrômetro sobe e a tabela compara os quatro algoritmos.

### Formato do tráfego

```json
{
  "limite": 10,
  "janela_segundos": 10,
  "eventos": [
    {"t": 0.0, "cliente": "cliente-1", "rota": "/login"},
    {"t": 0.4, "cliente": "cliente-1", "rota": "/login"}
  ]
}
```

`t` é o instante em segundos desde o início do teste. Atalho para um
único cliente/rota: `"tempos": [0, 0.4, 0.8]`. Sem arquivo, `simular` lê
da entrada padrão.

## API local

| Rota | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara760","porta":7600}` |
| `GET /api/demo` | relatório da demo em JSON |
| `POST /api/simular` | corpo no formato acima → relatório comparativo em JSON |

## Testes

```bash
make check   # vet + testes + gráfico com diff + demo + exemplo
```

14 testes cobrem o núcleo (fronteira da janela fixa, expiração da
deslizante, recarga do token bucket, vazamento do leaky bucket, limite
por cliente+rota, validação), o determinismo da demo e do gráfico, a
igualdade entre demo e `exemplo/trafego.json` e o servidor
(health/demo/POST/página).

## Privacidade

Nada sai da máquina: a simulação é offline, o servidor escuta só em
`127.0.0.1:7600` e nenhum dado de tráfego é enviado para fora. Use os
resultados como ensaio — em produção, meça também latência, filas e o
comportamento dos clientes ao receber 429 (retry com backoff).

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
