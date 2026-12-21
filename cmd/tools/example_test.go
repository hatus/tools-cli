package main

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/hatus/tools-cli/internal/config"
)

// Cada ferramenta tem um .example com todas as chaves do schema no valor padrão.
func TestExampleConfigsMatchSchemas(t *testing.T) {
	for _, entry := range builtinTools() {
		data, err := os.ReadFile(filepath.Join("..", "..", "conf", entry.Name+".yaml.example"))
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, entry.Name+".yaml"), data, 0o600); err != nil {
			t.Fatal(err)
		}
		values, warnings := config.Load(dir, entry.Name, entry.Schema)
		want, _ := config.Load("", "", entry.Schema)
		if len(warnings) > 0 || !maps.Equal(values, want) {
			t.Errorf("%s: avisos %v, valores %v", entry.Name, warnings, values)
		}
		for _, field := range entry.Schema {
			if !hasKey(t, data, field.Key) {
				t.Errorf("%s: falta a chave %s no .example", entry.Name, field.Key)
			}
		}
	}
}

// hasKey diz se o YAML traz a chave pontuada key.
func hasKey(t *testing.T, data []byte, key string) bool {
	t.Helper()
	var node any
	if err := yaml.Unmarshal(data, &node); err != nil {
		t.Fatal(err)
	}
	for part := range strings.SplitSeq(key, ".") {
		entries, _ := node.(map[string]any)
		if node = entries[part]; node == nil {
			return false
		}
	}
	return true
}
