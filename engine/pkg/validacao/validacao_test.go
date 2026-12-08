package validacao

import (
	"slices"
	"testing"
)

func p(v float64) *float64 { return &v }

func base(item Item) Nota {
	item.NItem = 1
	return Nota{Mod: 55, FinNFe: 1, DhEmi: "2027-05-01T10:00:00-03:00", TpAmb: 1, Det: []Item{item}}
}

func regras(t *testing.T, n Nota) map[string]int {
	t.Helper()
	rej, err := Validar(n)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]int{}
	for _, r := range rej {
		m[r.Regra] = r.Codigo
	}
	return m
}

func comRed(ind int, r *RedBC) Nota {
	return base(Item{IndBemMovelUsado: ind, IBSCBS: &IBSCBS{GIBSCBS: &GIBSCBS{VBC: 100, GRedBC: r}}})
}

func comSN(total *TribSN) Nota {
	n := base(Item{IBSCBS: &IBSCBS{GTribSN: &TribSN{VIBSSN: 1, VCBSSN: 2}}})
	n.Total.GTribSN = total
	return n
}

func comLiq(un, prod float64, total *float64) Nota {
	n := base(Item{QCom: 3, VUnComLiq: p(un), VProdLiq: p(prod)})
	n.Total.VProdLiqTot = total
	return n
}

func debito(tp string, item Item) Nota {
	n := base(item)
	n.FinNFe, n.TpNFDebito = 6, tp
	return n
}

func pgtos(lista ...Pgto) Nota {
	n := base(Item{})
	n.GPgtoVinc = lista
	return n
}

func nfce(item Item) Nota {
	n := base(item)
	n.Mod = 65
	return n
}

func TestRegras(t *testing.T) {
	ok := Pgto{1, "tx1", "11222333000181"}
	sn := &TribSN{VIBSSN: 1, VCBSSN: 2}
	casos := []struct {
		regra           string
		codigo          int
		valido, rejeita Nota
	}{
		{"B25.1-30", 1289, debito("09", Item{}), debito("03", Item{})},
		{"B25-80", 1001, debito("09", Item{Impostos: []string{"ICMS"}}), debito("01", Item{Impostos: []string{"ICMS"}})},
		{"I11c-20", 1279, comLiq(1.003, 3.00, p(3)), comLiq(1, 3.02, p(3.02))},
		{"W01a-10", 1282, comLiq(1, 3, p(3)), comLiq(1, 3, nil)},
		{"W01a-20", 1283, comLiq(1, 3, p(3)), comLiq(1, 3, p(4))},
		{"NB01-10", 1280, nfce(Item{}), nfce(Item{VICMSPrevisto: p(0)})},
		{"NB01-20", 1280, debito("06", Item{VICMSPrevisto: p(1)}), base(Item{VICMSPrevisto: p(1)})},
		{"NB01-30", 1281, debito("06", Item{VICMSPrevisto: p(1)}), debito("06", Item{})},
		{"I07-10", 1303, nfce(Item{}), nfce(Item{NDPI: "202600000000015"})},
		{"I07-20", 1304, base(Item{NDPI: "202600000000015", Impostos: []string{"II"}}), base(Item{NDPI: "202600000000012", Impostos: []string{"II"}})},
		{"I07-30", 1305, base(Item{NDPI: "202600000000015", Impostos: []string{"II"}}), base(Item{NDPI: "202600000000015"})},
		{"UB16a-10", 1308, comRed(2, &RedBC{VRedBCIBS: p(10)}), comRed(1, &RedBC{VRedBCIBS: p(10)})},
		{"UB16a-20", 1309, comRed(0, nil), comRed(2, nil)},
		{"UB16a-30", 1310, comRed(3, &RedBC{VRedBCCBS: p(1)}), comRed(3, &RedBC{})},
		{"UB16b-10", 1311, comRed(2, &RedBC{VRedBCIBS: p(100)}), comRed(2, &RedBC{VRedBCIBS: p(101)})},
		{"UB16c-10", 1312, comRed(2, &RedBC{VRedBCCBS: p(100)}), comRed(2, &RedBC{VRedBCCBS: p(101)})},
		{"W59h-10", 1275, comSN(sn), comSN(nil)},
		{"W59h-20", 1276, comSN(sn), func() Nota { n := base(Item{}); n.Total.GTribSN = sn; return n }()},
		{"W59i-10", 1277, comSN(sn), comSN(&TribSN{VIBSSN: 9, VCBSSN: 2})},
		{"W59j-10", 1284, comSN(sn), comSN(&TribSN{VIBSSN: 1, VCBSSN: 9})},
		{"YC03-10", 215, pgtos(ok), pgtos(ok, Pgto{1, "tx2", ok.CNPJReceb})},
		{"YC04-20", 215, pgtos(ok), pgtos(ok, Pgto{2, "tx1", ok.CNPJReceb})},
		{"YC06-10", 1274, pgtos(Pgto{1, "a1", "12ABC34501DE35"}), pgtos(Pgto{1, "a1", "11222333000180"})},
	}
	for _, c := range casos {
		if _, achou := regras(t, c.valido)[c.regra]; achou {
			t.Errorf("%s: rejeitou caso válido", c.regra)
		}
		if got := regras(t, c.rejeita)[c.regra]; got != c.codigo {
			t.Errorf("%s: want %d, got %d", c.regra, c.codigo, got)
		}
	}
}

func TestVigencia(t *testing.T) {
	futuras := base(Item{VItem: p(1), IBSCBS: &IBSCBS{}})
	futuras.FinNFe, futuras.Total.VNFTot = 3, p(2)

	tem := func(n Nota, regra string, quer bool) {
		t.Helper()
		if _, achou := regras(t, n)[regra]; achou != quer {
			t.Errorf("%s em %s tpAmb=%d futuras=%v: want %v", regra, n.DhEmi[:10], n.TpAmb, n.RegrasFuturas, quer)
		}
	}
	for _, r := range []string{"I11c-10", "W60-10", "UB12-05"} {
		tem(futuras, r, false)
		futuras.RegrasFuturas = true
		tem(futuras, r, true)
		futuras.RegrasFuturas = false
	}
	futuras.TpAmb = 2
	tem(futuras, "UB12-05", true) // homologação a partir de 29/03/2027
	tem(futuras, "W60-10", false)

	n := debito("03", Item{})
	n.DhEmi = "2026-12-13"
	tem(n, "B25.1-30", false)
	n.TpAmb = 2
	tem(n, "B25.1-30", true)
	n.TpAmb, n.DhEmi = 1, "2026-12-14"
	tem(n, "B25.1-30", true)

	nb := debito("06", Item{})
	nb.DhEmi = "2027-02-28"
	tem(nb, "NB01-30", false)

	if _, err := Validar(Nota{TpAmb: 1}); err == nil {
		t.Error("sem dhEmi deveria dar erro")
	}
	if !slices.Equal([]bool{dpiValido("x"), cnpjValido("00000000000000")}, []bool{false, false}) {
		t.Error("entradas inválidas aceitas")
	}
}
