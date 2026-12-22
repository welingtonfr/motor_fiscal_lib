import 'dart:convert';
import 'dart:ffi';
import 'dart:typed_data';
import 'package:ffi/ffi.dart';

/// Converte uma String Dart para *Char C (UTF-8), executa [fn] e libera a memória.
T withCString<T>(String s, T Function(Pointer<Utf8> ptr) fn) {
  final ptr = s.toNativeUtf8();
  try {
    return fn(ptr);
  } finally {
    malloc.free(ptr);
  }
}

/// Lê texto C terminado em \0 (até [maxLength] bytes). A ACBrLib devolve mensagens de erro em
/// ANSI mesmo com CodificacaoResposta=UTF-8: tenta UTF-8 e, se inválido, cai para Latin-1.
String decodeNativeBuffer(Pointer<Utf8> pointer, [int maxLength = 1 << 30]) {
  final bytes = pointer.cast<Uint8>();
  var length = 0;
  while (length < maxLength && bytes[length] != 0) {
    length++;
  }
  final Uint8List data = bytes.asTypedList(length);
  try {
    return utf8.decode(data);
  } on FormatException {
    return latin1.decode(data);
  }
}

/// Lê um *Char C como String Dart sem liberar (use quando o ponteiro é gerenciado pela lib).
String cStringToDart(Pointer<Utf8> ptr) => decodeNativeBuffer(ptr);
