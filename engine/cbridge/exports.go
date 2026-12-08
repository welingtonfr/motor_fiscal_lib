package main

/*
#include <stdlib.h>
*/
import "C"
import (
	"encoding/json"
	"sync"
	"unsafe"

	"github.com/welingtonfr/fiscal_lib/engine/pkg/calculator"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/config"
	difalcalc  "github.com/welingtonfr/fiscal_lib/engine/pkg/difal"
	icmspkg    "github.com/welingtonfr/fiscal_lib/engine/pkg/icms"
	ipipkg     "github.com/welingtonfr/fiscal_lib/engine/pkg/ipi"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/models"
	piscofins  "github.com/welingtonfr/fiscal_lib/engine/pkg/pis_cofins"
	reformapkg "github.com/welingtonfr/fiscal_lib/engine/pkg/reforma"
	simplespkg "github.com/welingtonfr/fiscal_lib/engine/pkg/simples"
	stpkg      "github.com/welingtonfr/fiscal_lib/engine/pkg/st"
	"github.com/welingtonfr/fiscal_lib/engine/pkg/validacao"
)

const versao = "0.2.0"

var (
	calcOnce sync.Once
	calc     *calculator.Calc
)

func getCalc() *calculator.Calc {
	calcOnce.Do(func() {
		calc = calculator.New(
			icmspkg.New(),
			stpkg.New(),
			piscofins.New(),
			ipipkg.New(),
			difalcalc.New(),
			simplespkg.New(),
			reformapkg.New(),
		)
	})
	return calc
}

// ── helpers JSON ──────────────────────────────────────────────────────────────

type resposta struct {
	Sucesso bool        `json:"sucesso"`
	Dados   interface{} `json:"dados,omitempty"`
	Erro    string      `json:"erro,omitempty"`
	Codigo  int         `json:"codigo,omitempty"`
}

func jsonOK(dados interface{}) *C.char {
	b, _ := json.Marshal(resposta{Sucesso: true, Dados: dados})
	return C.CString(string(b))
}

func jsonErr(codigo int, msg string) *C.char {
	b, _ := json.Marshal(resposta{Sucesso: false, Erro: msg, Codigo: codigo})
	return C.CString(string(b))
}

// ── exports ───────────────────────────────────────────────────────────────────

//export FiscalVersao
func FiscalVersao() *C.char {
	return C.CString(versao)
}

//export FiscalLiberarMemoria
func FiscalLiberarMemoria(ptr *C.char) {
	C.free(unsafe.Pointer(ptr))
}

//export FiscalConfigurar
func FiscalConfigurar(jsonConfig *C.char) *C.char {
	var cfg config.ConfigFiscal
	if err := json.Unmarshal([]byte(C.GoString(jsonConfig)), &cfg); err != nil {
		return jsonErr(1001, "config inválida: "+err.Error())
	}
	config.Configurar(cfg)
	return jsonOK(nil)
}

//export FiscalCalcularItem
func FiscalCalcularItem(jsonItem *C.char) *C.char {
	var item models.ItemCalculo
	if err := json.Unmarshal([]byte(C.GoString(jsonItem)), &item); err != nil {
		return jsonErr(9001, "entrada inválida: "+err.Error())
	}
	return jsonOK(getCalc().CalcularItem(item))
}

//export FiscalCalcularNota
func FiscalCalcularNota(jsonNota *C.char) *C.char {
	var nota models.NotaCalculo
	if err := json.Unmarshal([]byte(C.GoString(jsonNota)), &nota); err != nil {
		return jsonErr(9001, "entrada inválida: "+err.Error())
	}
	return jsonOK(getCalc().CalcularNota(nota))
}

//export FiscalValidarNota
func FiscalValidarNota(jsonNota *C.char) *C.char {
	var nota validacao.Nota
	if err := json.Unmarshal([]byte(C.GoString(jsonNota)), &nota); err != nil {
		return jsonErr(9001, "entrada inválida: "+err.Error())
	}
	rejeicoes, err := validacao.Validar(nota)
	if err != nil {
		return jsonErr(9001, "entrada inválida: "+err.Error())
	}
	return jsonOK(rejeicoes)
}

//export FiscalValidarEvento
func FiscalValidarEvento(jsonEvento *C.char) *C.char {
	var evento validacao.Evento
	if err := json.Unmarshal([]byte(C.GoString(jsonEvento)), &evento); err != nil {
		return jsonErr(9001, "entrada inválida: "+err.Error())
	}
	resultado, err := validacao.ValidarEvento(evento)
	if err != nil {
		return jsonErr(9001, "entrada inválida: "+err.Error())
	}
	return jsonOK(resultado)
}

func main() {}
