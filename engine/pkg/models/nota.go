package models

// ── entrada ───────────────────────────────────────────────────────────────────

type NotaCalculo struct {
	UFEmitente      string
	Regime          string
	CNPJEmitente    string
	CPFDestinatario string // vazio = consumidor anônimo (NFC-e permite)
	Itens           []ItemCalculo
}

// ── resultado ─────────────────────────────────────────────────────────────────

type Totais struct {
	TotalProdutos float64
	TotalDesconto float64
	TotalBC       float64
	TotalICMS     float64
	TotalCredito  float64 // crédito Simples Nacional acumulado
	TotalBCST     float64
	TotalICMSST   float64
	TotalPIS      float64
	TotalCOFINS   float64
	TotalIPI      float64
	TotalDIFAL    float64
	TotalCBS      float64
	TotalIBS      float64
	TotalNota     float64 // produtos + IPI + ST - desconto
	TotalProdLiq  float64 // NT 2026.008 W01a
	TemTribSN     bool    // NT 2026.005 W59h
	TotalIBSSN    float64
	TotalCBSSN    float64
}

type NotaResultado struct {
	Itens  []ItemResultado
	Totais Totais
}
