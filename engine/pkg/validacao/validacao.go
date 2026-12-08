// Package validacao antecipa rejeições da SEFAZ. Os campos JSON usam os nomes das tags do XML.
package validacao

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"
)

// ── entrada ───────────────────────────────────────────────────────────────────

type Nota struct {
	Mod           int // 55 ou 65
	FinNFe        int
	TpNFDebito    string
	TpNFCredito   string
	TpOperGov     int
	DhEmi         string // AAAA-MM-DD...
	TpAmb         int    // 1 produção, 2 homologação
	RegrasFuturas bool   // liga as regras marcadas como "implementação futura"
	Det           []Item
	Total         Total
	GPgtoVinc     []Pgto
}

type Item struct {
	NItem            int
	Impostos         []string // tags presentes em det/imposto e impostoDevol
	QCom             float64
	VUnComLiq        *float64
	VProdLiq         *float64
	VItem            *float64
	VICMSPrevisto    *float64 // presença do grupo NB01
	IndBemMovelUsado int
	NDPI             string
	IBSCBS           *IBSCBS
}

type IBSCBS struct {
	GIBSCBS *GIBSCBS
	GTribSN *TribSN
}

type GIBSCBS struct {
	VBC    float64
	GRedBC *RedBC
}

type RedBC struct{ VRedBCIBS, VRedBCCBS *float64 }

type TribSN struct{ VIBSSN, VCBSSN float64 }

type Total struct {
	VProdLiqTot *float64
	GTribSN     *TribSN
	VNFTot      *float64
}

type Pgto struct {
	NPag        int
	IdTransacao string
	CNPJReceb   string
}

// ── resultado ─────────────────────────────────────────────────────────────────

type Rejeicao struct {
	Regra  string
	Codigo int
	NItem  int // 0 = regra da nota
	Msg    string
}

// ── vigência ──────────────────────────────────────────────────────────────────

type vigencia struct{ hom, prod string } // prod "" = implementação futura

var (
	lote1   = vigencia{"", "2026-12-14"}
	marco27 = vigencia{"2027-02-22", "2027-03-22"}
	nb0130  = vigencia{"2027-02-01", "2027-03-01"}
	ub1205  = vigencia{"2027-03-29", ""}
	futura  = vigencia{"9999-99-99", ""}
)

// ── Validar ───────────────────────────────────────────────────────────────────

