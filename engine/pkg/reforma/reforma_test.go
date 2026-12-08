package reforma

import "testing"

func TestCalcular(t *testing.T) {
	r := New().Calcular(Entrada{BC: 100, AliqCBS: 8.8, AliqIBSUF: 7.2, AliqIBSMun: 0.8})
	if r.ValorCBS != 8.80 || r.ValorIBSUF != 7.20 || r.ValorIBSMun != 0.80 || r.ValorIBS != 8.00 || r.ValorIS != 0 {
		t.Errorf("regular: %+v", r)
	}
	if v := New().Calcular(Entrada{BC: 50, AliqIS: 1}).ValorIS; v != 0.50 {
		t.Errorf("IS: want 0.50, got %v", v)
	}
}

// NT 2026.005 seção 2.3
func TestMatrizSimplesNacional(t *testing.T) {
	casos := []struct {
		nome                         string
		crt, tp                      int
		cst                          string
		ibsCBS, temSN, temIBSSN, cbs bool
	}{
		{"CRT1 regular", 1, 1, "000", true, false, false, true},
		{"CRT2 regular", 2, 1, "000", true, false, false, true},
		{"CRT1 sem regular", 1, 0, "000", false, true, true, false},
		{"CRT2 sem regular", 2, 0, "000", true, true, false, false},
		{"CRT3 normal", 3, 0, "000", true, false, false, true},
		{"CRT3 pendente 2", 3, 2, "000", true, true, true, true},
		{"CRT3 pendente 3", 3, 3, "000", true, true, false, true},
		{"CRT3 pendente 4", 3, 4, "000", true, false, false, true},
		{"MEI", 4, 0, "000", false, false, false, false},
		{"monofasica", 1, 0, "620", false, false, false, false},
	}
	for _, c := range casos {
		r := New().Calcular(Entrada{BC: 100, AliqCBS: 9, AliqIBSUF: 1, AliqIBSSN: 2, AliqCBSSN: 3, CRT: c.crt, TpRegimeIBSCBS: c.tp, CST: c.cst})
		temIBSSN := r.TribSN != nil && r.TribSN.TemIBSSN
		if r.GrupoIBSCBS != c.ibsCBS || (r.TribSN != nil) != c.temSN || temIBSSN != c.temIBSSN || (r.ValorCBS > 0) != c.cbs {
			t.Errorf("%s: %+v sn=%+v", c.nome, r, r.TribSN)
		}
	}
}

// NT 2025.002 v1.60 UB16b
func TestReducaoBensDeCapital(t *testing.T) {
	for ano, want := range map[int]float64{2028: 800, 2029: 720, 2030: 640, 2031: 560, 2032: 480, 2033: 0} {
		r := New().Calcular(Entrada{BC: 1000, AliqIBSUF: 10, IndBemMovelUsado: 2, ValorLiqAquisicao: 800, AnoAquisicao: ano})
		if r.ValorRedBCIBS != want || r.ValorIBSUF != (1000-want)/10 {
			t.Errorf("%d: red=%v ibs=%v", ano, r.ValorRedBCIBS, r.ValorIBSUF)
		}
	}
}
