package models

// ── entrada ───────────────────────────────────────────────────────────────────

// ItemCalculo contém todos os dados de um item já com as alíquotas configuradas
// pelo sistema chamador. O engine não faz lookup de tabelas.
type ItemCalculo struct {
	// identificação
	Codigo string
	CFOP   string
	NCM    string
	CEST   string // opcional; vazio se não aplicável

	// valores
	Quantidade    float64
	ValorUnitario float64
	ValorTotal    float64
	ValorDesconto float64
	ValorBC       float64 // base pré-calculada pelo chamador (ValorTotal - Desconto geralmente)

	// ICMS / Simples
	CST           string  // CST 3 dígitos (ex. "000") ou CSOSN 3 dígitos (ex. "101")
	AliqICMS      float64
	PercReducaoBC float64
	AliqCreditoSN float64 // alíquota de crédito Simples Nacional (CSOSN 101/201)

	// ST
	TemST           bool
	AliqMVA         float64
	AliqST          float64
	PercReducaoBCST float64

	// PIS / COFINS
	CSTPis     string
	AliqPIS    float64
	CSTCofins  string
	AliqCOFINS float64

	// IPI
	TemIPI  bool
	CSTIPI  string
	AliqIPI float64

	// DIFAL (interestadual → consumidor final)
	UFDestino         string
	AliqInterestadual float64
	AliqIntDestino    float64 // alíquota interna da UF destino

	// Reforma Tributária (LC 214/2025)
	AliqCBS    float64
	AliqIBSUF  float64 // IBS de competência da UF
	AliqIBSMun float64 // IBS de competência do Município
	AliqIS     float64 // Imposto Seletivo ad valorem (0 se não aplicável)

	// NT 2026.005 (Simples Nacional); CRT 0 = regime regular
	CRT            int
	TpRegimeIBSCBS int
	CSTIBSCBS      string
	AliqIBSSN      float64
	AliqCBSSN      float64

	// NT 2025.002 v1.60 UB16a (bens de capital usados)
	IndBemMovelUsado  int
	ValorLiqAquisicao float64
	AnoAquisicao      int
	ValorRedBCIBS     float64
	ValorRedBCCBS     float64

	// NT 2026.008 I11b (preço sem tributos)
	ValorUnitarioLiquido float64

	// regime
	Regime string // "simples_nacional" | "lucro_presumido" | "lucro_real"
}

// ── resultado ─────────────────────────────────────────────────────────────────

type ItemResultado struct {
	Item    ItemCalculo
	ValorProdLiq float64 // NT 2026.008 I11c
	ICMS    ResultadoICMS
	ST      ResultadoST
	PIS     ResultadoPIS
	COFINS  ResultadoCOFINS
	IPI     ResultadoIPI
	DIFAL   ResultadoDIFAL
	Reforma ResultadoReforma
}
