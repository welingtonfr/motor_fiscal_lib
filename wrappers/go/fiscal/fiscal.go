// Package fiscal expõe o motor fiscal como singleton pronto para uso.
// O chamador não precisa montar manualmente todos os sub-calculators.
package fiscal

import (
	"github.com/welingtonfr/fiscal_lib/engine/pkg/calculator"
	difalcalc  "github.com/welingtonfr/fiscal_lib/engine/pkg/difal"
	icmspkg    "github.com/welingtonfr/fiscal_lib/engine/pkg/icms"
	ipipkg     "github.com/welingtonfr/fiscal_lib/engine/pkg/ipi"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/models"
	piscofins  "github.com/welingtonfr/fiscal_lib/engine/pkg/pis_cofins"
	reformapkg "github.com/welingtonfr/fiscal_lib/engine/pkg/reforma"
	simplespkg "github.com/welingtonfr/fiscal_lib/engine/pkg/simples"
	stpkg      "github.com/welingtonfr/fiscal_lib/engine/pkg/st"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/validacao"
)

var calc = calculator.New(
	icmspkg.New(),
	stpkg.New(),
	piscofins.New(),
	ipipkg.New(),
	difalcalc.New(),
	simplespkg.New(),
	reformapkg.New(),
)

// CalcularItem calcula todos os impostos de um item.
func CalcularItem(item models.ItemCalculo) models.ItemResultado {
	return calc.CalcularItem(item)
}

// CalcularNota calcula todos os itens e totaliza a nota.
func CalcularNota(nota models.NotaCalculo) models.NotaResultado {
	return calc.CalcularNota(nota)
}

// ValidarNota antecipa as rejeições da SEFAZ.
func ValidarNota(nota validacao.Nota) ([]validacao.Rejeicao, error) {
	return validacao.Validar(nota)
}
