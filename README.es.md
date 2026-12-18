<p align="center"><img src="assets/demo.gif" alt="ARA 1824 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1824 logo" width="120"></p>

# ARA 1824 — Planificador de Travesía a Vela

**Ventanas de tiempo, rumbos de vela y turnos de guardia para la travesía.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1824/actions/workflows/ci.yml/badge.svg)

## Qué hace

Estima una travesía a vela tramo a tramo: rumbo de vela según curso y viento, velocidad efectiva, horas por tramo, tiempo total, turnos de guardia y avisos de límite de viento.

- Panel oscuro premium con metáfora visual propia, números grandes y tarjetas de cristal
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión
- Gráfico (`assets/grafico.svg`) generado por el propio código, verificado byte a byte

## Interfaz

![ARA 1824](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1824 demo
./bin/ara1824 plan exemplo/passagem.json
./bin/ara1824 grafico assets/grafico.svg
./bin/ara1824 serve   # http://127.0.0.1:18240
make check
```

## Demo determinista

```text
ARA 1824 — Sailing Passage Planner (demo, 2026-12-18)
- Baía → Ponta      18.0 nm  close-hauled     eff 3.80 kn   4.74 h  caution
- Ponta → Ilha      42.0 nm  close reach      eff 5.86 kn   7.16 h  ok
- Ilha → Farol      36.0 nm  run              eff 6.21 kn   5.80 h  ok
- Farol → Porto     24.0 nm  close-hauled     eff 2.20 kn  10.91 h  caution
total_nm=120nm  total_hours=28.61h  avg_kn=4.19kn  max_wind_kn=22kn  watch_shifts=8  
verdict=caution warnings=[w_upwind_leg]
```

## Ejemplo de entrada

Mira [`exemplo/`](exemplo/): datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión. Edita el JSON en la página o pasa tu archivo al comando `plan`.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | comprobación de salud |
| GET | `/api/demo` | resultado de la demo determinista |
| POST | `/api/plan` | analiza tu plan en JSON |

Health returns `{"ok":true,"agente":"ara1824","porta":18240}`.

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Una estimación de planificación con el viento que escribes: no es un pronóstico ni consejo de navegación. Consulta pronósticos marítimos oficiales, cartas y normas locales antes de navegar.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
