package acbr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Integracao com a lib real (somente chamadas locais): ACBR_LIB=/caminho/ACBrNFe64.dll go test ./acbr
func TestLibReal(t *testing.T) {
	path := os.Getenv("ACBR_LIB")
	if path == "" {
		t.Skip("ACBR_LIB não definido")
	}
	c, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := c.Versao(); err == nil {
		t.Error("sem Inicializar deveria falhar")
	}
	if err := c.Inicializar(filepath.Join(t.TempDir(), "acbr.ini"), ""); err != nil {
		t.Fatal(err)
	}
	if v, err := c.Versao(); err != nil || v == "" {
		t.Fatalf("versao=%q err=%v", v, err)
	}
	if err := c.ConfigGravarValor("NFe", "ModeloDF", "1"); err != nil {
		t.Fatal(err)
	}
	if v, err := c.ConfigLerValor("NFe", "ModeloDF"); err != nil || v != "1" {
		t.Fatalf("config=%q err=%v", v, err)
	}
	_, err = c.ConfigLerValor("Inexistente", "x")
	if err == nil || !strings.Contains(err.Error(), ": ") || strings.HasSuffix(err.Error(), ": ") {
		t.Errorf("erro sem mensagem da lib: %v", err)
	}
	if err := c.LimparLista(); err != nil {
		t.Error(err)
	}
}

func TestTextoAnsi(t *testing.T) {
	if got := texto([]byte{'S', 'e', 's', 's', 0xE3, 'o'}); got != "Sessão" {
		t.Errorf("ANSI: %q", got)
	}
	if got := texto([]byte("Sessão")); got != "Sessão" {
		t.Errorf("UTF-8: %q", got)
	}
}
