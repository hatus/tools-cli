package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/hatus/tools-cli/internal/tool"
)

// A ferramenta recebe em Env.DataDir o diretório de dados do XDG.
func TestEnvDataDir(t *testing.T) {
	var got string
	probe := tool.Tool{
		Name: "sonda", Description: "guarda o DataDir",
		Run: func(_ context.Context, env tool.Env, _ []string) int {
			got = env.DataDir
			return 0
		},
	}
	testRig := newRig(t, probe)
	testRig.expect(testRig.run("sonda"), 0)
	if want := filepath.Join(os.Getenv("XDG_DATA_HOME"), "tools-cli"); got != want {
		t.Errorf("DataDir = %q, quero %q", got, want)
	}
}
