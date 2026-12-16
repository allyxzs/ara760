# Changelog

## 1.0.0 — 2026-12-16

- Lançamento do ARA 760 Rate Limit Lab: simula janela fixa, janela
  deslizante, token bucket e leaky bucket sob o mesmo tráfego e compara
  aceitas, recusadas (429), primeiro bloqueio e maior rajada em 1s.
- CLI `demo`, `simular [--json]`, `grafico`, `serve` e `--version`.
- Interface web local (torneira com hidrômetro) em 127.0.0.1:7600,
  API `/api/health`, `/api/demo` e `POST /api/simular`.
