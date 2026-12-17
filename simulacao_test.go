package main

import (
	"math"
	"testing"
)

func TestDemoDeterministica(t *testing.T) {
	a, err := Simular(CenarioDemo())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Simular(CenarioDemo())
	if a.RiquezaFinal != b.RiquezaFinal || a.ShannonFinal != b.ShannonFinal || len(a.Serie) != 31 {
		t.Fatalf("demo not deterministic or wrong length: %+v", a)
	}
	if a.RiquezaFinal <= a.Cenario.RiquezaInicial {
		t.Fatalf("richness should grow: %v -> %v", a.Cenario.RiquezaInicial, a.RiquezaFinal)
	}
	if a.RiquezaFinal <= a.RiquezaBaseFinal {
		t.Fatalf("restoration should beat no action: %v vs %v", a.RiquezaFinal, a.RiquezaBaseFinal)
	}
	if a.GanhoRiquezaPct <= 0 {
		t.Fatalf("gain should be positive: %v", a.GanhoRiquezaPct)
	}
}

func TestShannonDerivado(t *testing.T) {
	res, err := Simular(CenarioDemo())
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range res.Serie {
		esperado := a.Equitabilidade * math.Log(math.Max(a.Riqueza, 1))
		if math.Abs(a.Shannon-esperado) > 0.01 {
			t.Fatalf("year %d: Shannon %v, expected J*ln(S)=%v", a.Ano, a.Shannon, esperado)
		}
		if a.Equitabilidade < 0 || a.Equitabilidade > 1 {
			t.Fatalf("year %d: evenness out of range %v", a.Ano, a.Equitabilidade)
		}
	}
}

func TestLogisticaRumoACapacidade(t *testing.T) {
	c := CenarioDemo()
	c.Anos = 50
	res, err := Simular(c)
	if err != nil {
		t.Fatal(err)
	}
	if res.RiquezaFinal > res.CapacidadeEfetiva*1.001 {
		t.Fatalf("richness overshoots capacity: %v > %v", res.RiquezaFinal, res.CapacidadeEfetiva)
	}
	if res.RiquezaFinal < 0.9*res.CapacidadeEfetiva {
		t.Fatalf("after 50y should approach capacity: %v vs %v", res.RiquezaFinal, res.CapacidadeEfetiva)
	}
	// Monotonic growth while below capacity.
	for i := 1; i < len(res.Serie); i++ {
		if res.Serie[i].Riqueza < res.Serie[i-1].Riqueza-0.01 {
			t.Fatalf("richness dropped at year %d", i)
		}
	}
}

func TestEfeitosDosControles(t *testing.T) {
	base := CenarioDemo()
	melhor := base
	melhor.AreaPlantadaHa = 300
	melhor.Conectividade = 1
	melhor.Pressao = 0
	pior := base
	pior.AreaPlantadaHa = 0
	pior.Conectividade = 0
	pior.Pressao = 1
	rBase, _ := Simular(base)
	rMelhor, _ := Simular(melhor)
	rPior, _ := Simular(pior)
	if !(rMelhor.RiquezaFinal > rBase.RiquezaFinal && rBase.RiquezaFinal > rPior.RiquezaFinal) {
		t.Fatalf("controls out of order: best=%v base=%v worst=%v",
			rMelhor.RiquezaFinal, rBase.RiquezaFinal, rPior.RiquezaFinal)
	}
	if !(rMelhor.ShannonFinal > rPior.ShannonFinal) {
		t.Fatalf("Shannon should follow: %v vs %v", rMelhor.ShannonFinal, rPior.ShannonFinal)
	}
}

func TestValidacao(t *testing.T) {
	invalidos := []Cenario{
		{Anos: 0, RiquezaInicial: 10, Capacidade: 100, EquitabilidadeInicial: 0.5},
		{Anos: 51, RiquezaInicial: 10, Capacidade: 100, EquitabilidadeInicial: 0.5},
		{Anos: 10, RiquezaInicial: 0, Capacidade: 100, EquitabilidadeInicial: 0.5},
		{Anos: 10, RiquezaInicial: 10, Capacidade: 100, Conectividade: 1.5, EquitabilidadeInicial: 0.5},
		{Anos: 10, RiquezaInicial: 10, Capacidade: 100, Pressao: -0.1, EquitabilidadeInicial: 0.5},
		{Anos: 10, RiquezaInicial: 10, Capacidade: 100, EquitabilidadeInicial: 0},
		{Anos: 10, RiquezaInicial: 10, Capacidade: 100, AreaPlantadaHa: -5, EquitabilidadeInicial: 0.5},
	}
	for i, c := range invalidos {
		if _, err := Simular(c); err == nil {
			t.Fatalf("case %d should be invalid: %+v", i, c)
		}
	}
}

func TestDeclinioAcimaDaCapacidade(t *testing.T) {
	c := CenarioDemo()
	c.RiquezaInicial = 400 // above effective capacity
	res, err := Simular(c)
	if err != nil {
		t.Fatal(err)
	}
	if res.RiquezaFinal >= 400 {
		t.Fatalf("richness above capacity should decline: %v", res.RiquezaFinal)
	}
}
