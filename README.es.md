# ARA 1034 — Laboratorio de Biodiversidad

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demo de ARA 1034](assets/demo.gif)

<img src="assets/logo.svg" alt="Logo de ARA 1034" width="96">

**Una mesa de vivero para escenarios de restauración**: planta, conecta,
alivia la presión y observa cómo crecen la riqueza de especies y el índice
de Shannon año a año, siempre comparados con no hacer nada. Local y
privado: funciona en tu máquina en `127.0.0.1:10340`, sin nube, sin CDN y
sin telemetría.

## Qué hace

- **Simulación determinista año a año** (1–50 años): la riqueza sigue un
  crecimiento logístico discreto hacia una *capacidad efectiva* moldeada
  por el área plantada (con saturación), la conectividad y la presión; la
  equitatividad se acerca a un objetivo; el índice de Shannon se deriva
  como `H' = J · ln(S)`.
- **Comparación de escenarios**: cada simulación también ejecuta la línea
  base «sin acción» (sin plantación, conectividad reducida al 35%: un
  remanente aislado) e informa la riqueza/Shannon finales de ambos, la
  ganancia porcentual y el año en que el escenario alcanza el 90% de su
  capacidad efectiva.
- **Interfaz trilingüe** (inglés por defecto, portugués, español) con
  selector EN/PT/ES visible; la elección se guarda en `localStorage` y el
  idioma del documento la acompaña. La CLI también acepta `--lang en|pt|es`.
- **UI oscura premium de vidrio** en verde profundo con acento turquesa: el
  héroe es el gráfico de restauración en vivo (curvas de riqueza + Shannon)
  con controles de escenario que recalculan al instante.

## Ejemplo real (demo determinista, datos ficticios)

```text
$ ./bin/ara1034 demo --lang es
ARA 1034 — Laboratorio de Biodiversidad (demo determinista, datos ficticios)
Escenario: 30 años, riqueza inicial 42 especies, capacidad 260, 85 ha plantadas, conectividad 0.72, presión 0.28
Capacidad efectiva: 180.1 especies · tasa de crecimiento r=0.2086/año

  año | riqueza | Shannon | equitatividad | riqueza (sin acción) | Shannon (sin acción)
    0 |     42.0 |   2.168 |         0.580 |                 42.0 |              2.168
    5 |     81.9 |   2.831 |         0.643 |                 47.6 |              1.992
   10 |    127.2 |   3.315 |         0.684 |                 52.3 |              1.871
   15 |    158.5 |   3.603 |         0.711 |                 56.0 |              1.790
   20 |    172.6 |   3.756 |         0.729 |                 58.7 |              1.736
   25 |    177.7 |   3.839 |         0.741 |                 60.6 |              1.700
   30 |    179.4 |   3.886 |         0.749 |                 61.9 |              1.676

Tras 30 años: 179.4 especies (Shannon 3.886) frente a 61.9 sin acción (Shannon 1.676): ganancia del 189.6%.
Alcanza el 90% de la capacidad efectiva en el año 16.
Nota: modelo simplificado e ilustrativo, no es un pronóstico ecológico.
```

![Interfaz de ARA 1034](assets/print.png)

![Gráfico de la demo](assets/grafico.svg)

## Cómo ejecutarlo

Requiere Go 1.22+ (solo biblioteca estándar, cero dependencias).

```sh
./bin/ara1034 demo                                   # demo determinista sin conexión
./bin/ara1034 simular exemplo/cenario-exemplo.json   # simula un escenario JSON
./bin/ara1034 simular exemplo/cenario-exemplo.json --lang es
./bin/ara1034 grafico assets/grafico.svg             # regenera el gráfico SVG
./bin/ara1034 serve                                  # laboratorio web en http://127.0.0.1:10340
./bin/ara1034 --version
make check                                           # vet + pruebas + diff del gráfico + demo + ejemplo
```

Campos del JSON de escenario: `anos` (1–50), `riqueza_inicial`, `capacidade`,
`area_plantada_ha`, `conectividade` (0–1), `pressao` (0–1),
`equitabilidade_inicial` (0.01–1). Consulta `exemplo/cenario-exemplo.json`.

## API (solo local, 127.0.0.1:10340)

| Ruta | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1034","porta":10340}` |
| `GET /api/demo` | Simulación completa de la demo en JSON |
| `POST /api/simular` | Simula un escenario JSON (mismos campos que el ejemplo); `400` si no es válido |

## Pruebas

```sh
make test    # go vet + go test ./...
make check   # pruebas + diff del gráfico determinista + demo + escenario de ejemplo
```

Las pruebas cubren el modelo (determinismo, derivación de Shannon,
aproximación logística a la capacidad, efecto de cada control, validación,
declive por encima de la capacidad), la API y los tres idiomas
(diccionarios EN/PT/ES con el mismo conjunto de claves, selector +
`localStorage`, y los tres READMEs enlazándose entre sí).

## Privacidad

Todo funciona localmente en `127.0.0.1`. Sin red externa, sin CDN, sin
telemetría, sin cuentas. Tus escenarios nunca salen de tu máquina.

## Límites honestos

Este es un **modelo simplificado e ilustrativo** para explorar escenarios
«¿y si…?» y enseñar conceptos (crecimiento logístico, índice de Shannon,
equitatividad). **No es un pronóstico ecológico** y no sustituye un estudio
científico, un relevamiento de campo ni la orientación de profesionales y
organismos ambientales oficiales. La restauración real depende de la
composición de especies, el suelo, el clima, la sucesión, las invasoras y
muchos factores que este modelo ignora deliberadamente.

## Licencia

MIT © 2026 allyxzs — consulta [LICENSE](LICENSE).
