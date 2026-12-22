import 'dart:ffi';
import 'package:ffi/ffi.dart';

import 'acbr_nfe_models.dart';
import 'ffi_utils.dart';

const _bufSize = 128 * 1024;

typedef _InitN = Int32 Function(Pointer<IntPtr>, Pointer<Utf8>, Pointer<Utf8>);
typedef _InitD = int Function(Pointer<IntPtr>, Pointer<Utf8>, Pointer<Utf8>);
typedef _HN = Int32 Function(IntPtr);
typedef _HD = int Function(int);
typedef _StrN = Int32 Function(IntPtr, Pointer<Utf8>);
typedef _StrD = int Function(int, Pointer<Utf8>);
typedef _Str3N = Int32 Function(IntPtr, Pointer<Utf8>, Pointer<Utf8>, Pointer<Utf8>);
typedef _Str3D = int Function(int, Pointer<Utf8>, Pointer<Utf8>, Pointer<Utf8>);

typedef _BufN = Int32 Function(IntPtr, Pointer<Utf8>, Pointer<Int32>);
typedef _BufD = int Function(int, Pointer<Utf8>, Pointer<Int32>);
typedef _IntBufN = Int32 Function(IntPtr, Int32, Pointer<Utf8>, Pointer<Int32>);
typedef _IntBufD = int Function(int, int, Pointer<Utf8>, Pointer<Int32>);
typedef _StrBufN = Int32 Function(IntPtr, Pointer<Utf8>, Pointer<Utf8>, Pointer<Int32>);
typedef _StrBufD = int Function(int, Pointer<Utf8>, Pointer<Utf8>, Pointer<Int32>);
typedef _CfgBufN = Int32 Function(IntPtr, Pointer<Utf8>, Pointer<Utf8>, Pointer<Utf8>, Pointer<Int32>);
typedef _CfgBufD = int Function(int, Pointer<Utf8>, Pointer<Utf8>, Pointer<Utf8>, Pointer<Int32>);
typedef _ConsultarN = Int32 Function(IntPtr, Pointer<Utf8>, Bool, Pointer<Utf8>, Pointer<Int32>);
typedef _ConsultarD = int Function(int, Pointer<Utf8>, bool, Pointer<Utf8>, Pointer<Int32>);
typedef _EnviarN = Int32 Function(IntPtr, Int32, Bool, Bool, Bool, Pointer<Utf8>, Pointer<Int32>);
typedef _EnviarD = int Function(int, int, bool, bool, bool, Pointer<Utf8>, Pointer<Int32>);
typedef _CancelarN = Int32 Function(IntPtr, Pointer<Utf8>, Pointer<Utf8>, Pointer<Utf8>, Int32, Pointer<Utf8>, Pointer<Int32>);
typedef _CancelarD = int Function(int, Pointer<Utf8>, Pointer<Utf8>, Pointer<Utf8>, int, Pointer<Utf8>, Pointer<Int32>);
typedef _InutN = Int32 Function(IntPtr, Pointer<Utf8>, Pointer<Utf8>, Int32, Int32, Int32, Int32, Int32, Pointer<Utf8>, Pointer<Int32>);
typedef _InutD = int Function(int, Pointer<Utf8>, Pointer<Utf8>, int, int, int, int, int, Pointer<Utf8>, Pointer<Int32>);

/// Wrapper fino da ACBrLibNFe **MT** (libacbrnfe64.so / ACBrNFe64.dll).
///
/// Chame [inicializar] antes de qualquer outro método e [finalizar] ao terminar.
/// No Windows, as DLLs dependentes (libxml2, openssl...) devem estar na mesma pasta da DLL.
/// Erros (retorno < 0) viram [AcbrException].
class AcbrNFe {
  final DynamicLibrary _lib;
  int _h = 0;

  AcbrNFe._(this._lib);

  factory AcbrNFe.open(String path) => AcbrNFe._(DynamicLibrary.open(path));

  int get _handle => _h != 0 ? _h : (throw StateError('AcbrNFe: chame inicializar() antes'));

  /// Executa [fn] com um buffer de saída; devolve (retorno, texto, tamanho necessário).
  (int, String, int) _raw(int Function(Pointer<Utf8>, Pointer<Int32>) fn, int size) {
    final buf = calloc<Uint8>(size + 1).cast<Utf8>();
    final sz = calloc<Int32>()..value = size;
    try {
      final ret = fn(buf, sz);
      return (ret, decodeNativeBuffer(buf, size + 1), sz.value);
    } finally {
      calloc.free(buf);
      calloc.free(sz);
    }
  }

  String _ultimoRetorno(int size) {
    final f = _lib.lookupFunction<_BufN, _BufD>('NFE_UltimoRetorno');
    return _raw((b, z) => f(_handle, b, z), size).$2;
  }

  String _out(String nome, int Function(Pointer<Utf8>, Pointer<Int32>) fn) {
    var (ret, msg, necessario) = _raw(fn, _bufSize);
    if (necessario > _bufSize) msg = _ultimoRetorno(necessario); // resposta truncada
    if (ret < 0) throw AcbrException(nome, ret, msg.isEmpty ? _ultimoRetorno(_bufSize) : msg);
    return msg;
  }

  void _check(String nome, int ret) {
    if (ret < 0) throw AcbrException(nome, ret, _ultimoRetorno(_bufSize));
  }

  T _str<T>(String s, T Function(Pointer<Utf8>) fn) {
    final p = s.toNativeUtf8();
    try {
      return fn(p);
    } finally {
      malloc.free(p);
    }
  }

