// Package acbr e um wrapper Go para a ACBrLibNFe MT (Object Pascal).
// Usa purego (pure Go) para carregar a biblioteca em runtime —
// sem cgo, funciona em Linux e Windows sem precisar de gcc.
package acbr

import (
	"bytes"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/ebitengine/purego"
)

const bufSize = 128 * 1024

// Client e uma instancia da ACBrLibNFe. Chame Inicializar antes dos demais metodos.
type Client struct {
	lib, h uintptr

	fInicializar        func(h *uintptr, arqConfig, chaveCrypt string) int32
	fFinalizar          func(h uintptr) int32
	fConfigGravar       func(h uintptr, arqConfig string) int32
	fConfigLer          func(h uintptr, arqConfig string) int32
	fConfigGravarValor  func(h uintptr, sessao, chave, valor string) int32
	fConfigLerValor     func(h uintptr, sessao, chave string, buf *byte, sz *int32) int32
	fLimparLista        func(h uintptr) int32
	fLimparListaEventos func(h uintptr) int32
	fCarregarINI        func(h uintptr, arq string) int32
	fCarregarXML        func(h uintptr, arq string) int32
	fCarregarEventoINI  func(h uintptr, arq string) int32
	fCarregarEventoXML  func(h uintptr, arq string) int32
	fAssinar            func(h uintptr) int32
	fValidar            func(h uintptr) int32
	fObterXml           func(h uintptr, indice int32, buf *byte, sz *int32) int32
	fEnviar             func(h uintptr, lote int32, imprimir, sincrono, zipado bool, buf *byte, sz *int32) int32
	fEnviarEvento       func(h uintptr, lote int32, buf *byte, sz *int32) int32
	fConsultar          func(h uintptr, chave string, extrairEventos bool, buf *byte, sz *int32) int32
	fConsultarRecibo    func(h uintptr, recibo string, buf *byte, sz *int32) int32
	fCancelar           func(h uintptr, chave, just, cnpjCpf string, lote int32, buf *byte, sz *int32) int32
	fInutilizar         func(h uintptr, cnpj, just string, ano, mod, ser, ni, nf int32, buf *byte, sz *int32) int32
	fStatusServico      func(h uintptr, buf *byte, sz *int32) int32
	fUltimoRetorno      func(h uintptr, buf *byte, sz *int32) int32
	fVersao             func(h uintptr, buf *byte, sz *int32) int32
}

// Open carrega a biblioteca do caminho informado.
func Open(path string) (*Client, error) {
	lib, err := openLib(path)
	if err != nil {
		return nil, err
	}
	c := &Client{lib: lib}
	for nome, fn := range map[string]any{
		"Inicializar": &c.fInicializar, "Finalizar": &c.fFinalizar,
		"ConfigGravar": &c.fConfigGravar, "ConfigLer": &c.fConfigLer,
		"ConfigGravarValor": &c.fConfigGravarValor, "ConfigLerValor": &c.fConfigLerValor,
		"LimparLista": &c.fLimparLista, "LimparListaEventos": &c.fLimparListaEventos,
		"CarregarINI": &c.fCarregarINI, "CarregarXML": &c.fCarregarXML,
		"CarregarEventoINI": &c.fCarregarEventoINI, "CarregarEventoXML": &c.fCarregarEventoXML,
		"Assinar": &c.fAssinar, "Validar": &c.fValidar, "ObterXml": &c.fObterXml,
		"Enviar": &c.fEnviar, "EnviarEvento": &c.fEnviarEvento,
		"Consultar": &c.fConsultar, "ConsultarRecibo": &c.fConsultarRecibo,
		"Cancelar": &c.fCancelar, "Inutilizar": &c.fInutilizar,
		"StatusServico": &c.fStatusServico, "UltimoRetorno": &c.fUltimoRetorno, "Versao": &c.fVersao,
	} {
		purego.RegisterLibFunc(fn, lib, "NFE_"+nome)
	}
	return c, nil
}

// Close finaliza a instancia e libera a biblioteca.
func (c *Client) Close() {
	c.Finalizar()
	closeLib(c.lib)
}

// ── helpers ───────────────────────────────────────────────────────────────────

func raw(fn func(*byte, *int32) int32, size int32) (int32, string, int32) {
	buf := make([]byte, size+1)
	sz := size
	ret := fn(&buf[0], &sz)
	s, _, _ := bytes.Cut(buf, []byte{0})
	return ret, texto(s), sz
}

func (c *Client) ultimoRetorno(size int32) string {
	_, s, _ := raw(func(b *byte, z *int32) int32 { return c.fUltimoRetorno(c.h, b, z) }, size)
	return s
}

func (c *Client) out(fn func(*byte, *int32) int32) (string, error) {
	if c.h == 0 {
		return "", errNaoInicializado
	}
	ret, msg, necessario := raw(fn, bufSize)
	if necessario > bufSize { // resposta truncada
		msg = c.ultimoRetorno(necessario)
	}
	if ret < 0 {
		if msg == "" {
			msg = c.ultimoRetorno(bufSize)
		}
		return msg, fmt.Errorf("acbr (%d): %s", ret, msg)
	}
	return msg, nil
}