func Validar(n Nota) ([]Rejeicao, error) {
	if len(n.DhEmi) < 10 {
		return nil, fmt.Errorf("dhEmi obrigatório (AAAA-MM-DD)")
	}
	data := n.DhEmi[:10]
	if _, err := time.Parse(time.DateOnly, data); err != nil {
		return nil, fmt.Errorf("dhEmi inválido: %w", err)
	}
	if n.TpAmb != 1 && n.TpAmb != 2 {
		return nil, fmt.Errorf("tpAmb deve ser 1 ou 2")
	}

	rej := []Rejeicao{}
	add := func(v vigencia, regra string, codigo, nItem int, msg string) {
		inicio := v.prod
		if n.TpAmb == 2 {
			inicio = v.hom
		}
		if n.RegrasFuturas && (v.prod == "" || v == futura) {
			inicio = ""
		} else if n.TpAmb == 1 && v.prod == "" {
			return
		}
		if data >= inicio {
			rej = append(rej, Rejeicao{regra, codigo, nItem, msg})
		}
	}

	if n.FinNFe == 6 && (n.TpNFDebito == "03" || n.TpNFDebito == "08") {
		add(lote1, "B25.1-30", 1289, 0, "Tipo de nota de débito bloqueado")
	}

	var somaLiq, somaItem, somaIBSSN, somaCBSSN float64
	temLiq, temSN := false, false

	for _, it := range n.Det {
		i := it.NItem

		if proibido := impostoProibido(n, it, data); proibido != "" {
			add(lote1, "B25-80", 1001, i, "NF-e de débito ou crédito somente para IBS/CBS: "+proibido)
		}

		if it.VItem != nil {
			somaItem += *it.VItem
		}
		if it.VProdLiq == nil {
			add(futura, "I11c-10", 1278, i, "Valor Líquido do Produto não informado")
		} else {
			temLiq = true
			somaLiq += *it.VProdLiq
			if n.FinNFe == 1 && it.VUnComLiq != nil && math.Abs(*it.VProdLiq-*it.VUnComLiq*it.QCom) > 0.01+1e-9 {
				add(lote1, "I11c-20", 1279, i, "Valor Líquido do Produto difere do calculado")
			}
		}

		antecip := n.TpNFDebito == "06" || n.TpOperGov == 4
		switch {
		case it.VICMSPrevisto != nil && n.Mod == 65:
			add(lote1, "NB01-10", 1280, i, "Grupo do ICMS Previsto informado indevidamente")
		case it.VICMSPrevisto != nil && !antecip:
			add(lote1, "NB01-20", 1280, i, "Grupo do ICMS Previsto informado indevidamente")
		case it.VICMSPrevisto == nil && n.Mod == 55 && antecip:
			add(nb0130, "NB01-30", 1281, i, "Grupo do ICMS Previsto não informado")
		}

		if it.NDPI != "" {
			switch {
			case n.Mod == 65:
				add(marco27, "I07-10", 1303, i, "Número do DPI não permitido na NFC-e")
			default:
				if !dpiValido(it.NDPI) {
					add(marco27, "I07-20", 1304, i, "Número do DPI inválido")
				}
				if !slices.Contains(it.Impostos, "II") {
					add(marco27, "I07-30", 1305, i, "Grupo do Imposto de Importação não informado")
				}
			}
		}

		if it.IBSCBS == nil {
			continue
		}
		if n.FinNFe == 3 {
			add(ub1205, "UB12-05", 1307, i, "Grupo IBSCBS informado indevidamente")
		}
		if sn := it.IBSCBS.GTribSN; sn != nil {
			temSN = true
			somaIBSSN += sn.VIBSSN
			somaCBSSN += sn.VCBSSN
		}
		g := it.IBSCBS.GIBSCBS
		if g == nil || n.Mod != 55 {
			continue
		}
		capital := it.IndBemMovelUsado == 2 || it.IndBemMovelUsado == 3
		switch r := g.GRedBC; {
		case r == nil:
			if capital {
				add(marco27, "UB16a-20", 1309, i, "Grupo de Redução da Base de Cálculo não informado")
			}
		case !capital:
			add(lote1, "UB16a-10", 1308, i, "Grupo de Redução da Base de Cálculo informado indevidamente")
		case r.VRedBCIBS == nil && r.VRedBCCBS == nil:
			add(marco27, "UB16a-30", 1310, i, "Nenhum valor no Grupo de Redução da Base de Cálculo")
		default:
			if r.VRedBCIBS != nil && *r.VRedBCIBS > g.VBC {
				add(marco27, "UB16b-10", 1311, i, "Redução da base do IBS maior que a base")
			}
			if r.VRedBCCBS != nil && *r.VRedBCCBS > g.VBC {
				add(marco27, "UB16c-10", 1312, i, "Redução da base da CBS maior que a base")
			}
		}
	}

	switch t := n.Total.VProdLiqTot; {
	case t == nil:
		if temLiq {
			add(lote1, "W01a-10", 1282, 0, "Total Líquido não informado")
		}
	case difere(*t, somaLiq):
		add(lote1, "W01a-20", 1283, 0, "Total Líquido difere do somatório dos itens")
	}

	switch t := n.Total.GTribSN; {
	case t == nil:
		if temSN {
			add(lote1, "W59h-10", 1275, 0, "Grupo de totais do Simples Nacional não informado")
		}
	case !temSN:
		add(lote1, "W59h-20", 1276, 0, "Grupo de totais do Simples Nacional informado indevidamente")
	default:
		if difere(t.VIBSSN, somaIBSSN) {
			add(lote1, "W59i-10", 1277, 0, "Total do IBS do Simples Nacional difere da soma dos itens")
		}
		if difere(t.VCBSSN, somaCBSSN) {
			add(lote1, "W59j-10", 1284, 0, "Total da CBS do Simples Nacional difere da soma dos itens")
		}
	}

	if t := n.Total.VNFTot; t != nil && difere(*t, somaItem) {
		add(futura, "W60-10", 1094, 0, "Total da NF-e difere da soma do total dos itens")
	}

	// shortcut: YC05-10 (tpMeioPgto) exige a tabela do IT 2026.001, que não está no repo.
	nPag, ids := map[int]bool{}, map[string]bool{}
	for _, p := range n.GPgtoVinc {
		if nPag[p.NPag] {
			add(lote1, "YC03-10", 215, 0, "nPag duplicado: "+strconv.Itoa(p.NPag))
		}
		if ids[p.IdTransacao] {
			add(lote1, "YC04-20", 215, 0, "idTransacao duplicado: "+p.IdTransacao)
		}
		nPag[p.NPag], ids[p.IdTransacao] = true, true
		if !cnpjValido(p.CNPJReceb) {
			add(lote1, "YC06-10", 1274, 0, "CNPJ do recebedor do pagamento inválido")
		}
	}

	return rej, nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func difere(a, b float64) bool { return math.Abs(a-b) > 0.005 }

// impostoProibido aplica B25-80 (NT 2025.002 v1.60 + NT 2026.008) e devolve a tag rejeitada.
func impostoProibido(n Nota, it Item, data string) string {
	if n.Mod != 55 || (n.FinNFe != 5 && n.FinNFe != 6 && n.TpOperGov != 2) {
		return ""
	}
	if n.FinNFe == 5 && slices.Contains([]string{"03", "04", "06"}, n.TpNFCredito) ||
		n.FinNFe == 6 && slices.Contains([]string{"07", "09"}, n.TpNFDebito) {
		return ""
	}
	antecip := n.FinNFe == 6 && n.TpNFDebito == "06"
	for _, tag := range it.Impostos {
		switch tag {
		case "ICMS":
			if antecip && it.VICMSPrevisto != nil {
				continue
			}
		case "PIS", "PISST", "COFINS", "COFINSST":
			if antecip && data[:4] == "2026" {
				continue
			}
		case "IPI":
			if antecip {
				continue
			}
		case "ISSQN", "II", "ICMSUFDest", "impostoDevol":
		default:
			continue
		}
		return tag
	}
	return ""
}

// mod11 soma os dígitos com pesos 2..maxPeso da direita para a esquerda.
func mod11(s string, maxPeso int) int {
	soma, peso := 0, 2
	for i := len(s) - 1; i >= 0; i-- {
		soma += int(s[i]-'0') * peso
		if peso++; peso > maxPeso {
			peso = 2
		}
	}
	return soma % 11
}

func dv(resto int) byte {
	if resto < 2 {
		return '0'
	}
	return byte('0' + 11 - resto)
}

// dpiValido: AAAANNNNNNNNNND com DV igual ao da chave de acesso.
func dpiValido(s string) bool {
	if len(s) != 15 {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return s[14] == dv(mod11(s[:14], 9))
}

// cnpjValido aceita o CNPJ alfanumérico (valor do caractere = ASCII - '0').
func cnpjValido(s string) bool {
	if len(s) != 14 || s == "00000000000000" {
		return false
	}
	for i, c := range s {
		digito := c >= '0' && c <= '9'
		if !digito && (i >= 12 || c < 'A' || c > 'Z') {
			return false
		}
	}
	return s[12] == dv(mod11(s[:12], 9)) && s[13] == dv(mod11(s[:13], 9))
}
