package main

import (
	"regexp"
	"slices"
	"strings"

	"github.com/hatus/tools-cli/internal/tool"
	"github.com/hatus/tools-cli/internal/tool/pomodoro"
)

// namePattern é o formato do nome de uma ferramenta.
var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// reserved são os subcomandos do `tools`: nenhuma ferramenta pode ter esses nomes.
var reserved = []string{"list", "help"}

// controlChars sai da descrição: o `tools list` é uma linha por ferramenta, com
// TAB entre o nome e a descrição.
var controlChars = regexp.MustCompile(`[\x00-\x1f\x7f-\x9f]+`)

// registry são as ferramentas do binário, em ordem de nome, com a descrição limpa.
type registry []tool.Tool

// builtinTools são as ferramentas que acompanham o `tools`. Para somar uma,
// acrescente-a aqui.
func builtinTools() []tool.Tool {
	return []tool.Tool{pomodoro.Definition()}
}

func newRegistry(tools ...tool.Tool) registry {
	for i := range tools {
		tools[i].Description = controlChars.ReplaceAllString(tools[i].Description, " ")
	}
	return slices.SortedFunc(slices.Values(tools), func(left, right tool.Tool) int {
		return strings.Compare(left.Name, right.Name)
	})
}

func (r registry) find(name string) (tool.Tool, bool) {
	for _, entry := range r {
		if entry.Name == name {
			return entry, true
		}
	}
	return tool.Tool{}, false
}

// list é o texto do `tools list`: nome, TAB, descrição, uma ferramenta por linha.
func (r registry) list() string {
	var output strings.Builder
	for _, entry := range r {
		output.WriteString(entry.Name + "\t" + entry.Description + "\n")
	}
	return output.String()
}
