package validacao

import (
	"fmt"
	"slices"
	"time"
)

// Evento descreve um evento antes do envio (NT 2026.011 e NT 2026.006).
type Evento struct {
	TpEvento    string
	TpEventoAut string // evento a cancelar, quando TpEvento = 110001
	Mod         int    // 55 ou 65
	DhEvento    string // AAAA-MM-DD...
	TpAmb       int    // 1 produção, 2 homologação
}

type ResultadoEvento struct {
	Autorizador string // "AN" ou "SVRS"; envie um evento por requisição
	Rejeicoes   []Rejeicao
}

var (
	janeiro27 = vigencia{"2027-01-11", "2027-01-18"}
	abril27   = vigencia{"2027-03-08", "2027-04-05"}
	existente = vigencia{}

	// Eventos que a empresa envia e quando ficam disponíveis. Os 412xxx são do Fisco.
	eventos = map[string]vigencia{
		"110001": existente, "110300": lote1,
		"112110": existente, "112120": existente, "112130": existente, "112140": existente, "112150": existente,
		"211110": existente, "211124": existente, "211128": existente, "211130": existente, "211140": existente,
		"211150": existente, "212110": existente, "212120": existente,
		"211122": janeiro27, "211134": janeiro27,
		"112124": abril27, "112160": abril27, "211114": abril27, "211118": abril27, "211144": abril27,
		"211154": abril27, "211158": abril27, "211170": abril27, "211180": abril27, "211190": abril27,
	}

	// P23-10 do 110001. shortcut: a NT 2026.006 manda cancelar o 110300 pelo 110001, mas ele
	// não está nesta lista; seguimos a regra até a SEFAZ esclarecer.
	cancelaveis = []string{
		"112120", "112124", "112130", "112140", "112160", "211122", "211124",
		"211130", "211158", "211170", "211190", "412150", "412154",
	}
)

// ValidarEvento informa o autorizador e antecipa rejeições de um evento.
func ValidarEvento(e Evento) (ResultadoEvento, error) {
	r := ResultadoEvento{Autorizador: "SVRS", Rejeicoes: []Rejeicao{}}
	if len(e.DhEvento) < 10 {
		return r, fmt.Errorf("dhEvento obrigatório (AAAA-MM-DD)")
	}
	data := e.DhEvento[:10]
	if _, err := time.Parse(time.DateOnly, data); err != nil {
		return r, fmt.Errorf("dhEvento inválido: %w", err)
	}
	if e.TpAmb != 1 && e.TpAmb != 2 {
		return r, fmt.Errorf("tpAmb deve ser 1 ou 2")
	}
	// código 0 = a NT não define número de rejeição
	rejeitar := func(regra string, codigo int, msg string) {
		r.Rejeicoes = append(r.Rejeicoes, Rejeicao{Regra: regra, Codigo: codigo, Msg: msg})
	}

	alvo := e.TpEvento
	if e.TpEvento == "110001" {
		alvo = e.TpEventoAut
		if !slices.Contains(cancelaveis, alvo) {
			rejeitar("P23-10", 215, "Evento "+alvo+" não pode ser cancelado pelo 110001")
		}
	}
	if alvo == "211122" {
		r.Autorizador = "AN"
	}

	v, conhecido := eventos[e.TpEvento]
	if !conhecido {
		rejeitar("autor", 0, "Evento "+e.TpEvento+" desconhecido ou de autoria do Fisco")
		return r, nil
	}
	inicio := v.prod
	if e.TpAmb == 2 {
		inicio = v.hom
	}
	if data < inicio {
		rejeitar("cronograma", 0, "Evento "+e.TpEvento+" disponível a partir de "+inicio)
	}
	if e.Mod == 65 && e.TpEvento != "110300" {
		rejeitar("P12-10", 491, "Evento disponível somente para NF-e modelo 55")
	}
	if e.TpEvento == "112110" && e.TpAmb == 1 && data < "2028-01-01" {
		rejeitar("P01-01", 1354, "Evento não disponível")
	}
	return r, nil
}
