<p align="center"><img src="assets/demo.gif" alt="ARA 1824 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1824 logo" width="120"></p>

# ARA 1824 — Planejador de Travessia à Vela

**Janelas de tempo, mareação e turnos de vigia para a travessia.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1824/actions/workflows/ci.yml/badge.svg)

## O que faz

Estima uma travessia à vela trecho a trecho: mareação pelo rumo contra o vento, velocidade efetiva, horas por trecho, tempo total, turnos de vigia e alertas de limite de vento.

- Dashboard escuro premium com metáfora visual própria, números grandes e cartões de vidro
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline
- Gráfico (`assets/grafico.svg`) gerado pelo próprio código, conferido byte a byte

## Interface

![ARA 1824](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1824 demo
./bin/ara1824 plan exemplo/passagem.json
./bin/ara1824 grafico assets/grafico.svg
./bin/ara1824 serve   # http://127.0.0.1:18240
make check
```

## Demo determinística

```text
ARA 1824 — Sailing Passage Planner (demo, 2026-12-18)
- Baía → Ponta      18.0 nm  close-hauled     eff 3.80 kn   4.74 h  caution
- Ponta → Ilha      42.0 nm  close reach      eff 5.86 kn   7.16 h  ok
- Ilha → Farol      36.0 nm  run              eff 6.21 kn   5.80 h  ok
- Farol → Porto     24.0 nm  close-hauled     eff 2.20 kn  10.91 h  caution
total_nm=120nm  total_hours=28.61h  avg_kn=4.19kn  max_wind_kn=22kn  watch_shifts=8  
verdict=caution warnings=[w_upwind_leg]
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline. Edite o JSON na página ou passe seu arquivo ao comando `plan`.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | verificação de saúde |
| GET | `/api/demo` | resultado da demo determinística |
| POST | `/api/plan` | analisa seu plano em JSON |

Health returns `{"ok":true,"agente":"ara1824","porta":18240}`.

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Uma estimativa de planejamento a partir do vento que você digita — não é previsão nem orientação de navegação. Consulte previsões marítimas oficiais, cartas e regras locais antes de velejar.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
