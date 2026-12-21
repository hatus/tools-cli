package main

import (
	"context"

	"github.com/gdamore/tcell/v3"

	"github.com/hatus/tools-cli/internal/canvas"
	"github.com/hatus/tools-cli/internal/config"
	"github.com/hatus/tools-cli/internal/input"
	"github.com/hatus/tools-cli/internal/sound"
	"github.com/hatus/tools-cli/internal/tool"
	"github.com/hatus/tools-cli/internal/ui"
	"github.com/hatus/tools-cli/internal/xdg"
)

// runTool monta o Env da ferramenta, executa e escreve os avisos que sobraram.
func (a *app) runTool(selected tool.Tool, args []string) int {
	cfg, warnings := config.Load(config.Dir(), selected.Name, selected.Schema)
	a.warnings = append(a.warnings, warnings...)
	defer a.flushWarnings()
	return selected.Run(a.ctx, tool.Env{
		Stdin: a.stdin, Stdout: a, Stderr: a.stderr,
		Config: cfg, Warn: a.warn, SoundDir: sound.Dir(), OnScreen: a.onScreen,
		DataDir: xdg.DataDir(),
		SaveConfig: func(changes config.Values) error {
			return config.Save(config.Dir(), selected.Name, selected.Schema, changes)
		},
	}, args)
}

// menu é o `tools` sem argumentos: escolhe uma ferramenta, executa, e volta ao
// menu. A tela do menu fecha antes: a ferramenta pode nem usar tela.
func (a *app) menu() int {
	if len(a.tools) == 0 {
		return a.fail(1, "nenhuma ferramenta encontrada")
	}
	items := make([]ui.Item, len(a.tools))
	for i, entry := range a.tools {
		items[i] = ui.Item{Label: entry.Name, Detail: entry.Description}
	}
	selected := 0
	for {
		var isChosen bool
		code := a.onScreen(func(screen tcell.Screen) {
			selected, isChosen = choose(a.ctx, screen, items, selected)
		})
		if code != 0 || !isChosen {
			return code
		}
		if code := a.runTool(a.tools[selected], nil); code != 0 {
			return code
		}
	}
}

// onScreen abre o terminal em tela cheia, roda action, e só então fecha a tela e
// escreve os avisos: com a tela aberta eles se perderiam. Fecha também se action
// entrar em pânico. Devolve o código de saída.
func (a *app) onScreen(action func(screen tcell.Screen)) int {
	if !a.isTTY() {
		return a.fail(1, "precisa de um terminal (tty)")
	}
	a.watchSignals()
	screen, err := a.openScreen()
	if err != nil {
		return a.fail(1, "não foi possível abrir o terminal: %v", err)
	}
	defer func() {
		screen.Fini()
		a.flushWarnings()
	}()
	action(screen)
	if a.ctx.Err() != nil {
		return a.signalCode()
	}
	return 0
}

func (a *app) warn(text string) { a.warnings = append(a.warnings, text) }

func (a *app) flushWarnings() {
	for _, text := range a.warnings {
		a.say("%s", text)
	}
	a.warnings = nil
}

// choose mostra o menu e devolve o item escolhido; false se a pessoa desistiu
// (q, Ctrl+C, Esc), o terminal sumiu ou ctx foi cancelado.
func choose(ctx context.Context, screen tcell.Screen, items []ui.Item, selected int) (int, bool) {
	target := canvas.New(screen)
	for {
		target.Clear()
		ui.Menu(target, "tools", items, selected)
		screen.Show()
		select {
		case <-ctx.Done():
			return selected, false
		case event := <-screen.EventQ():
			if _, ok := event.(*tcell.EventResize); ok {
				screen.Sync()
				continue
			}
			translated, ok := input.Translate(event)
			if !ok {
				continue
			}
			var choice ui.Choice
			selected, choice = ui.MenuKey(translated, selected, len(items))
			switch choice {
			case ui.Chosen:
				return selected, true
			case ui.Cancelled:
				return selected, false
			}
		}
	}
}
