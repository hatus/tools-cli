package pomodoro

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/hatus/tools-cli/internal/input"
	"github.com/hatus/tools-cli/internal/snapshot"
)

// TestSnapshots guarda a aparência de cada tela para pegar mudança visual sem intenção.
func TestSnapshots(t *testing.T) {
	snapshot.Env(t)
	scenes := []struct {
		name string
		play func(*rig)
	}{
		{"parado", func(*rig) {}},
		{"rodando", func(r *rig) { r.press(input.PauseToggle); r.pass(time.Minute) }},
		{"confirmar", func(r *rig) { r.press(input.PauseToggle); r.pass(time.Minute); r.press(input.Restart) }},
		{"config", func(r *rig) { r.press(input.Settings) }},
		{"config-erro", func(r *rig) {
			r.saveErr = errors.New("disco cheio")
			r.press(input.Settings, input.Right, input.Enter)
		}},
		{"relatorio", func(r *rig) { report(r, "e") }},
		{"relatorio-mes", func(r *rig) { report(r, "em") }},
	}
	for _, size := range [][2]int{{80, 24}, {40, 14}, {22, 8}, {20, 8}} {
		for _, scene := range scenes {
			name := fmt.Sprintf("%s-%dx%d", scene.name, size[0], size[1])
			t.Run(name, func(t *testing.T) {
				testRig := newSizedRig(t, nil, size[0], size[1])
				scene.play(testRig)
				testRig.Draw()
				testRig.screen.Show()
				snapshot.Assert(t, testRig.term, size[0], size[1], name)
			})
		}
	}
}

// report abre o relatório com um foco terminado na hora do relógio do teste.
func report(r *rig, keys string) {
	r.history.add(entry{End: r.clock, Minutes: 50})
	r.typeKeys(keys)
}
