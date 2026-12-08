package icms

import "testing"

func TestCSTComOrigem(t *testing.T) {
	for _, cst := range []string{"00", "000", "100"} {
		if v := New().Calcular(cst, 100, 18, 0, 0).ValorICMS; v != 18 {
			t.Errorf("CST %s: want 18, got %v", cst, v)
		}
	}
}
