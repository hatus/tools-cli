// Package config monta a configuração das ferramentas sobre o cli-kit/config:
// padrões do código, depois <ferramenta>.yaml.
package config

import (
	"os"

	kit "github.com/hatus/cli-kit/config"
	"github.com/hatus/cli-kit/xdg"
)

// Kind, Field e Values são os do cli-kit.
type (
	Kind   = kit.Kind
	Field  = kit.Field
	Values = kit.Values
)

// Tipos aceitos.
const (
	String = kit.String
	Int    = kit.Int
	Bool   = kit.Bool
)

// Dir é o diretório da config: TOOLS_CLI_CONF, senão o XDG.
func Dir() string {
	if dir := os.Getenv("TOOLS_CLI_CONF"); dir != "" {
		return dir
	}
	return xdg.ConfigDir("tools-cli")
}

// Load lê <tool>.yaml de dir sobre os padrões de schema. dir ou tool vazio não
// lê nada.
func Load(dir, tool string, schema []Field) (Values, []string) {
	return kit.Load(dir, []string{tool}, schema)
}

// Save grava em <dir>/<tool>.yaml as chaves de changes e só elas, como o
// cli-kit/config.
func Save(dir, tool string, schema []Field, changes Values) error {
	return kit.Save(dir, tool, schema, changes)
}

// SaveReason é o motivo curto de uma falha de Save, para mostrar na tela.
func SaveReason(err error) string { return kit.SaveReason(err) }
