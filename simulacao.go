package main

import (
	"fmt"
	"math"
)

// Cenario describes one restoration scenario. All fields are plain numbers so
// the same struct serves the CLI JSON file, the HTTP API and the demo.
type Cenario struct {
	Anos                  int     `json:"anos"`
	RiquezaInicial        float64 `json:"riqueza_inicial"`
	Capacidade            float64 `json:"capacidade"`
	AreaPlantadaHa        float64 `json:"area_plantada_ha"`
	Conectividade         float64 `json:"conectividade"`
	Pressao               float64 `json:"pressao"`
	EquitabilidadeInicial float64 `json:"equitabilidade_inicial"`
}

// Ano is one year of the simulated trajectory.
type Ano struct {
	Ano            int     `json:"ano"`
	Riqueza        float64 `json:"riqueza"`
	Shannon        float64 `json:"shannon"`
	Equitabilidade float64 `json:"equitabilidade"`
	RiquezaBase    float64 `json:"riqueza_sem_acao"`
	ShannonBase    float64 `json:"shannon_sem_acao"`
}

// Resultado is the full simulation output: trajectory plus summary.
type Resultado struct {
	Cenario            Cenario `json:"cenario"`
	CapacidadeEfetiva  float64 `json:"capacidade_efetiva"`
	TaxaCrescimento    float64 `json:"taxa_crescimento"`
	Serie              []Ano   `json:"serie"`
	RiquezaFinal       float64 `json:"riqueza_final"`
	ShannonFinal       float64 `json:"shannon_final"`
	RiquezaBaseFinal   float64 `json:"riqueza_sem_acao_final"`
	ShannonBaseFinal   float64 `json:"shannon_sem_acao_final"`
	GanhoRiquezaPct    float64 `json:"ganho_riqueza_pct"`
	AnoNoventaPorCento int     `json:"ano_90_por_cento"` // -1 if never reached
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func validar(c Cenario) error {
	switch {
	case c.Anos < 1 || c.Anos > 50:
		return fmt.Errorf("anos must be between 1 and 50 (got %d)", c.Anos)
	case c.RiquezaInicial < 1 || c.RiquezaInicial > 10000:
		return fmt.Errorf("riqueza_inicial must be between 1 and 10000 (got %g)", c.RiquezaInicial)
	case c.Capacidade < 1 || c.Capacidade > 10000:
		return fmt.Errorf("capacidade must be between 1 and 10000 (got %g)", c.Capacidade)
	case c.AreaPlantadaHa < 0 || c.AreaPlantadaHa > 100000:
		return fmt.Errorf("area_plantada_ha must be between 0 and 100000 (got %g)", c.AreaPlantadaHa)
	case c.Conectividade < 0 || c.Conectividade > 1:
		return fmt.Errorf("conectividade must be between 0 and 1 (got %g)", c.Conectividade)
	case c.Pressao < 0 || c.Pressao > 1:
		return fmt.Errorf("pressao must be between 0 and 1 (got %g)", c.Pressao)
	case c.EquitabilidadeInicial < 0.01 || c.EquitabilidadeInicial > 1:
		return fmt.Errorf("equitabilidade_inicial must be between 0.01 and 1 (got %g)", c.EquitabilidadeInicial)
	}
	return nil
}

// parametros derives the effective carrying capacity and growth rate.
// Planted area saturates (area/(area+25)); connectivity helps both the
// ceiling and the speed; pressure (grazing, fire, invasives...) lowers both.
func parametros(c Cenario) (kEfetiva, r, jAlvo float64) {
	areaFator := c.AreaPlantadaHa / (c.AreaPlantadaHa + 25)
	kEfetiva = c.Capacidade * (0.35 + 0.65*areaFator) * (1 - 0.45*c.Pressao) * (0.75 + 0.25*c.Conectividade)
	if kEfetiva < 1 {
		kEfetiva = 1
	}
	r = clamp(0.06+0.14*c.Conectividade+0.08*areaFator-0.05*c.Pressao, 0.01, 0.35)
	jAlvo = clamp(0.35+0.55*c.Conectividade-0.35*c.Pressao+0.15*areaFator, 0.05, 0.98)
	return kEfetiva, r, jAlvo
}

// trajetoria runs the deterministic year-by-year model:
// richness follows discrete logistic growth toward the effective capacity,
// evenness relaxes toward its target, and Shannon H' = J * ln(S).
func trajetoria(c Cenario) (riqueza, shannon, equit []float64) {
	k, r, jAlvo := parametros(c)
	s := c.RiquezaInicial
	j := c.EquitabilidadeInicial
	for ano := 0; ano <= c.Anos; ano++ {
		riqueza = append(riqueza, s)
		equit = append(equit, j)
		shannon = append(shannon, j*math.Log(math.Max(s, 1)))
		s = s + r*s*(1-s/k)
		if s < 1 {
			s = 1
		}
		j = j + 0.08*(jAlvo-j)
	}
	return riqueza, shannon, equit
}

// Simular runs the restoration scenario and the no-action baseline
// (no planting, connectivity reduced to 35% — isolated remnant).
func Simular(c Cenario) (Resultado, error) {
	if err := validar(c); err != nil {
		return Resultado{}, err
	}
	base := c
	base.AreaPlantadaHa = 0
	base.Conectividade = c.Conectividade * 0.35

	rq, sh, eq := trajetoria(c)
	rqB, shB, _ := trajetoria(base)
	k, r, _ := parametros(c)

	res := Resultado{
		Cenario:            c,
		CapacidadeEfetiva:  round2(k),
		TaxaCrescimento:    round4(r),
		AnoNoventaPorCento: -1,
	}
	for ano := 0; ano <= c.Anos; ano++ {
		res.Serie = append(res.Serie, Ano{
			Ano:            ano,
			Riqueza:        round2(rq[ano]),
			Shannon:        round3(sh[ano]),
			Equitabilidade: round3(eq[ano]),
			RiquezaBase:    round2(rqB[ano]),
			ShannonBase:    round3(shB[ano]),
		})
		if res.AnoNoventaPorCento < 0 && rq[ano] >= 0.9*k {
			res.AnoNoventaPorCento = ano
		}
	}
	res.RiquezaFinal = round2(rq[c.Anos])
	res.ShannonFinal = round3(sh[c.Anos])
	res.RiquezaBaseFinal = round2(rqB[c.Anos])
	res.ShannonBaseFinal = round3(shB[c.Anos])
	if rqB[c.Anos] > 0 {
		res.GanhoRiquezaPct = round2((rq[c.Anos]/rqB[c.Anos] - 1) * 100)
	}
	return res, nil
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round3(v float64) float64 { return math.Round(v*1000) / 1000 }
func round4(v float64) float64 { return math.Round(v*10000) / 10000 }

// CenarioDemo is the fixed, fictional demo scenario (deterministic offline).
func CenarioDemo() Cenario {
	return Cenario{
		Anos:                  30,
		RiquezaInicial:        42,
		Capacidade:            260,
		AreaPlantadaHa:        85,
		Conectividade:         0.72,
		Pressao:               0.28,
		EquitabilidadeInicial: 0.58,
	}
}
