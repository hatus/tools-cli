package pomodoro

import (
	"context"
	"testing"

	"github.com/gdamore/tcell/v3"

	"github.com/hatus/tools-cli/internal/config"
	"github.com/hatus/tools-cli/internal/screentest"
	"github.com/hatus/tools-cli/internal/tool"
)

// Os argumentos valem só para a execução: nada é gravado.
func TestRunArguments(t *testing.T) {
	_, screen := screentest.New(t, 80, 24)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cfg := defaults(nil)
	var warnings []string
	env := tool.Env{
		Config: cfg,
		Warn:   func(text string) { warnings = append(warnings, text) },
		SaveConfig: func(config.Values) error {
			t.Error("gravou a config")
			return nil
		},
		OnScreen: func(action func(tcell.Screen)) int {
			action(screen)
			return 143
		},
	}
	if code := Definition().Run(ctx, env, []string{"50", "10"}); code != 143 {
		t.Errorf("código %d", code)
	}
	if cfg.Int(focusKey) != 25 {
		t.Errorf("mudou a config recebida: %v", cfg)
	}
	if code := Definition().Run(ctx, env, []string{"x"}); code != 2 || len(warnings) != 1 {
		t.Errorf("argumento inválido: %d, %v", code, warnings)
	}
}
