#!/usr/bin/env bash
# Compila o motor (linux + windows via mingw) e copia para o plugin Dart.
# Requer: go, gcc, gcc-mingw-w64-x86-64.
set -euo pipefail
cd "$(dirname "$0")/../engine"
CC=gcc make build-linux
CC=x86_64-w64-mingw32-gcc make build-windows
cp ../dist/linux-x64/libfiscal.so ../wrappers/dart/linux/
cp ../dist/windows-x64/fiscal.dll ../wrappers/dart/windows/