func (c *Client) check(fn func() int32) error {
	if c.h == 0 {
		return errNaoInicializado
	}
	if ret := fn(); ret < 0 {
		return fmt.Errorf("acbr (%d): %s", ret, c.ultimoRetorno(bufSize))
	}
	return nil
}

var errNaoInicializado = errors.New("acbr: chame Inicializar antes")

// ── API ───────────────────────────────────────────────────────────────────────

func (c *Client) Inicializar(arqConfig, chaveCrypt string) error {
	if ret := c.fInicializar(&c.h, arqConfig, chaveCrypt); ret < 0 {
		return fmt.Errorf("acbr (%d): Inicializar falhou", ret)
	}
	return nil
}

func (c *Client) Finalizar() {
	if c.h != 0 {
		c.fFinalizar(c.h)
		c.h = 0
	}
}

func (c *Client) ConfigGravar(arqConfig string) error {
	return c.check(func() int32 { return c.fConfigGravar(c.h, arqConfig) })
}

func (c *Client) ConfigLer(arqConfig string) error {
	return c.check(func() int32 { return c.fConfigLer(c.h, arqConfig) })
}

func (c *Client) ConfigGravarValor(sessao, chave, valor string) error {
	return c.check(func() int32 { return c.fConfigGravarValor(c.h, sessao, chave, valor) })
}

func (c *Client) ConfigLerValor(sessao, chave string) (string, error) {
	return c.out(func(b *byte, z *int32) int32 { return c.fConfigLerValor(c.h, sessao, chave, b, z) })
}

func (c *Client) LimparLista() error {
	return c.check(func() int32 { return c.fLimparLista(c.h) })
}

func (c *Client) LimparListaEventos() error {
	return c.check(func() int32 { return c.fLimparListaEventos(c.h) })
}

func (c *Client) CarregarINI(iniOuArquivo string) error {
	return c.check(func() int32 { return c.fCarregarINI(c.h, iniOuArquivo) })
}

func (c *Client) CarregarXML(xmlOuArquivo string) error {
	return c.check(func() int32 { return c.fCarregarXML(c.h, xmlOuArquivo) })
}

func (c *Client) Assinar() error {
	return c.check(func() int32 { return c.fAssinar(c.h) })
}

func (c *Client) Validar() error {
	return c.check(func() int32 { return c.fValidar(c.h) })
}

// ObterXml devolve o XML da nota carregada (guardar apos Assinar na contingencia offline).
func (c *Client) ObterXml(indice int) (string, error) {
	return c.out(func(b *byte, z *int32) int32 { return c.fObterXml(c.h, int32(indice), b, z) })
}

func (c *Client) Enviar(lote int, sincrono bool) (string, error) {
	return c.out(func(b *byte, z *int32) int32 { return c.fEnviar(c.h, int32(lote), false, sincrono, false, b, z) })
}

// CarregarEventoINI carrega um evento: CC-e, vinculacao de pagamento, eventos da reforma etc.
func (c *Client) CarregarEventoINI(iniOuArquivo string) error {
	return c.check(func() int32 { return c.fCarregarEventoINI(c.h, iniOuArquivo) })
}

func (c *Client) CarregarEventoXML(xmlOuArquivo string) error {
	return c.check(func() int32 { return c.fCarregarEventoXML(c.h, xmlOuArquivo) })
}

// EnviarEvento envia os eventos carregados. Para a reforma, carregue um por vez (NT 2026.011).
func (c *Client) EnviarEvento(lote int) (string, error) {
	return c.out(func(b *byte, z *int32) int32 { return c.fEnviarEvento(c.h, int32(lote), b, z) })
}

func (c *Client) Consultar(chaveNFe string) (string, error) {
	return c.out(func(b *byte, z *int32) int32 { return c.fConsultar(c.h, chaveNFe, false, b, z) })
}

func (c *Client) ConsultarRecibo(recibo string) (string, error) {
	return c.out(func(b *byte, z *int32) int32 { return c.fConsultarRecibo(c.h, recibo, b, z) })
}

func (c *Client) StatusServico() (string, error) {
	return c.out(func(b *byte, z *int32) int32 { return c.fStatusServico(c.h, b, z) })
}

func (c *Client) UltimoRetorno() (string, error) {
	return c.out(func(b *byte, z *int32) int32 { return c.fUltimoRetorno(c.h, b, z) })
}

func (c *Client) Versao() (string, error) {
	return c.out(func(b *byte, z *int32) int32 { return c.fVersao(c.h, b, z) })
}

func (c *Client) Cancelar(chaveNFe, justificativa, cnpjCpf string, lote int) (string, error) {
	return c.out(func(b *byte, z *int32) int32 {
		return c.fCancelar(c.h, chaveNFe, justificativa, cnpjCpf, int32(lote), b, z)
	})
}

func (c *Client) Inutilizar(cnpj, justificativa string, ano, modelo, serie, numIni, numFin int) (string, error) {
	return c.out(func(b *byte, z *int32) int32 {
		return c.fInutilizar(c.h, cnpj, justificativa,
			int32(ano), int32(modelo), int32(serie), int32(numIni), int32(numFin), b, z)
	})
}

// texto decodifica UTF-8 e, se inválido, Latin-1: a lib devolve erros em ANSI mesmo com CodificacaoResposta=UTF-8.
func texto(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	r := make([]rune, len(b))
	for i, c := range b {
		r[i] = rune(c)
	}
	return string(r)
}
