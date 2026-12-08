package icms

import (
	"github.com/welingtonfr/fiscal_lib/engine/pkg/internal/arred"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/models"
)

// ── interface ─────────────────────────────────────────────────────────────────

type Calculator interface {
	// cst: 2 dígitos ("20") ou 3 com a origem na frente ("020").
	// bc: base pré-calculada pelo chamador; reducao: % de redução (0 se nenhuma).
	// aliqCred: ignorado pelo icms puro (uso exclusivo do simples.Calculator).
	Calcular(cst string, bc, aliq, reducao, aliqCred float64) models.ResultadoICMS
}

// ── Calc ──────────────────────────────────────────────────────────────────────

type Calc struct{}

func New() *Calc { return &Calc{} }

func (c *Calc) Calcular(cst string, bc, aliq, reducao, aliqCred float64) models.ResultadoICMS {
	if len(cst) == 3 {
		cst = cst[1:]
	}
	switch cst {
	case "00", "10": // tributado integralmente (10 = tributado + ST, ICMS próprio idêntico ao 00)
		v := arred.Arred(bc * aliq / 100)
		return models.ResultadoICMS{ValorBC: bc, AliqICMS: aliq, ValorICMS: v}

	case "20", "70": // com redução de BC (70 = redução + ST, ICMS próprio segue a mesma lógica)
		bcRed := arred.Arred(bc * (1 - reducao/100))
		v := arred.Arred(bcRed * aliq / 100)
		return models.ResultadoICMS{ValorBC: bcRed, AliqICMS: aliq, ValorICMS: v}

	case "51": // diferimento — retorna ICMS integral; percentual diferido é responsabilidade do chamador
		v := arred.Arred(bc * aliq / 100)
		return models.ResultadoICMS{ValorBC: bc, AliqICMS: aliq, ValorICMS: v}

	case "90": // outros
		v := arred.Arred(bc * aliq / 100)
		return models.ResultadoICMS{ValorBC: bc, AliqICMS: aliq, ValorICMS: v}

	default: // 30, 40, 41, 50 (isento/NT/suspenso), 60 (ST retido anteriormente)
		return models.ResultadoICMS{}
	}
}
