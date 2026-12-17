# ARA 1034 — Laboratório de Biodiversidade

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demo do ARA 1034](assets/demo.gif)

<img src="assets/logo.svg" alt="Logo do ARA 1034" width="96">

**Uma bancada de viveiro para cenários de restauração** — plante, conecte,
alivie a pressão e veja a riqueza de espécies e o índice de Shannon
crescerem ano a ano, sempre comparados a não fazer nada. Local e privado:
roda na sua máquina em `127.0.0.1:10340`, sem nuvem, sem CDN e sem telemetria.

## O que ele faz

- **Simulação determinística ano a ano** (1–50 anos): a riqueza segue
  crescimento logístico discreto rumo a uma *capacidade efetiva* moldada por
  área plantada (com saturação), conectividade e pressão; a equitabilidade
  relaxa rumo a um alvo; o índice de Shannon é derivado como `H' = J · ln(S)`.
- **Comparação de cenários**: cada simulação também roda a linha de base
  "sem ação" (sem plantio, conectividade reduzida a 35% — um remanescente
  isolado) e reporta riqueza/Shannon finais dos dois, o ganho percentual e
  o ano em que o cenário atinge 90% da capacidade efetiva.
- **Interface trilíngue** (inglês padrão, português, espanhol) com seletor
  EN/PT/ES visível; a escolha fica salva em `localStorage` e o idioma do
  documento acompanha. A CLI também aceita `--lang en|pt|es`.
- **UI escura premium de vidro** em verde profundo com acento turquesa: o
  herói é o gráfico de restauração ao vivo (curvas de riqueza + Shannon)
  com controles de cenário que recalculam na hora.

## Exemplo real (demo determinística, dados fictícios)

```text
$ ./bin/ara1034 demo --lang pt
ARA 1034 — Laboratório de Biodiversidade (demo determinística, dados fictícios)
Cenário: 30 anos, riqueza inicial 42 espécies, capacidade 260, 85 ha plantados, conectividade 0.72, pressão 0.28
Capacidade efetiva: 180.1 espécies · taxa de crescimento r=0.2086/ano

  ano | riqueza | Shannon | equitabilidade | riqueza (sem ação) | Shannon (sem ação)
    0 |     42.0 |   2.168 |         0.580 |                 42.0 |              2.168
    5 |     81.9 |   2.831 |         0.643 |                 47.6 |              1.992
   10 |    127.2 |   3.315 |         0.684 |                 52.3 |              1.871
   15 |    158.5 |   3.603 |         0.711 |                 56.0 |              1.790
   20 |    172.6 |   3.756 |         0.729 |                 58.7 |              1.736
   25 |    177.7 |   3.839 |         0.741 |                 60.6 |              1.700
   30 |    179.4 |   3.886 |         0.749 |                 61.9 |              1.676

Após 30 anos: 179.4 espécies (Shannon 3.886) contra 61.9 sem ação (Shannon 1.676) — ganho de 189.6%.
Atinge 90% da capacidade efetiva no ano 16.
Nota: modelo simplificado e ilustrativo, não é previsão ecológica.
```

![Interface do ARA 1034](assets/print.png)

![Gráfico da demo](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```sh
./bin/ara1034 demo                                   # demo determinística offline
./bin/ara1034 simular exemplo/cenario-exemplo.json   # simula um cenário JSON
./bin/ara1034 simular exemplo/cenario-exemplo.json --lang pt
./bin/ara1034 grafico assets/grafico.svg             # regenera o gráfico SVG
./bin/ara1034 serve                                  # laboratório web em http://127.0.0.1:10340
./bin/ara1034 --version
make check                                           # vet + testes + diff do gráfico + demo + exemplo
```

Campos do JSON de cenário: `anos` (1–50), `riqueza_inicial`, `capacidade`,
`area_plantada_ha`, `conectividade` (0–1), `pressao` (0–1),
`equitabilidade_inicial` (0.01–1). Veja `exemplo/cenario-exemplo.json`.

## API (só local, 127.0.0.1:10340)

| Rota | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1034","porta":10340}` |
| `GET /api/demo` | Simulação completa da demo em JSON |
| `POST /api/simular` | Simula um cenário JSON (mesmos campos do exemplo); `400` se inválido |

## Testes

```sh
make test    # go vet + go test ./...
make check   # testes + diff do gráfico determinístico + demo + cenário de exemplo
```

Os testes cobrem o modelo (determinismo, derivação do Shannon, aproximação
logística da capacidade, efeito de cada controle, validação, declínio acima
da capacidade), a API e os três idiomas (dicionários EN/PT/ES com o mesmo
conjunto de chaves, seletor + `localStorage`, e os três READMEs se linkando).

## Privacidade

Tudo roda localmente em `127.0.0.1`. Sem rede externa, sem CDN, sem
telemetria, sem contas. Seus cenários nunca saem da sua máquina.

## Limites honestos

Este é um **modelo simplificado e ilustrativo** para explorar cenários
"e se..." e ensinar conceitos (crescimento logístico, índice de Shannon,
equitabilidade). **Não é previsão ecológica** e não substitui estudo
científico, levantamento de campo nem orientação de profissionais e órgãos
ambientais oficiais. Restauração de verdade depende de composição de
espécies, solo, clima, sucessão, invasoras e muitos fatores que este modelo
ignora de propósito.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
