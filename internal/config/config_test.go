package config

import (
	"os"
	"path/filepath"
	"testing"
)

var saveSchema = []Field{
	{Key: "board", Kind: String, Default: "auto"},
	{Key: "speed.start", Kind: Int, Default: 8, Min: 1, Max: 60},
}

// Só o <ferramenta>.yaml é lido, e gravar muda só a chave pedida.
func TestLoadAndSaveToolFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.yaml")
	if err := os.WriteFile(path, []byte("# meu\nboard: a # t\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Save(dir, "x", saveSchema, Values{"board": "b"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "# meu\nboard: b # t\n"; string(data) != want {
		t.Errorf("gravado %q, esperava %q", data, want)
	}
	for _, other := range []string{"tools.yaml", "y.yaml"} {
		if err := os.WriteFile(filepath.Join(dir, other), []byte("board: outro\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	values, warnings := Load(dir, "x", saveSchema)
	if values.Text("board") != "b" || values.Int("speed.start") != 8 || len(warnings) != 0 {
		t.Errorf("%v, avisos %q", values, warnings)
	}
}

func TestDir(t *testing.T) {
	t.Setenv("HOME", "/h")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("TOOLS_CLI_CONF", "")
	for _, step := range []struct{ env, value, want string }{
		{"", "", "/h/.config/tools-cli"},
		{"XDG_CONFIG_HOME", "/x", "/x/tools-cli"},
		{"TOOLS_CLI_CONF", "/c", "/c"},
	} {
		if step.env != "" {
			t.Setenv(step.env, step.value)
		}
		if got := Dir(); got != step.want {
			t.Errorf("Dir() = %q, esperava %q", got, step.want)
		}
	}
}