  /// [arqConfig] = caminho do .ini de configuração ('' usa o padrão).
  void inicializar(String arqConfig, {String chaveCrypt = ''}) {
    final f = _lib.lookupFunction<_InitN, _InitD>('NFE_Inicializar');
    final h = calloc<IntPtr>();
    try {
      final ret = _str(arqConfig, (a) => _str(chaveCrypt, (c) => f(h, a, c)));
      if (ret < 0) throw AcbrException('Inicializar', ret, 'Inicializar falhou');
      _h = h.value;
    } finally {
      calloc.free(h);
    }
  }

  void finalizar() {
    if (_h == 0) return;
    _lib.lookupFunction<_HN, _HD>('NFE_Finalizar')(_h);
    _h = 0;
  }

  void _semArg(String nome) =>
      _check(nome, _lib.lookupFunction<_HN, _HD>('NFE_$nome')(_handle));

  void _comStr(String nome, String arg) {
    final f = _lib.lookupFunction<_StrN, _StrD>('NFE_$nome');
    _str(arg, (a) => _check(nome, f(_handle, a)));
  }

  String _strBuf(String nome, String arg) {
    final f = _lib.lookupFunction<_StrBufN, _StrBufD>('NFE_$nome');
    return _str(arg, (a) => _out(nome, (b, z) => f(_handle, a, b, z)));
  }

  String _buf(String nome) {
    final f = _lib.lookupFunction<_BufN, _BufD>('NFE_$nome');
    return _out(nome, (b, z) => f(_handle, b, z));
  }

  void configGravar([String arqConfig = '']) => _comStr('ConfigGravar', arqConfig);
  void configLer([String arqConfig = '']) => _comStr('ConfigLer', arqConfig);

  void configGravarValor(String sessao, String chave, String valor) {
    final f = _lib.lookupFunction<_Str3N, _Str3D>('NFE_ConfigGravarValor');
    _str(sessao, (s) => _str(chave, (c) => _str(valor, (v) => _check('ConfigGravarValor', f(_handle, s, c, v)))));
  }

  String configLerValor(String sessao, String chave) {
    final f = _lib.lookupFunction<_CfgBufN, _CfgBufD>('NFE_ConfigLerValor');
    return _str(sessao, (s) => _str(chave, (c) => _out('ConfigLerValor', (b, z) => f(_handle, s, c, b, z))));
  }

  void limparLista() => _semArg('LimparLista');
  void limparListaEventos() => _semArg('LimparListaEventos');

  /// Carrega a nota a partir de conteúdo INI ou caminho de arquivo .ini.
  void carregarIni(String iniOuArquivo) => _comStr('CarregarINI', iniOuArquivo);
  void carregarXml(String xmlOuArquivo) => _comStr('CarregarXML', xmlOuArquivo);
  void assinar() => _semArg('Assinar');
  void validar() => _semArg('Validar');

  /// XML da nota carregada (após [assinar], é o que se guarda na contingência offline).
  String obterXml([int indice = 0]) {
    final f = _lib.lookupFunction<_IntBufN, _IntBufD>('NFE_ObterXml');
    return _out('ObterXml', (b, z) => f(_handle, indice, b, z));
  }

  String enviar({int lote = 1, bool sincrono = true, bool imprimir = false, bool zipado = false}) {
    final f = _lib.lookupFunction<_EnviarN, _EnviarD>('NFE_Enviar');
    return _out('Enviar', (b, z) => f(_handle, lote, imprimir, sincrono, zipado, b, z));
  }

  String consultar(String chaveNFe, {bool extrairEventos = false}) {
    final f = _lib.lookupFunction<_ConsultarN, _ConsultarD>('NFE_Consultar');
    return _str(chaveNFe, (c) => _out('Consultar', (b, z) => f(_handle, c, extrairEventos, b, z)));
  }

  String consultarRecibo(String recibo) => _strBuf('ConsultarRecibo', recibo);
  String statusServico() => _buf('StatusServico');
  String ultimoRetorno() => _ultimoRetorno(_bufSize);
  String versao() => _buf('Versao');

  /// Carrega um evento (INI): CC-e, vinculação de pagamento, eventos da reforma etc.
  void carregarEventoIni(String iniOuArquivo) => _comStr('CarregarEventoINI', iniOuArquivo);
  void carregarEventoXml(String xmlOuArquivo) => _comStr('CarregarEventoXML', xmlOuArquivo);

  /// Envia os eventos carregados. Para a reforma, carregue um por vez (NT 2026.011).
  String enviarEvento({int lote = 1}) {
    final f = _lib.lookupFunction<_IntBufN, _IntBufD>('NFE_EnviarEvento');
    return _out('EnviarEvento', (b, z) => f(_handle, lote, b, z));
  }

  String cancelar(String chaveNFe, String justificativa, String cnpjCpf, {int lote = 1}) {
    final f = _lib.lookupFunction<_CancelarN, _CancelarD>('NFE_Cancelar');
    return _str(chaveNFe, (c) => _str(justificativa, (j) => _str(cnpjCpf,
        (d) => _out('Cancelar', (b, z) => f(_handle, c, j, d, lote, b, z)))));
  }

  String inutilizar(String cnpj, String justificativa, int ano, int modelo, int serie, int numIni, int numFin) {
    final f = _lib.lookupFunction<_InutN, _InutD>('NFE_Inutilizar');
    return _str(cnpj, (c) => _str(justificativa, (j) =>
        _out('Inutilizar', (b, z) => f(_handle, c, j, ano, modelo, serie, numIni, numFin, b, z))));
  }

  void close() {
    finalizar();
    _lib.close();
  }
}
