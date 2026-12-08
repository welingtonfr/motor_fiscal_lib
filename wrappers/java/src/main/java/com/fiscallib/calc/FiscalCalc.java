package com.fiscallib.calc;

import com.sun.jna.Library;
import com.sun.jna.Native;
import com.sun.jna.Pointer;

import java.util.Map;

/**
 * Wrapper JNA do motor fiscal (libfiscal.so / fiscal.dll). Entrada e saida em JSON
 * ({"sucesso","dados","erro","codigo"}). A nativa vem embutida no jar (linux-x86-64 / win32-x86-64).
 */
public final class FiscalCalc {

    private interface Lib extends Library {
        Pointer FiscalVersao();
        void FiscalLiberarMemoria(Pointer p);
        Pointer FiscalConfigurar(String json);
        Pointer FiscalCalcularItem(String json);
        Pointer FiscalCalcularNota(String json);
        Pointer FiscalValidarNota(String json);
        Pointer FiscalValidarEvento(String json);
    }

    private final Lib lib;

    private FiscalCalc(Lib lib) {
        this.lib = lib;
    }

    /** Usa a lib embutida no jar. */
    public static FiscalCalc open() {
        return open("fiscal");
    }

    /** nameOrPath: nome ("fiscal") ou caminho completo da lib. */
    public static FiscalCalc open(String nameOrPath) {
        return new FiscalCalc(Native.load(nameOrPath, Lib.class, Map.of(Library.OPTION_STRING_ENCODING, "UTF-8")));
    }

    public String versao() {
        return take(lib.FiscalVersao());
    }

    public String configurar(String jsonConfig) {
        return take(lib.FiscalConfigurar(jsonConfig));
    }

    public String calcularItem(String jsonItem) {
        return take(lib.FiscalCalcularItem(jsonItem));
    }

    public String calcularNota(String jsonNota) {
        return take(lib.FiscalCalcularNota(jsonNota));
    }

    /** Entrada com os nomes das tags do XML; "dados" traz a lista de rejeições. */
    public String validarNota(String jsonNota) {
        return take(lib.FiscalValidarNota(jsonNota));
    }

    /** "dados" traz o autorizador (AN ou SVRS) e as rejeições do evento. */
    public String validarEvento(String jsonEvento) {
        return take(lib.FiscalValidarEvento(jsonEvento));
    }

    private String take(Pointer p) {
        try {
            return p.getString(0, "UTF-8");
        } finally {
            lib.FiscalLiberarMemoria(p);
        }
    }
}
