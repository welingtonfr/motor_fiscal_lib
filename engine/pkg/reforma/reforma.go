package reforma

import (
	"github.com/welingtonfr/fiscal_lib/engine/pkg/internal/arred"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/models"
)

// ── interface ─────────────────────────────────────────────────────────────────

// Entrada traz alíquotas em percentual, todas fornecidas pelo sistema chamador.
type Entrada struct {
	BC                                     float64
	AliqCBS, AliqIBSUF, AliqIBSMun, AliqIS float64

	// NT 2025.002 UB16a: bens de capital usados (indBemMovelUsado 2 ou 3)
	IndBemMovelUsado             int
	ValorLiqAquisicao            float64
	AnoAquisicao                 int
	ValorRedBCIBS, ValorRedBCCBS float64

	// NT 2026.005: CRT 0 = não informado (regime regular)
	CRT, TpRegimeIBSCBS  int
	CST                  string
	AliqIBSSN, AliqCBSSN float64
}

// Calculator calcula IBS, CBS e IS da Reforma Tributária (LC 214/2025).
// shortcut: IS ad rem, monofásica, diferimento, devolução e redução de alíquota não cobertos.
type Calculator interface {
	Calcular(e Entrada) models.ResultadoReforma
}

// ── Calc ──────────────────────────────────────────────────────────────────────

type Calc struct{}

func New() *Calc { return &Calc{} }

// grupos indica o que preencher no item conforme a matriz da NT 2026.005 seção 2.3.
type grupos struct{ ibsCBS, cbsZerada, ibsSN, cbsSN bool }

func matriz(crt, tp int, cst string) grupos {
	switch {
	case crt == 4: // MEI não informa IBSCBS
		return grupos{}
	case cst == "620": // monofásica: gIBSCBSMono, sem gTribSN
		return grupos{}
	case crt == 1 && tp == 0:
		return grupos{ibsSN: true, cbsSN: true}
	case crt == 2 && tp == 0:
		return grupos{ibsCBS: true, cbsZerada: true, cbsSN: true}
	case crt == 3 && tp == 2:
		return grupos{ibsCBS: true, ibsSN: true, cbsSN: true}
	case crt == 3 && tp == 3:
		return grupos{ibsCBS: true, cbsSN: true}
	default: // regime regular
		return grupos{ibsCBS: true}
	}
}

// redIBS aplica o art. 406: o abatimento da venda cai conforme o ano da aquisição.
func redIBS(e Entrada) float64 {
	if e.IndBemMovelUsado != 2 || e.ValorLiqAquisicao == 0 {
		return e.ValorRedBCIBS
	}
	fator := 1.0
	switch {
	case e.AnoAquisicao >= 2033: // a NT só lista até 2032: sem redução
		fator = 0
	case e.AnoAquisicao >= 2029:
		fator = float64(2038-e.AnoAquisicao) / 10
	}
	return arred.Arred(e.ValorLiqAquisicao * fator)
}

func (c *Calc) Calcular(e Entrada) models.ResultadoReforma {
	g := matriz(e.CRT, e.TpRegimeIBSCBS, e.CST)
	r := models.ResultadoReforma{
		GrupoIBSCBS: g.ibsCBS,
		AliqIS:      e.AliqIS,
		ValorIS:     arred.Arred(e.BC * e.AliqIS / 100),
	}

	if g.ibsCBS {
		if g.cbsZerada {
			e.AliqCBS = 0
		}
		r.ValorBC = e.BC
		if e.IndBemMovelUsado == 2 || e.IndBemMovelUsado == 3 {
			r.ValorRedBCIBS, r.ValorRedBCCBS = redIBS(e), e.ValorRedBCCBS
		}
		bcIBS, bcCBS := max(0, e.BC-r.ValorRedBCIBS), max(0, e.BC-r.ValorRedBCCBS)
		r.AliqCBS, r.ValorCBS = e.AliqCBS, arred.Arred(bcCBS*e.AliqCBS/100)
		r.AliqIBSUF, r.ValorIBSUF = e.AliqIBSUF, arred.Arred(bcIBS*e.AliqIBSUF/100)
		r.AliqIBSMun, r.ValorIBSMun = e.AliqIBSMun, arred.Arred(bcIBS*e.AliqIBSMun/100)
		r.ValorIBS = arred.Arred(r.ValorIBSUF + r.ValorIBSMun)
	}

	if g.cbsSN {
		t := &models.ResultadoTribSN{AliqCBSSN: e.AliqCBSSN, ValorCBSSN: arred.Arred(e.BC * e.AliqCBSSN / 100)}
		if g.ibsSN {
			t.TemIBSSN = true
			t.AliqIBSSN, t.ValorIBSSN = e.AliqIBSSN, arred.Arred(e.BC*e.AliqIBSSN/100)
		}
		r.TribSN = t
	}
	return r
}
