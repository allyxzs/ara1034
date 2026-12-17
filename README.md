# ARA 1034 — Biodiversity Lab

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1034 demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1034 logo" width="96">

**A greenhouse bench for restoration scenarios** — plant, connect, relieve
pressure, and watch species richness and the Shannon index grow year by year,
always compared against doing nothing. Local and private: it runs on your
machine at `127.0.0.1:10340`, with no cloud, no CDN and no telemetry.

## What it does

- **Deterministic year-by-year simulation** (1–50 years): richness follows
  discrete logistic growth toward an *effective capacity* shaped by planted
  area (saturating), connectivity and pressure; evenness relaxes toward a
  target; the Shannon index is derived as `H' = J · ln(S)`.
- **Scenario comparison**: every run also simulates the no-action baseline
  (no planting, connectivity reduced to 35% — an isolated remnant) and
  reports final richness/Shannon for both, the percentage gain, and the year
  the scenario reaches 90% of its effective capacity.
- **Trilingual interface** (English by default, Portuguese, Spanish) with a
  visible EN/PT/ES selector; your choice is saved in `localStorage` and the
  document language follows it. The CLI accepts `--lang en|pt|es` too.
- **Dark premium glass UI** in deep green with a turquoise accent: the hero
  is the live restoration chart (richness + Shannon curves) with scenario
  sliders that recalculate instantly.

## Real example (deterministic demo, fictional data)

```text
$ ./bin/ara1034 demo
ARA 1034 — Biodiversity Lab (deterministic demo, fictional data)
Scenario: 30 years, initial richness 42 species, capacity 260, 85 ha planted, connectivity 0.72, pressure 0.28
Effective capacity: 180.1 species · growth rate r=0.2086/year

 year | richness | Shannon | evenness | richness (no action) | Shannon (no action)
    0 |     42.0 |   2.168 |         0.580 |                 42.0 |              2.168
    5 |     81.9 |   2.831 |         0.643 |                 47.6 |              1.992
   10 |    127.2 |   3.315 |         0.684 |                 52.3 |              1.871
   15 |    158.5 |   3.603 |         0.711 |                 56.0 |              1.790
   20 |    172.6 |   3.756 |         0.729 |                 58.7 |              1.736
   25 |    177.7 |   3.839 |         0.741 |                 60.6 |              1.700
   30 |    179.4 |   3.886 |         0.749 |                 61.9 |              1.676

After 30 years: 179.4 species (Shannon 3.886) vs 61.9 with no action (Shannon 1.676) — gain of 189.6%.
Reaches 90% of effective capacity in year 16.
Note: simplified illustrative model, not an ecological forecast.
```

![ARA 1034 interface](assets/print.png)

![Demo chart](assets/grafico.svg)

## How to run

Requires Go 1.22+ (standard library only, zero dependencies).

```sh
./bin/ara1034 demo                                   # deterministic offline demo
./bin/ara1034 simular exemplo/cenario-exemplo.json   # simulate a scenario JSON
./bin/ara1034 simular exemplo/cenario-exemplo.json --lang pt
./bin/ara1034 grafico assets/grafico.svg             # regenerate the SVG chart
./bin/ara1034 serve                                  # web lab at http://127.0.0.1:10340
./bin/ara1034 --version
make check                                           # vet + tests + chart diff + demo + example
```

Scenario JSON fields: `anos` (1–50), `riqueza_inicial`, `capacidade`,
`area_plantada_ha`, `conectividade` (0–1), `pressao` (0–1),
`equitabilidade_inicial` (0.01–1). See `exemplo/cenario-exemplo.json`.

## API (local only, 127.0.0.1:10340)

| Route | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1034","porta":10340}` |
| `GET /api/demo` | Full demo simulation as JSON |
| `POST /api/simular` | Simulate a scenario JSON (same fields as the example); `400` on invalid input |

## Tests

```sh
make test    # go vet + go test ./...
make check   # tests + deterministic chart diff + demo + example scenario
```

Tests cover the model (determinism, Shannon derivation, logistic approach to
capacity, effect of each control, validation, decline above capacity), the
API, and the three languages (EN/PT/ES dictionaries with identical key sets,
selector + `localStorage`, and the three READMEs linking to each other).

## Privacy

Everything runs locally on `127.0.0.1`. No external network, no CDN, no
telemetry, no accounts. Your scenarios never leave your machine.

## Honest limits

This is a **simplified, illustrative model** for exploring "what if"
scenarios and teaching concepts (logistic growth, Shannon index, evenness).
It is **not an ecological forecast** and does not replace a scientific
study, field survey, or guidance from environmental professionals and
official bodies. Real restoration depends on species composition, soil,
climate, succession, invasives and many factors this model deliberately
ignores.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
