// Package config monta a configuração das ferramentas sobre o go-libs/config:
// padrões do código, depois <ferramenta>.yaml.
package config

import (
	"os"

	lib "github.com/hatus/go-libs/config"
	"github.com/hatus/go-libs/config/xdg"
)

// Kind, Field e Values são os do go-libs.
type (
	Kind   = lib.Kind
	Field  = lib.Field
	Values = lib.Values
)

// Tipos aceitos.
const (
	String = lib.String
	Int    = lib.Int
	Bool   = lib.Bool
)

// Dir é o diretório da config: TOOLS_CLI_CONF, senão o XDG. Sem caminho absoluto
// para o XDG, é vazio: nada é lido nem gravado.
func Dir() string {
	if dir := os.Getenv("TOOLS_CLI_CONF"); dir != "" {
		return dir
	}
	dir, _ := xdg.ConfigDir("tools-cli") // com erro, dir é vazio
	return dir
}

// Load lê <tool>.yaml de dir sobre os padrões de schema. dir ou tool vazio não
// lê nada.
func Load(dir, tool string, schema []Field) (Values, []string) {
	return lib.Load(dir, []string{tool}, schema)
}

// Save grava em <dir>/<tool>.yaml as chaves de changes e só elas, como o
// go-libs/config.
func Save(dir, tool string, schema []Field, changes Values) error {
	return lib.Save(dir, tool, schema, changes)
}

// SaveReason é o motivo curto de uma falha de Save, para mostrar na tela.
func SaveReason(err error) string { return lib.SaveReason(err) }
