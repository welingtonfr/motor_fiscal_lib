# fiscal_lib

Infraestrutura fiscal brasileira para reaproveitar em várias linguagens:

- **Motor fiscal em Go**: cálculo de tributos, compilado como biblioteca compartilhada (`.so` / `.dll`) com interface C e entrada e saída em JSON.
- **Wrappers para a ACBrLibNFe**: chamadas FFI finas para montagem de XML, assinatura e transmissão à SEFAZ.

A ideia é não duplicar lógica fiscal: quando uma regra muda, ela é atualizada em um lugar só.

> [!WARNING]
> **Projeto em validação (versão 0.2.0).** Há funcionalidades incompletas ou ausentes, e a interface pode mudar. Não use em produção sem conferir os resultados com a sua contabilidade. Veja [o que está pronto e o que falta](#situação-atual).
>
> **PRs e todo tipo de contribuição são muito bem-vindos.** Veja [como contribuir](#como-contribuir).

## Como funciona

O sistema chamador informa os dados do item **já com as alíquotas, CSTs e margens**, e o motor devolve bases e valores.

O motor **não**:

- mantém tabelas de alíquotas, NCM ou MVA;
- gera XML, assina documentos ou comunica com a SEFAZ (isso é papel da ACBrLib).

## Situação atual

| Tributo | O que já faz | O que falta ou tem limitação |
|---|---|---|
| ICMS | CSTs `00`, `10`, `20`, `70`, `51`, `90`, com redução de base | CST `51` retorna o ICMS integral, sem calcular o diferimento. Sem ICMS desonerado. CST `60` retorna zero |
| ICMS-ST | Base simples com MVA e redução de base, abatendo o ICMS próprio | Base dupla e ST retido anteriormente |
| DIFAL | Base única: `base × (alíquota interna − interestadual)` | Base dupla no cálculo do item, FCP e partilha entre UFs |
| PIS / COFINS | Cálculo por alíquota nos CSTs `01`, `02`, `03`, `49` e `99` | PIS/COFINS-ST. Os demais CSTs retornam zero |
| IPI | CSTs `50` e `99` | Demais CSTs retornam zero. O IPI não entra na base do ICMS-ST. Sem código de enquadramento |
| Simples Nacional | Crédito de ICMS nos CSOSNs `101` e `201` | CSOSN `900` não calcula |
| Reforma Tributária | CBS, IBS (UF e município), IS *ad valorem*, matriz do Simples Nacional (`gTribSN`), redução de base de bens de capital usados e valor líquido | IS *ad rem*, monofásica, diferimento, devolução de tributo e redução de alíquota |

Outros pontos que você precisa saber:

- **CST do ICMS** aceita 2 dígitos (`"20"`) ou 3 com a origem (`"020"`); o CSOSN tem 3 (`"101"`).
- **Informe o `CRT` em cada item** para a reforma. Sem ele o motor assume regime regular, e um MEI receberia IBS/CBS.
- **CST ou CSOSN desconhecido não gera erro**: o resultado vem zerado. Valide os códigos no seu sistema.
- **O regime é lido de cada item** (campo `Regime`). A configuração de `FiscalConfigurar` e os campos `Regime` e `UFEmitente` da nota ainda não influenciam o cálculo.
- **O total da nota** é `produtos − desconto + ICMS-ST + IPI`. Frete, seguro e outras despesas não têm campos próprios.
- **A cobertura de testes é parcial**: reforma, validações, eventos e arredondamento têm testes; ICMS-ST, DIFAL, PIS/COFINS, IPI e Simples (ICMS) ainda não.
- **A integração com a ACBrLib está em validação**: só chamadas locais foram testadas. Assinatura, envio e cancelamento ainda não foram exercitados, e não há projetos de exemplo.

## Wrappers

| Linguagem | Motor fiscal | ACBrLibNFe | Local |
|---|---|---|---|
| Dart / Flutter (Linux e Windows) | `FiscalCalc` | `AcbrNFe` | `wrappers/dart` |
| Java 17+ (JNA) | `FiscalCalc` | `AcbrNFe` | `wrappers/java` |
| Go | `fiscal` (importa o motor direto) | `acbr` (via purego) | `wrappers/go` |

## Compilação

Por enquanto, o uso é a partir do código-fonte.

**Requisitos**

- Go 1.22 ou superior para o motor (o wrapper Go exige 1.25);
- `make` e `gcc`;
- `mingw-w64`, para gerar a DLL do Windows a partir do Linux.

```bash
git clone https://github.com/welingtonfr/fiscal_lib.git
cd fiscal_lib/engine

make test            # testes
make build-linux     # gera dist/linux-x64/libfiscal.so
make build-windows   # gera dist/windows-x64/fiscal.dll
```

No Linux, para gerar as duas bibliotecas e copiá-las para o plugin Dart:

```bash
# Debian/Ubuntu: sudo apt-get install gcc gcc-mingw-w64-x86-64
scripts/build-engine.sh
```

## Uso

### Interface C

| Função | Entrada | Retorno |
|---|---|---|
| `FiscalConfigurar` | JSON `{"UFEmitente", "Regime"}` | envelope JSON |
| `FiscalCalcularItem` | JSON do item | envelope JSON |
| `FiscalCalcularNota` | JSON da nota, com `Itens` | envelope JSON, com itens e totais |
| `FiscalValidarNota` | JSON com os nomes das tags do XML | envelope JSON, com a lista de rejeições |
| `FiscalValidarEvento` | JSON do evento | envelope JSON, com autorizador e rejeições |
| `FiscalVersao` | nenhuma | texto simples (ex.: `0.2.0`) |
| `FiscalLiberarMemoria` | ponteiro retornado pela lib | nada |

Toda string retornada pela biblioteca deve ser liberada com `FiscalLiberarMemoria`. Os wrappers já fazem isso.

O envelope tem o formato `{"sucesso": bool, "dados": {...}, "erro": "...", "codigo": int}`. Os campos `dados`, `erro` e `codigo` são omitidos quando vazios.

### Exemplo de item

Entrada (as alíquotas são apenas ilustrativas):

```json
{
  "Regime": "lucro_presumido",
  "ValorTotal": 100.00,
  "ValorBC": 100.00,
  "CST": "00",
  "AliqICMS": 18,
  "CSTPis": "01",
  "AliqPIS": 0.65,
  "CSTCofins": "01",
  "AliqCOFINS": 3,
  "AliqCBS": 0.9,
  "AliqIBSUF": 0.1
}
```

Saída (resumida):

```json
{
  "sucesso": true,
  "dados": {
    "ICMS": { "ValorBC": 100, "AliqICMS": 18, "ValorICMS": 18 },
    "PIS": { "CST": "01", "ValorBC": 100, "Aliq": 0.65, "ValorPIS": 0.65 },
    "COFINS": { "CST": "01", "ValorBC": 100, "Aliq": 3, "ValorCOFINS": 3 },
    "Reforma": { "ValorBC": 100, "ValorCBS": 0.9, "ValorIBSUF": 0.1, "ValorIBS": 0.1 }
  }
}
```

A resposta completa também traz `Item` (eco da entrada), `ST`, `IPI` e `DIFAL`.

Campos de controle:

- `ValorBC` é a base já calculada por você (normalmente total menos desconto);
- ICMS-ST só é calculado com `"TemST": true`;
- IPI só é calculado com `"TemIPI": true`;
- DIFAL só é calculado quando `UFDestino` é informado, então envie esse campo apenas em operações em que o DIFAL se aplica.

A lista completa de campos está em [`engine/pkg/models`](engine/pkg/models).

### Simples Nacional na reforma (NT 2026.005)

| `CRT` | `TpRegimeIBSCBS` | O que o motor devolve em `Reforma` |
|---|---|---|
| 1 ou 2 | `1` (regime regular) | IBS e CBS |
| 1 | não informado | só `TribSN`, com IBS e CBS |
| 2 | não informado | IBS, com CBS zerada, e `TribSN` só com CBS |
| 3 | não informado ou `4` | IBS e CBS |
| 3 | `2` | IBS, CBS e `TribSN` com os dois |
| 3 | `3` | IBS, CBS e `TribSN` só com CBS |
| 4 (MEI) | não informado | nada de IBS e CBS |

As alíquotas do `TribSN` vêm em `AliqIBSSN` e `AliqCBSSN`. `GrupoIBSCBS: false` indica que o grupo `gIBSCBS` não deve ir no XML, e `TribSN` ausente (`null`) indica o mesmo para `gTribSN`. Com `CSTIBSCBS` `620` (monofásica), o motor não devolve nenhum dos dois.

Em devolução ou retorno por recusa, envie o mesmo `CRT`, regime e alíquotas da nota original.

### Validação antes do envio

`FiscalValidarNota` antecipa parte das rejeições da SEFAZ. Os campos usam os nomes das tags do XML; `dhEmi` e `tpAmb` são obrigatórios, porque definem quais regras estão em vigor.

```json
{ "mod": 55, "finNFe": 6, "tpNFDebito": "03", "dhEmi": "2026-12-15", "tpAmb": 1 }
```

```json
{ "sucesso": true, "dados": [ { "Regra": "B25.1-30", "Codigo": 1289, "NItem": 0, "Msg": "Tipo de nota de débito bloqueado" } ] }
```

Uma lista vazia **não garante a autorização**: só as regras abaixo são verificadas. Regras marcadas pela SEFAZ como "implementação futura" ficam desligadas, a menos que você envie `"regrasFuturas": true`.

| Nota Técnica | Regras |
|---|---|
| 2025.002 v1.60 | B25.1-30, I07-10/20/30, UB12-05, UB16a-10/20/30, UB16b-10, UB16c-10, W60-10 |
| 2026.005 | W59h-10/20, W59i-10, W59j-10 |
| 2026.006 | YC03-10, YC04-20, YC06-10 |
| 2026.008 | B25-80, I11c-10/20, NB01-10/20/30, W01a-10/20 |

Os campos de entrada estão em [`engine/pkg/validacao`](engine/pkg/validacao).

`FiscalValidarEvento` informa onde o evento é autorizado (`AN` ou `SVRS`) e verifica o cronograma e o cancelamento (NT 2026.011):

```json
{ "tpEvento": "211122", "mod": 55, "dhEvento": "2027-01-18", "tpAmb": 1 }
```

> [!IMPORTANT]
> O motor calcula e valida, mas **os campos novos só vão para o XML se a ACBrLib e os XSD que você usa os suportarem**. Na versão testada (1.5.0.498), parte dos campos da NT 2025.002 v1.60 e da NT 2026.005 e os eventos novos da NT 2026.011 não estão disponíveis.

### Dart / Flutter

Rode `scripts/build-engine.sh` antes, para que as bibliotecas sejam copiadas para o plugin. Depois, no `pubspec.yaml` do seu app:

```yaml
dependencies:
  fiscal_lib:
    path: ../fiscal_lib/wrappers/dart
```

```dart
import 'package:fiscal_lib/fiscal_libs.dart';

final calc = FiscalCalc.bundled();

final resposta = calc.calcularItem(const ItemCalculo(
  quantidade: 1,
  valorUnitario: 100,
  valorTotal: 100,
  valorBC: 100,
  regime: 'lucro_presumido',
  cst: '00',
  aliqICMS: 18,
));

if (resposta.sucesso) {
  print(resposta.dados['ICMS']['ValorICMS']);
}
```

No modelo Dart, o padrão é `regime: 'simples_nacional'` com CSOSN `400`. Informe os dois se o seu regime for outro.

### Java

Para embutir a biblioteca nativa no jar, copie-a antes de compilar:

- `libfiscal.so` para `wrappers/java/src/main/resources/linux-x86-64/`
- `fiscal.dll` para `wrappers/java/src/main/resources/win32-x86-64/`

```java
import com.fiscallib.calc.FiscalCalc;

FiscalCalc calc = FiscalCalc.open(); // ou FiscalCalc.open("/caminho/para/libfiscal.so")

String resposta = calc.calcularItem("""
    {"Regime": "lucro_presumido", "ValorBC": 100, "CST": "00", "AliqICMS": 18}
    """);
```

### Go

O wrapper Go usa o motor direto, sem biblioteca compartilhada. As tags `v0.1.0` publicadas são anteriores às mudanças descritas aqui (e o wrapper da ACBrLib nelas não funciona), então aponte para o clone local no seu `go.mod`. Para validar, importe `engine/pkg/validacao` direto.

```
require (
    github.com/welingtonfr/fiscal_lib/engine v0.0.0
    github.com/welingtonfr/fiscal_lib/wrappers/go v0.0.0
)

replace (
    github.com/welingtonfr/fiscal_lib/engine => ../fiscal_lib/engine
    github.com/welingtonfr/fiscal_lib/wrappers/go => ../fiscal_lib/wrappers/go
)
```

```go
import (
    "github.com/welingtonfr/fiscal_lib/engine/pkg/models"
    "github.com/welingtonfr/fiscal_lib/wrappers/go/fiscal"
)

res := fiscal.CalcularItem(models.ItemCalculo{
    Regime:   "lucro_presumido",
    ValorBC:  100,
    CST:      "00",
    AliqICMS: 18,
})
// res.ICMS.ValorICMS == 18
```

Depois, rode `go mod tidy`.

## ACBrLib

A [ACBrLib](https://www.projetoacbr.com.br/) **não é distribuída neste repositório**. Obtenha com o Projeto ACBr, respeitando os termos de licença deles:

- a biblioteca (`libacbrnfe64.so` ou `ACBrNFe64.dll`) e suas dependências;
- os schemas XSD e o arquivo `ACBrNFeServicos.ini`;
- a configuração `.ini` com o seu certificado, ambiente e UF.

Os wrappers exigem a versão **multi-thread (MT)** da ACBrLibNFe. Eles recebem o caminho da biblioteca na abertura, e `inicializar` deve ser chamado antes de qualquer outro método. Faça seus testes no **ambiente de homologação** da SEFAZ.

```dart
final nfe = AcbrNFe.open('/caminho/libacbrnfe64.so')
  ..inicializar('/caminho/acbr.ini');

nfe.carregarIni('/caminho/nota.ini');
nfe.assinar();
nfe.validar();
final xml = nfe.obterXml(); // guarde antes de enviar, para a contingência
final retorno = nfe.enviar();

nfe.close();
```

Carta de correção, vinculação de pagamento e demais eventos usam `carregarEventoIni` seguido de `enviarEvento`. Erros da biblioteca viram `AcbrException`.

O wrapper Go tem um teste de integração, que só faz chamadas locais:

```bash
cd wrappers/go
ACBR_LIB=/caminho/ACBrNFe64.dll go test ./acbr
```

## Estrutura do repositório

```
├── engine/            # motor fiscal em Go
│   ├── cbridge/       # funções exportadas para C
│   └── pkg/           # um pacote por tributo, modelos e orquestrador
├── wrappers/
│   ├── dart/
│   ├── go/
│   └── java/
└── scripts/           # build das bibliotecas
```

## Como contribuir

Toda ajuda é bem-vinda, seja você dev, contador ou alguém que conhece a rotina fiscal:

- **PRs** para as lacunas listadas acima;
- **casos de teste** com valores conferidos, que são o que mais ajuda na validação;
- **issues** relatando cálculo divergente, regra faltando ou dúvida;
- correções de documentação e exemplos de uso.

Para enviar um PR:

1. Faça um fork e crie uma branch.
2. Faça a alteração, com testes quando mexer em cálculo.
3. Rode `make test` em `engine/`.
4. Abra o PR explicando o que mudou. Em mudanças de regra fiscal, cite a base legal (lei, convênio, nota técnica).

Para mudanças grandes, abra uma issue antes, para alinharmos o caminho.

Ao relatar um problema de cálculo, informe o JSON de entrada, o resultado obtido e o esperado.

> [!CAUTION]
> Nunca envie certificados digitais, senhas, XMLs reais ou dados de clientes em issues, PRs ou testes. Use dados fictícios.

## Licença

Distribuído sob a [licença MIT](LICENSE), sem garantias. A conferência dos cálculos e o cumprimento das obrigações fiscais são responsabilidade de quem usa. A ACBrLib tem licença própria.
