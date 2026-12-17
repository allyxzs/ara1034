package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	mux := novoMux(10340)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 {
		t.Fatalf("health status %d", rec.Code)
	}
	var h map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &h); err != nil {
		t.Fatal(err)
	}
	if h["ok"] != true || h["agente"] != "ara1034" || h["porta"] != float64(10340) {
		t.Fatalf("unexpected health: %v", h)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var res Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || res.RiquezaFinal <= 0 {
		t.Fatalf("demo: %v %+v", err, res)
	}
}

func TestPostSimular(t *testing.T) {
	mux := novoMux(10340)
	corpo := `{"anos":20,"riqueza_inicial":30,"capacidade":200,"area_plantada_ha":50,"conectividade":0.6,"pressao":0.3,"equitabilidade_inicial":0.5}`
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/simular", strings.NewReader(corpo)))
	if rec.Code != 200 {
		t.Fatalf("simular status %d: %s", rec.Code, rec.Body)
	}
	var res Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Serie) != 21 || res.RiquezaFinal <= 30 {
		t.Fatalf("unexpected result: %+v", res)
	}
	// Invalid scenario -> 400; GET on POST endpoint -> 405.
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/simular", strings.NewReader(`{"anos":999}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid should be 400, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/simular", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET should be 405, got %d", rec.Code)
	}
}

var chavesI18n = []string{
	"title", "subtitle", "badge", "heroTitle", "heroSub", "controls", "controlsSub",
	"years", "initialRichness", "capacity", "area", "connectivity", "pressure", "evenness",
	"richnessFinal", "shannonFinal", "noAction", "gain", "effectiveCapacity", "growthRate",
	"year90", "year90never", "legendRestoration", "legendNoAction", "legendShannon",
	"species", "note", "footer", "tableYear", "tableRichness", "tableShannon",
	"tableEvenness", "tableBase", "scenarioCompare", "reset", "demoBtn",
}

func TestPaginaTrilingue(t *testing.T) {
	for _, trecho := range []string{
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`"en": {`, `"pt": {`, `"es": {`,
		"localStorage", "ara1034-lang", `document.documentElement.lang`,
		`lang="en"`, // English is the default document language
	} {
		if !strings.Contains(paginaHTML, trecho) {
			t.Fatalf("page missing %q", trecho)
		}
	}
	// Same key set in all three dictionaries: each key defined exactly 3 times.
	total := 0
	for _, chave := range chavesI18n {
		n := strings.Count(paginaHTML, `"`+chave+`":`)
		if n != 3 {
			t.Fatalf("key %q defined %d times, expected 3 (en/pt/es)", chave, n)
		}
		total += n
	}
	if total != 3*len(chavesI18n) {
		t.Fatalf("key total %d", total)
	}
	if strings.Contains(paginaHTML, "http://") || strings.Contains(paginaHTML, "https://") {
		t.Fatal("page must not reference external resources (no CDN)")
	}
}

func TestReadmesTrilingues(t *testing.T) {
	en, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	pt, err := os.ReadFile("README.pt-BR.md")
	if err != nil {
		t.Fatal(err)
	}
	es, err := os.ReadFile("README.es.md")
	if err != nil {
		t.Fatal(err)
	}
	for nome, conteudo := range map[string][]byte{"en": en, "pt": pt, "es": es} {
		s := string(conteudo)
		for _, trecho := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "10340"} {
			if !strings.Contains(s, trecho) {
				t.Fatalf("README %s missing %q", nome, trecho)
			}
		}
	}
	if !strings.Contains(string(en), "README.md") {
		t.Fatal("README.md should link itself in the language switcher")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := graficoSVG(), graficoSVG()
	if a != b {
		t.Fatal("chart is not deterministic")
	}
	for _, trecho := range []string{"<svg", "#2dd4bf", "Shannon"} {
		if !strings.Contains(a, trecho) {
			t.Fatalf("chart missing %q", trecho)
		}
	}
	if dados, err := os.ReadFile("assets/grafico.svg"); err == nil {
		if string(dados) != a {
			t.Fatal("assets/grafico.svg differs from generated chart")
		}
	}
}

func TestRelatorioIdiomas(t *testing.T) {
	res, err := Simular(CenarioDemo())
	if err != nil {
		t.Fatal(err)
	}
	for lang, trecho := range map[string]string{
		"en": "Biodiversity Lab",
		"pt": "Laboratório de Biodiversidade",
		"es": "Laboratorio de Biodiversidad",
	} {
		if !strings.Contains(relatorio(res, lang), trecho) {
			t.Fatalf("report %s missing %q", lang, trecho)
		}
	}
	if lang, _ := extrairLang([]string{"demo", "--lang", "pt"}); lang != "pt" {
		t.Fatalf("--lang pt parsed as %q", lang)
	}
	if lang, _ := extrairLang([]string{"demo", "--lang=es"}); lang != "es" {
		t.Fatalf("--lang=es parsed as %q", lang)
	}
	if lang, _ := extrairLang([]string{"demo"}); lang != "en" {
		t.Fatalf("default lang %q", lang)
	}
}
