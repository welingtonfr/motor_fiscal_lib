package validacao

import "testing"

func TestValidarEvento(t *testing.T) {
	casos := []struct {
		nome        string
		e           Evento
		autorizador string
		regra       string // "" = aceito
		codigo      int
	}{
		{"211122 vai para o AN", Evento{"211122", "", 55, "2027-01-18", 1}, "AN", "", 0},
		{"211134 vai para a SVRS", Evento{"211134", "", 55, "2027-01-18", 1}, "SVRS", "", 0},
		{"antes da produção", Evento{"211134", "", 55, "2027-01-17", 1}, "SVRS", "cronograma", 0},
		{"homologação antecipada", Evento{"211190", "", 55, "2027-03-08", 2}, "SVRS", "", 0},
		{"fisco", Evento{"412150", "", 55, "2027-05-01", 1}, "SVRS", "autor", 0},
		{"cancela 211122 no AN", Evento{"110001", "211122", 55, "2027-05-01", 1}, "AN", "", 0},
		{"cancelamento não permitido", Evento{"110001", "211134", 55, "2027-05-01", 1}, "SVRS", "P23-10", 215},
		{"NFC-e vincula pagamento", Evento{"110300", "", 65, "2026-12-14", 1}, "SVRS", "", 0},
		{"NFC-e nos demais", Evento{"211134", "", 65, "2027-05-01", 1}, "SVRS", "P12-10", 491},
		{"112110 só em 2028", Evento{"112110", "", 55, "2027-05-01", 1}, "SVRS", "P01-01", 1354},
		{"112110 em homologação", Evento{"112110", "", 55, "2027-05-01", 2}, "SVRS", "", 0},
	}
	for _, c := range casos {
		r, err := ValidarEvento(c.e)
		if err != nil {
			t.Fatal(err)
		}
		regra, codigo := "", 0
		if len(r.Rejeicoes) > 0 {
			regra, codigo = r.Rejeicoes[0].Regra, r.Rejeicoes[0].Codigo
		}
		if r.Autorizador != c.autorizador || regra != c.regra || codigo != c.codigo {
			t.Errorf("%s: %+v", c.nome, r)
		}
	}
}
