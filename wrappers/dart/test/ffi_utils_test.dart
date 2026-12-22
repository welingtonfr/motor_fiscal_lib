import 'dart:ffi';
import 'dart:typed_data';
import 'package:ffi/ffi.dart';
import 'package:fiscal_lib/src/ffi_utils.dart';
import 'package:test/test.dart';

String decode(List<int> bytes, [int? max]) {
  final p = calloc<Uint8>(bytes.length + 1);
  p.asTypedList(bytes.length + 1).setAll(0, [...bytes, 0]);
  try {
    return decodeNativeBuffer(p.cast<Utf8>(), max ?? bytes.length + 1);
  } finally {
    calloc.free(p);
  }
}

void main() {
  test('UTF-8 válido', () => expect(decode(Uint8List.fromList([...'Sessão'.codeUnits.take(4), 0xC3, 0xA3, 0x6F])), 'Sessão'));
  test('ANSI (Windows-1252) vira texto legível', () => expect(decode([0x53, 0x65, 0x73, 0x73, 0xE3, 0x6F]), 'Sessão'));
  test('respeita o limite', () => expect(decode([0x61, 0x62, 0x63], 2), 'ab'));
}
