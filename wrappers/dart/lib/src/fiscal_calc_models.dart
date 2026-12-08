/// Modelos de entrada e saída do motor fiscal.
/// Nomes em PascalCase espelham os campos JSON do engine Go.

class ItemCalculo {
  final String codigo;
  final String cfop;
  final String ncm;
  final String cest;
  final double quantidade;
  final double valorUnitario;
  final double valorTotal;
  final double valorDesconto;
  final double valorBC;

  // ICMS / Simples
  final String cst;
  final double aliqICMS;
  final double percReducaoBC;
  final double aliqCreditoSN;

  // ST
  final bool temST;
  final double aliqMVA;
  final double aliqST;
  final double percReducaoBCST;

  // PIS / COFINS
  final String cstPis;
  final double aliqPIS;
  final String cstCofins;
  final double aliqCOFINS;

  // IPI
  final bool temIPI;
  final String cstipi;
  final double aliqIPI;

  // DIFAL
  final String ufDestino;
  final double aliqInterestadual;
  final double aliqIntDestino;

  // Reforma Tributária
  final double aliqCBS;
  final double aliqIBSUF;
  final double aliqIBSMun;
  final double aliqIS;

  final String regime; // "simples_nacional" | "lucro_presumido" | "lucro_real"

  // NT 2026.005 (crt 0 = regime regular)
  final int crt;
  final int tpRegimeIBSCBS;
  final String cstIBSCBS;
  final double aliqIBSSN;
  final double aliqCBSSN;

  // NT 2025.002 v1.60: bens de capital usados
  final int indBemMovelUsado;
  final double valorLiqAquisicao;
  final int anoAquisicao;
  final double valorRedBCIBS;
  final double valorRedBCCBS;

  // NT 2026.008
  final double valorUnitarioLiquido;

  const ItemCalculo({
    this.codigo = '',
    this.cfop = '',
    this.ncm = '',
    this.cest = '',
    required this.quantidade,
    required this.valorUnitario,
    required this.valorTotal,
    this.valorDesconto = 0,
    required this.valorBC,
    this.cst = '400',
    this.aliqICMS = 0,
    this.percReducaoBC = 0,
    this.aliqCreditoSN = 0,
    this.temST = false,
    this.aliqMVA = 0,
    this.aliqST = 0,
    this.percReducaoBCST = 0,
    this.cstPis = '07',
    this.aliqPIS = 0,
    this.cstCofins = '07',
    this.aliqCOFINS = 0,
    this.temIPI = false,
    this.cstipi = '',
    this.aliqIPI = 0,
    this.ufDestino = '',
    this.aliqInterestadual = 0,
    this.aliqIntDestino = 0,
    this.aliqCBS = 0,
    this.aliqIBSUF = 0,
    this.aliqIBSMun = 0,
    this.aliqIS = 0,
    this.regime = 'simples_nacional',
    this.crt = 0,
    this.tpRegimeIBSCBS = 0,
    this.cstIBSCBS = '',
    this.aliqIBSSN = 0,
    this.aliqCBSSN = 0,
    this.indBemMovelUsado = 0,
    this.valorLiqAquisicao = 0,
    this.anoAquisicao = 0,
    this.valorRedBCIBS = 0,
    this.valorRedBCCBS = 0,
    this.valorUnitarioLiquido = 0,
  });

  Map<String, dynamic> toJson() => {
        'Codigo': codigo,
        'CFOP': cfop,
        'NCM': ncm,
        'CEST': cest,
        'Quantidade': quantidade,
        'ValorUnitario': valorUnitario,
        'ValorTotal': valorTotal,
        'ValorDesconto': valorDesconto,
        'ValorBC': valorBC,
        'CST': cst,
        'AliqICMS': aliqICMS,
        'PercReducaoBC': percReducaoBC,
        'AliqCreditoSN': aliqCreditoSN,
        'TemST': temST,
        'AliqMVA': aliqMVA,
        'AliqST': aliqST,
        'PercReducaoBCST': percReducaoBCST,
        'CSTPis': cstPis,
        'AliqPIS': aliqPIS,
        'CSTCofins': cstCofins,
        'AliqCOFINS': aliqCOFINS,
        'TemIPI': temIPI,
        'CSTIPI': cstipi,
        'AliqIPI': aliqIPI,
        'UFDestino': ufDestino,
        'AliqInterestadual': aliqInterestadual,
        'AliqIntDestino': aliqIntDestino,
        'AliqCBS': aliqCBS,
        'AliqIBSUF': aliqIBSUF,
        'AliqIBSMun': aliqIBSMun,
        'AliqIS': aliqIS,
        'CRT': crt,
        'TpRegimeIBSCBS': tpRegimeIBSCBS,
        'CSTIBSCBS': cstIBSCBS,
        'AliqIBSSN': aliqIBSSN,
        'AliqCBSSN': aliqCBSSN,
        'IndBemMovelUsado': indBemMovelUsado,
        'ValorLiqAquisicao': valorLiqAquisicao,
        'AnoAquisicao': anoAquisicao,
        'ValorRedBCIBS': valorRedBCIBS,
        'ValorRedBCCBS': valorRedBCCBS,
        'ValorUnitarioLiquido': valorUnitarioLiquido,
        'Regime': regime,
      };
}

class NotaCalculo {
  final String ufEmitente;
  final String regime;
  final String cnpjEmitente;
  final String cpfDestinatario;
  final List<ItemCalculo> itens;

  const NotaCalculo({
    required this.ufEmitente,
    required this.regime,
    required this.cnpjEmitente,
    this.cpfDestinatario = '',
    required this.itens,
  });

  Map<String, dynamic> toJson() => {
        'UFEmitente': ufEmitente,
        'Regime': regime,
        'CNPJEmitente': cnpjEmitente,
        'CPFDestinatario': cpfDestinatario,
        'Itens': itens.map((i) => i.toJson()).toList(),
      };
}

/// Resposta padronizada do engine: {"sucesso": bool, "dados": {...}, "erro": "...", "codigo": int}
class RespostaFiscal {
  final bool sucesso;
  final dynamic dados;
  final String erro;
  final int codigo;

  const RespostaFiscal({
    required this.sucesso,
    this.dados,
    this.erro = '',
    this.codigo = 0,
  });

  factory RespostaFiscal.fromJson(Map<String, dynamic> json) => RespostaFiscal(
        sucesso: json['sucesso'] as bool,
        dados: json['dados'],
        erro: (json['erro'] as String?) ?? '',
        codigo: (json['codigo'] as int?) ?? 0,
      );
}
