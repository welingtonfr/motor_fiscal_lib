package com.fiscallib.acbr;

import com.fiscallib.common.AcbrException;
import com.sun.jna.Library;
import com.sun.jna.Native;
import com.sun.jna.Pointer;
import com.sun.jna.ptr.IntByReference;
import com.sun.jna.ptr.PointerByReference;

import java.nio.charset.StandardCharsets;
import java.util.Map;

/**
 * Wrapper JNA fino da ACBrLibNFe MT. A ACBrLib NAO e distribuida aqui: o app fornece o binario
 * (e as DLLs dependentes / pasta dep) e passa o caminho em {@link #open(String)}.
 * Chame {@link #inicializar} antes dos demais metodos. Retorno menor que zero vira {@link AcbrException}.
 */
public final class AcbrNFe implements AutoCloseable {
    private static final int BUF = 128 * 1024;

    // booleanos da lib (Pascal Boolean) tem 1 byte, por isso byte e nao boolean
    private interface Lib extends Library {
        int NFE_Inicializar(PointerByReference handle, String arqConfig, String chaveCrypt);
        int NFE_Finalizar(Pointer h);
        int NFE_ConfigGravar(Pointer h, String arqConfig);
        int NFE_ConfigLer(Pointer h, String arqConfig);
        int NFE_ConfigGravarValor(Pointer h, String sessao, String chave, String valor);
        int NFE_ConfigLerValor(Pointer h, String sessao, String chave, byte[] buf, IntByReference sz);
        int NFE_LimparLista(Pointer h);
        int NFE_LimparListaEventos(Pointer h);
        int NFE_CarregarINI(Pointer h, String arq);
        int NFE_CarregarXML(Pointer h, String arq);
        int NFE_CarregarEventoINI(Pointer h, String arq);
        int NFE_CarregarEventoXML(Pointer h, String arq);
        int NFE_Assinar(Pointer h);
        int NFE_Validar(Pointer h);
        int NFE_ObterXml(Pointer h, int indice, byte[] buf, IntByReference sz);
        int NFE_Enviar(Pointer h, int lote, byte imprimir, byte sincrono, byte zipado, byte[] buf, IntByReference sz);
        int NFE_EnviarEvento(Pointer h, int lote, byte[] buf, IntByReference sz);
        int NFE_Consultar(Pointer h, String chave, byte extrairEventos, byte[] buf, IntByReference sz);
        int NFE_ConsultarRecibo(Pointer h, String recibo, byte[] buf, IntByReference sz);
        int NFE_Cancelar(Pointer h, String chave, String just, String cnpjCpf, int lote, byte[] buf, IntByReference sz);
        int NFE_Inutilizar(Pointer h, String cnpj, String just, int ano, int mod, int ser, int ini, int fim, byte[] buf, IntByReference sz);
        int NFE_StatusServico(Pointer h, byte[] buf, IntByReference sz);
        int NFE_UltimoRetorno(Pointer h, byte[] buf, IntByReference sz);
        int NFE_Versao(Pointer h, byte[] buf, IntByReference sz);
    }

    @FunctionalInterface
    private interface BufCall {
        int call(byte[] buf, IntByReference sz);
    }

    private final Lib lib;
    private Pointer h;

    private AcbrNFe(Lib lib) {
        this.lib = lib;
    }

    /** path: caminho de libacbrnfe64.so / ACBrNFe64.dll. */
    public static AcbrNFe open(String path) {
        return new AcbrNFe(Native.load(path, Lib.class, Map.of(Library.OPTION_STRING_ENCODING, "UTF-8")));
    }

    private Pointer h() {
        if (h == null) throw new IllegalStateException("AcbrNFe: chame inicializar() antes");
        return h;
    }

    static String texto(byte[] buf) {
        int n = 0;
        while (n < buf.length && buf[n] != 0) n++;
        // a lib devolve erros em ANSI mesmo com CodificacaoResposta=UTF-8: UTF-8 e, se inválido, Windows-1252
        try {
            return StandardCharsets.UTF_8.newDecoder().decode(java.nio.ByteBuffer.wrap(buf, 0, n)).toString();
        } catch (java.nio.charset.CharacterCodingException e) {
            return new String(buf, 0, n, java.nio.charset.Charset.forName("windows-1252"));
        }
    }

    private String ultimoRetorno(int size) {
        byte[] buf = new byte[size + 1];
        lib.NFE_UltimoRetorno(h(), buf, new IntByReference(size));
        return texto(buf);
    }

