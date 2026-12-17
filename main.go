package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

const versao = "1.0.0"
const portaPadrao = 10340

var textos = map[string]map[string]string{
	"en": {
		"ajuda": `ARA 1034 — Biodiversity Lab
Simulate restoration scenarios: species richness and Shannon index over the years.

Usage:
  ara1034 demo                        deterministic offline demo (fictional scenario)
  ara1034 simular <scenario.json>     simulate a scenario from a JSON file
  ara1034 grafico [file]              SVG chart of the demo (default: assets/grafico.svg)
  ara1034 serve [port]                web lab at http://127.0.0.1:10340
  ara1034 --version                   show version
  ara1034 help                        this help
  --lang en|pt|es                     output language (default: en)

Simplified, illustrative model — not an ecological forecast and no substitute
for a scientific study. Everything runs locally; nothing leaves your machine.
`,
		"titulo":         "ARA 1034 — Biodiversity Lab (deterministic demo, fictional data)",
		"cenario":        "Scenario: %d years, initial richness %.0f species, capacity %.0f, %.0f ha planted, connectivity %.2f, pressure %.2f",
		"efetiva":        "Effective capacity: %.1f species · growth rate r=%.4f/year",
		"cabecalho":      " year | richness | Shannon | evenness | richness (no action) | Shannon (no action)",
		"resumo":         "After %d years: %.1f species (Shannon %.3f) vs %.1f with no action (Shannon %.3f) — gain of %.1f%%.",
		"noventa":        "Reaches 90%% of effective capacity in year %d.",
		"noventa_nao":    "Does not reach 90%% of effective capacity within the horizon.",
		"grafico_ok":     "chart written to %s\n",
		"desconhecido":   "unknown command: %s\n\n",
		"porta_invalida": "error: invalid port: %s\n",
		"nota":           "Note: simplified illustrative model, not an ecological forecast.",
	},
	"pt": {
		"ajuda": `ARA 1034 — Laboratório de Biodiversidade
Simule cenários de restauração: riqueza de espécies e índice de Shannon ao longo dos anos.

Uso:
  ara1034 demo                        demo determinística offline (cenário fictício)
  ara1034 simular <cenario.json>      simula um cenário de um arquivo JSON
  ara1034 grafico [arquivo]           gráfico SVG da demo (padrão: assets/grafico.svg)
  ara1034 serve [porta]               laboratório web em http://127.0.0.1:10340
  ara1034 --version                   mostra a versão
  ara1034 help                        esta ajuda
  --lang en|pt|es                     idioma da saída (padrão: en)

Modelo simplificado e ilustrativo — não é previsão ecológica nem substitui
estudo científico. Tudo roda localmente; nada sai da sua máquina.
`,
		"titulo":         "ARA 1034 — Laboratório de Biodiversidade (demo determinística, dados fictícios)",
		"cenario":        "Cenário: %d anos, riqueza inicial %.0f espécies, capacidade %.0f, %.0f ha plantados, conectividade %.2f, pressão %.2f",
		"efetiva":        "Capacidade efetiva: %.1f espécies · taxa de crescimento r=%.4f/ano",
		"cabecalho":      "  ano | riqueza | Shannon | equitabilidade | riqueza (sem ação) | Shannon (sem ação)",
		"resumo":         "Após %d anos: %.1f espécies (Shannon %.3f) contra %.1f sem ação (Shannon %.3f) — ganho de %.1f%%.",
		"noventa":        "Atinge 90%% da capacidade efetiva no ano %d.",
		"noventa_nao":    "Não atinge 90%% da capacidade efetiva no horizonte simulado.",
		"grafico_ok":     "gráfico gravado em %s\n",
		"desconhecido":   "comando desconhecido: %s\n\n",
		"porta_invalida": "erro: porta inválida: %s\n",
		"nota":           "Nota: modelo simplificado e ilustrativo, não é previsão ecológica.",
	},
	"es": {
		"ajuda": `ARA 1034 — Laboratorio de Biodiversidad
Simula escenarios de restauración: riqueza de especies e índice de Shannon a lo largo de los años.

Uso:
  ara1034 demo                        demo determinista sin conexión (escenario ficticio)
  ara1034 simular <escenario.json>    simula un escenario desde un archivo JSON
  ara1034 grafico [archivo]           gráfico SVG de la demo (predeterminado: assets/grafico.svg)
  ara1034 serve [puerto]              laboratorio web en http://127.0.0.1:10340
  ara1034 --version                   muestra la versión
  ara1034 help                        esta ayuda
  --lang en|pt|es                     idioma de salida (predeterminado: en)

Modelo simplificado e ilustrativo: no es un pronóstico ecológico ni sustituye
un estudio científico. Todo funciona localmente; nada sale de tu máquina.
`,
		"titulo":         "ARA 1034 — Laboratorio de Biodiversidad (demo determinista, datos ficticios)",
		"cenario":        "Escenario: %d años, riqueza inicial %.0f especies, capacidad %.0f, %.0f ha plantadas, conectividad %.2f, presión %.2f",
		"efetiva":        "Capacidad efectiva: %.1f especies · tasa de crecimiento r=%.4f/año",
		"cabecalho":      "  año | riqueza | Shannon | equitatividad | riqueza (sin acción) | Shannon (sin acción)",
		"resumo":         "Tras %d años: %.1f especies (Shannon %.3f) frente a %.1f sin acción (Shannon %.3f): ganancia del %.1f%%.",
		"noventa":        "Alcanza el 90%% de la capacidad efectiva en el año %d.",
		"noventa_nao":    "No alcanza el 90%% de la capacidad efectiva en el horizonte simulado.",
		"grafico_ok":     "gráfico guardado en %s\n",
		"desconhecido":   "comando desconocido: %s\n\n",
		"porta_invalida": "error: puerto no válido: %s\n",
		"nota":           "Nota: modelo simplificado e ilustrativo, no es un pronóstico ecológico.",
	},
}

