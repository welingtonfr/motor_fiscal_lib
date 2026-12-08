import 'dart:convert';
import 'dart:ffi';
import 'dart:io' show Platform;
import 'package:ffi/ffi.dart';

import 'ffi_utils.dart';
import 'fiscal_calc_models.dart';

// ── typedefs C ────────────────────────────────────────────────────────────────

typedef _VersaoNative = Pointer<Utf8> Function();
typedef _VersaoDart   = Pointer<Utf8> Function();

typedef _LiberarNative = Void Function(Pointer<Utf8>);
typedef _LiberarDart   = void Function(Pointer<Utf8>);

typedef _JsonInOutNative = Pointer<Utf8> Function(Pointer<Utf8>);
typedef _JsonInOutDart   = Pointer<Utf8> Function(Pointer<Utf8>);

// ── FiscalCalc ────────────────────────────────────────────────────────────────

/// Wrapper do motor fiscal Go (libfiscal.so / fiscal.dll).
///
/// Exemplo:
/// ```dart
/// final calc = FiscalCalc.open('/caminho/para/libfiscal.so');
/// final resp = calc.calcularItem(ItemCalculo(...));
/// calc.close();
/// ```
class FiscalCalc {
  final DynamicLibrary _lib;
  late final _VersaoDart   _versao;
  late final _LiberarDart  _liberar;
  late final _JsonInOutDart _configurar;
  late final _JsonInOutDart _calcularItem;
  late final _JsonInOutDart _calcularNota;
  late final _JsonInOutDart _validarNota;
  late final _JsonInOutDart _validarEvento;

  FiscalCalc._(this._lib) {
    _versao       = _lib.lookupFunction<_VersaoNative,   _VersaoDart>('FiscalVersao');
    _liberar      = _lib.lookupFunction<_LiberarNative,  _LiberarDart>('FiscalLiberarMemoria');
    _configurar   = _lib.lookupFunction<_JsonInOutNative, _JsonInOutDart>('FiscalConfigurar');
    _calcularItem = _lib.lookupFunction<_JsonInOutNative, _JsonInOutDart>('FiscalCalcularItem');
    _calcularNota = _lib.lookupFunction<_JsonInOutNative, _JsonInOutDart>('FiscalCalcularNota');
    _validarNota  = _lib.lookupFunction<_JsonInOutNative, _JsonInOutDart>('FiscalValidarNota');
    _validarEvento = _lib.lookupFunction<_JsonInOutNative, _JsonInOutDart>('FiscalValidarEvento');
  }

  factory FiscalCalc.open(String path) => FiscalCalc._(DynamicLibrary.open(path));

  /// Abre a lib embutida pelo plugin no bundle do app (Linux/Windows).
  factory FiscalCalc.bundled() =>
      FiscalCalc.open(Platform.isWindows ? 'fiscal.dll' : 'libfiscal.so');

  /// Versão da lib (ex. "0.1.0").
  String versao() {
    final ptr = _versao();
    final v = cStringToDart(ptr);
    _liberar(ptr);
    return v;
  }

  /// Configura UF do emitente e regime tributário para o contexto global da lib.
  RespostaFiscal configurar({required String ufEmitente, required String regime}) {
    return _callJson(_configurar, {'UFEmitente': ufEmitente, 'Regime': regime});
  }

  /// Calcula todos os impostos de um único item.
  RespostaFiscal calcularItem(ItemCalculo item) {
    return _callJson(_calcularItem, item.toJson());
  }

  /// Calcula todos os itens e totaliza a nota.
  RespostaFiscal calcularNota(NotaCalculo nota) {
    return _callJson(_calcularNota, nota.toJson());
  }

  /// Antecipa rejeições da SEFAZ. Chaves = tags do XML; `dados` é a lista de rejeições.
  RespostaFiscal validarNota(Map<String, dynamic> nota) => _callJson(_validarNota, nota);

  /// `dados` traz o Autorizador (AN ou SVRS) e as Rejeicoes do evento.
  RespostaFiscal validarEvento(Map<String, dynamic> evento) => _callJson(_validarEvento, evento);

  RespostaFiscal _callJson(_JsonInOutDart fn, Map<String, dynamic> input) {
    return withCString(jsonEncode(input), (ptr) {
      final outPtr = fn(ptr.cast());
      final json = cStringToDart(outPtr.cast());
      _liberar(outPtr.cast());
      return RespostaFiscal.fromJson(jsonDecode(json) as Map<String, dynamic>);
    });
  }

  /// Fecha a lib nativa. Após isso, não use esta instância.
  void close() => _lib.close();
}
