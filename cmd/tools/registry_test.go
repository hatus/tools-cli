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