    private String out(String nome, BufCall fn) {
        byte[] buf = new byte[BUF + 1];
        IntByReference sz = new IntByReference(BUF);
        int ret = fn.call(buf, sz);
        String msg = sz.getValue() > BUF ? ultimoRetorno(sz.getValue()) : texto(buf); // resposta truncada
        if (ret < 0) throw new AcbrException(nome, ret, msg.isEmpty() ? ultimoRetorno(BUF) : msg);
        return msg;
    }

    private void check(String nome, int ret) {
        if (ret < 0) throw new AcbrException(nome, ret, ultimoRetorno(BUF));
    }

    public void inicializar(String arqConfig, String chaveCrypt) {
        PointerByReference ref = new PointerByReference();
        int ret = lib.NFE_Inicializar(ref, arqConfig, chaveCrypt);
        if (ret < 0) throw new AcbrException("Inicializar", ret, "Inicializar falhou");
        h = ref.getValue();
    }

    public void finalizar() {
        if (h == null) return;
        lib.NFE_Finalizar(h);
        h = null;
    }

    @Override
    public void close() { finalizar(); }

    public void configGravar(String arq) { check("ConfigGravar", lib.NFE_ConfigGravar(h(), arq)); }
    public void configLer(String arq) { check("ConfigLer", lib.NFE_ConfigLer(h(), arq)); }

    public void configGravarValor(String sessao, String chave, String valor) {
        check("ConfigGravarValor", lib.NFE_ConfigGravarValor(h(), sessao, chave, valor));
    }

    public String configLerValor(String sessao, String chave) {
        return out("ConfigLerValor", (b, z) -> lib.NFE_ConfigLerValor(h(), sessao, chave, b, z));
    }

    public void limparLista() { check("LimparLista", lib.NFE_LimparLista(h())); }
    public void limparListaEventos() { check("LimparListaEventos", lib.NFE_LimparListaEventos(h())); }

    public void carregarIni(String iniOuArquivo) { check("CarregarINI", lib.NFE_CarregarINI(h(), iniOuArquivo)); }
    public void carregarXml(String xmlOuArquivo) { check("CarregarXML", lib.NFE_CarregarXML(h(), xmlOuArquivo)); }
    public void assinar() { check("Assinar", lib.NFE_Assinar(h())); }
    public void validar() { check("Validar", lib.NFE_Validar(h())); }

    /** XML da nota carregada. */
    public String obterXml(int indice) { return out("ObterXml", (b, z) -> lib.NFE_ObterXml(h(), indice, b, z)); }

    public String enviar(int lote, boolean sincrono, boolean imprimir) {
        return out("Enviar", (b, z) -> lib.NFE_Enviar(h(), lote, bool(imprimir), bool(sincrono), (byte) 0, b, z));
    }

    /** Carrega um evento: CC-e, vinculacao de pagamento, eventos da reforma etc. */
    public void carregarEventoIni(String iniOuArquivo) {
        check("CarregarEventoINI", lib.NFE_CarregarEventoINI(h(), iniOuArquivo));
    }

    public void carregarEventoXml(String xmlOuArquivo) {
        check("CarregarEventoXML", lib.NFE_CarregarEventoXML(h(), xmlOuArquivo));
    }

    /** Envia os eventos carregados. Para a reforma, carregue um por vez (NT 2026.011). */
    public String enviarEvento(int lote) {
        return out("EnviarEvento", (b, z) -> lib.NFE_EnviarEvento(h(), lote, b, z));
    }

    public String consultar(String chave) {
        return out("Consultar", (b, z) -> lib.NFE_Consultar(h(), chave, (byte) 0, b, z));
    }

    public String consultarRecibo(String recibo) {
        return out("ConsultarRecibo", (b, z) -> lib.NFE_ConsultarRecibo(h(), recibo, b, z));
    }

    public String cancelar(String chave, String justificativa, String cnpjCpf, int lote) {
        return out("Cancelar", (b, z) -> lib.NFE_Cancelar(h(), chave, justificativa, cnpjCpf, lote, b, z));
    }

    public String inutilizar(String cnpj, String justificativa, int ano, int modelo, int serie, int numIni, int numFin) {
        return out("Inutilizar", (b, z) -> lib.NFE_Inutilizar(h(), cnpj, justificativa, ano, modelo, serie, numIni, numFin, b, z));
    }

    public String statusServico() { return out("StatusServico", (b, z) -> lib.NFE_StatusServico(h(), b, z)); }
    public String ultimoRetorno() { return ultimoRetorno(BUF); }
    public String versao() { return out("Versao", (b, z) -> lib.NFE_Versao(h(), b, z)); }

    private static byte bool(boolean v) { return (byte) (v ? 1 : 0); }
}
