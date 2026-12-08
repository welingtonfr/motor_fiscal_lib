package models

// ── resultados por tributo ────────────────────────────────────────────────────

type ResultadoICMS struct {
	ValorBC      float64
	AliqICMS     float64
	ValorICMS    float64
	ValorCredito float64 // crédito Simples Nacional (CSOSN 101/201), zero otherwise
}

type ResultadoST struct {
	ValorBCST        float64
	AliqST           float64
	ValorICMSST      float64
	ValorICMSProprio float64 // ICMS próprio do remetente (abatido no cálculo do ST)
}

type ResultadoPIS struct {
	CST      string
	ValorBC  float64
	Aliq     float64
	ValorPIS float64
}

type ResultadoCOFINS struct {
	CST         string
	ValorBC     float64
	Aliq        float64
	ValorCOFINS float64
}

type ResultadoIPI struct {
	CST      string
	ValorBC  float64
	Aliq     float64
	ValorIPI float64
}

type ResultadoDIFAL struct {
	Difal     float64
	BaseDifal float64
}

// ResultadoTribSN é o grupo gTribSN (NT 2026.005 UB115a).
type ResultadoTribSN struct {
	TemIBSSN   bool // false: não gerar gIBSSN
	AliqIBSSN  float64
	ValorIBSSN float64
	AliqCBSSN  float64
	ValorCBSSN float64
}

type ResultadoReforma struct {
	GrupoIBSCBS   bool             // false: não gerar gIBSCBS
	TribSN        *ResultadoTribSN // nil: não gerar gTribSN
	ValorRedBCIBS float64
	ValorRedBCCBS float64

	ValorBC     float64
	AliqCBS     float64
	ValorCBS    float64
	AliqIBSUF   float64
	ValorIBSUF  float64
	AliqIBSMun  float64
	ValorIBSMun float64
	ValorIBS    float64 // = ValorIBSUF + ValorIBSMun
	AliqIS      float64
	ValorIS     float64
}
