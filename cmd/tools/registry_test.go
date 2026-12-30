package main

import (
	"slices"
	"testing"

	"github.com/hatus/tools-cli/internal/tool"
)

func TestBuiltinToolsAreValid(t *testing.T) {
	seen := map[string]bool{}
	for _, entry := range builtinTools() {
		if !namePattern.MatchString(entry.Name) || slices.Contains(reserved, entry.Name) {
			t.Errorf("nome inválido: %q", entry.Name)
		}
		if seen[entry.Name] {
			t.Errorf("nome repetido: %q", entry.Name)
		}
		seen[entry.Name] = true
		if entry.Description == "" || entry.Run == nil {
			t.Errorf("%s: falta descrição ou Run", entry.Name)
		}
	}
}

func TestRegistrySortsAndCleansDescriptions(t *testing.T) {
	entries := newRegistry(tool.Tool{Name: "b", Description: "um\tdois\n"}, tool.Tool{Name: "a", Description: "x"})
	if got, want := entries.list(), "a\tx\nb\tum dois \n"; got != want {
		t.Errorf("list() = %q, esperava %q", got, want)
	}
}

// As duas limpezas de texto de fora: a de uma linha (controlChars) e a de
// mensagem (unsafeInMessage), que preserva TAB e quebra de linha.
func TestControlCharsPolicies(t *testing.T) {
	cases := []struct{ name, text, line, message string }{
		{"acentos", "ação pão", "ação pão", "ação pão"},
		{"escape", "a\x1b[31mb", "a [31mb", "a [31mb"},
		{"título da janela", "a\x1b]0;x\x07b", "a ]0;x b", "a ]0;x b"},
		{"CSI de 8 bits", "a\u009b31mb", "a 31mb", "a 31mb"},
		{"DEL", "a\x7fb", "a b", "a b"},
		{"sequência vira um espaço", "a\x00\x01\x02b", "a b", "a b"},
		{"TAB e quebra de linha", "a\tb\nc", "a b c", "a\tb\nc"},
		{"retorno de carro", "a\rb", "a b", "a b"},
	}
	for _, testCase := range cases {
		if got := controlChars.ReplaceAllString(testCase.text, " "); got != testCase.line {
			t.Errorf("%s: linha = %q, esperava %q", testCase.name, got, testCase.line)
		}
		if got := unsafeInMessage.ReplaceAllString(testCase.text, " "); got != testCase.message {
			t.Errorf("%s: mensagem = %q, esperava %q", testCase.name, got, testCase.message)
		}
	}
}
