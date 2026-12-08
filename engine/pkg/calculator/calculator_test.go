package calculator

import (
	"testing"

	"github.com/welingtonfr/fiscal_lib/engine/pkg/difal"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/icms"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/ipi"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/models"
	piscofins "github.com/welingtonfr/fiscal_lib/engine/pkg/pis_cofins"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/reforma"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/simples"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/st"
)

func TestTotaisValorLiquidoESimples(t *testing.T) {
	c := New(icms.New(), st.New(), piscofins.New(), ipi.New(), difal.New(), simples.New(), reforma.New())
	item := models.ItemCalculo{Quantidade: 1, ValorUnitarioLiquido: 0.1, ValorBC: 10, CRT: 1, AliqIBSSN: 1, AliqCBSSN: 1}
	tot := c.CalcularNota(models.NotaCalculo{Itens: []models.ItemCalculo{item, item, item}}).Totais
	if tot.TotalProdLiq != 0.3 || !tot.TemTribSN || tot.TotalIBSSN != 0.3 || tot.TotalCBSSN != 0.3 {
		t.Errorf("%+v", tot)
	}
}