func extrairLang(args []string) (string, []string) {
	lang := "en"
	var resto []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
		} else if strings.HasPrefix(args[i], "--lang=") {
			lang = strings.TrimPrefix(args[i], "--lang=")
		} else {
			resto = append(resto, args[i])
		}
	}
	if _, ok := textos[lang]; !ok {
		lang = "en"
	}
	return lang, resto
}

func relatorio(res Resultado, lang string) string {
	t := textos[lang]
	c := res.Cenario
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", t["titulo"])
	fmt.Fprintf(&b, t["cenario"]+"\n", c.Anos, c.RiquezaInicial, c.Capacidade, c.AreaPlantadaHa, c.Conectividade, c.Pressao)
	fmt.Fprintf(&b, t["efetiva"]+"\n\n", res.CapacidadeEfetiva, res.TaxaCrescimento)
	b.WriteString(t["cabecalho"] + "\n")
	for _, a := range res.Serie {
		if a.Ano%5 != 0 && a.Ano != c.Anos {
			continue
		}
		fmt.Fprintf(&b, " %4d | %8.1f | %7.3f | %13.3f | %20.1f | %18.3f\n",
			a.Ano, a.Riqueza, a.Shannon, a.Equitabilidade, a.RiquezaBase, a.ShannonBase)
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, t["resumo"]+"\n", c.Anos, res.RiquezaFinal, res.ShannonFinal, res.RiquezaBaseFinal, res.ShannonBaseFinal, res.GanhoRiquezaPct)
	if res.AnoNoventaPorCento >= 0 {
		fmt.Fprintf(&b, t["noventa"]+"\n", res.AnoNoventaPorCento)
	} else {
		b.WriteString(t["noventa_nao"] + "\n")
	}
	b.WriteString(t["nota"] + "\n")
	return b.String()
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func main() {
	lang, args := extrairLang(os.Args[1:])
	t := textos[lang]
	if len(args) == 0 {
		io.WriteString(os.Stdout, t["ajuda"])
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda", "ayuda":
		io.WriteString(os.Stdout, t["ajuda"])
	case "versao", "version", "--version", "-v":
		fmt.Printf("ARA 1034 Biodiversity Lab %s\n", versao)
	case "demo":
		res, err := Simular(CenarioDemo())
		if err != nil {
			falhar(err)
		}
		fmt.Print(relatorio(res, lang))
	case "simular", "simulate":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1034 simular <scenario.json>")
			os.Exit(2)
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		var c Cenario
		if err := json.Unmarshal(dados, &c); err != nil {
			falhar(fmt.Errorf("invalid JSON: %w", err))
		}
		res, err := Simular(c)
		if err != nil {
			falhar(err)
		}
		fmt.Print(relatorio(res, lang))
	case "grafico", "chart":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf(t["grafico_ok"], destino)
	case "serve", "servir":
		porta := portaPadrao
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintf(os.Stderr, t["porta_invalida"], args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, t["desconhecido"], args[0])
		io.WriteString(os.Stderr, t["ajuda"])
		os.Exit(2)
	}
}
