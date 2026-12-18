package pomodoro

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3/color"

	"github.com/hatus/tools-cli/internal/config"
	"github.com/hatus/tools-cli/internal/input"
)

// frame desenha e devolve o quadro, uma linha da tela por linha.
func (r *rig) frame() string {
	r.Draw()
	cols, rows := r.canvas.Size()
	lines := make([]string, rows)
	for y := range lines {
		var line strings.Builder
		for x := range cols {
			glyph, _, _ := r.canvas.At(x, y)
			line.WriteString(glyph)
		}
		lines[y] = line.String()
	}
	return strings.Join(lines, "\n")
}

func (r *rig) shows(wanted ...string) {
	r.t.Helper()
	frame := r.frame()
	for _, text := range wanted {
		if !strings.Contains(frame, text) {
			r.t.Errorf("não achei %q em\n%s", text, frame)
		}
	}
}

func TestBigClock(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.shows(bigText("25:00")[0], bigText("25:00")[2], "Pomodoro", "Pausa longa", "INICIAR", "#1", focusMessage, "c config")
}

func TestBackgroundFollowsMode(t *testing.T) {
	testRig := newRig(t, nil)
	for _, key := range []string{"1", "2", "3"} {
		testRig.typeKeys(key)
		testRig.Draw()
		for _, cell := range [][2]int{{0, 1}, {79, 23}} {
			_, style, _ := testRig.canvas.At(cell[0], cell[1])
			// o fundo só existe se o estilo de todas as células o levar
			if got, want := style.GetBackground(), color.NewHexColor(themeColors[testRig.config.Text(looks[testRig.mode].themeKey)]); got != want {
				t.Errorf("modo %s, célula %v: fundo %v, esperava %v", key, cell, got, want)
			}
		}
	}
}

func TestSmallScreens(t *testing.T) {
	for _, tc := range []struct {
		cols, rows int
		wanted     []string
	}{
		{80, 24, []string{bigText("25:00")[0]}},
		{40, 14, []string{bigText("25:00")[0], "Pausa curta"}},
		{34, 12, []string{"25:00", "Curta", "INICIAR", "#1"}},
		{22, 8, []string{"25:00", "Foco", "Longa", "INICIAR"}},
		{20, 8, []string{"Terminal pequeno", "Precisa 22x8"}},
	} {
		newSizedRig(t, nil, tc.cols, tc.rows).shows(tc.wanted...)
	}
}

func TestRunningClockAndTitle(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.press(input.PauseToggle)
	testRig.pass(90 * time.Second)
	testRig.shows(bigText("23:30")[0], "PAUSAR", "━")
	testRig.shows()
	if len(testRig.titles) != 1 || testRig.titles[0] != "23:30 – "+focusMessage {
		t.Errorf("títulos %v", testRig.titles)
	}
}

func TestBoxes(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.press(input.PauseToggle)
	testRig.typeKeys("n")
	testRig.shows("Pular o ciclo?", "Enter", "Sim")
	testRig.press(input.Esc, input.Settings)
	testRig.shows("Configurações", "Foco (min)", "Alarme", "bell")
}

func (r *rig) expectBackground(rgb int32) {
	r.t.Helper()
	r.Draw()
	_, style, _ := r.canvas.At(0, 1)
	if got, want := style.GetBackground(), color.NewHexColor(rgb); got != want {
		r.t.Errorf("fundo %v, esperava %v", got, want)
	}
}

func TestDarkWhileRunning(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.expectBackground(themeColors[red])
	testRig.press(input.PauseToggle)
	testRig.expectBackground(black)
	testRig.press(input.PauseToggle)
	testRig.expectBackground(themeColors[red])

	light := newRig(t, config.Values{darkKey: false})
	light.press(input.PauseToggle)
	light.expectBackground(themeColors[red])
}

func TestChosenThemeAndPreview(t *testing.T) {
	testRig := newRig(t, config.Values{focusThemeKey: purple})
	testRig.expectBackground(themeColors[purple])
	testRig.press(input.PauseToggle, input.Settings)
	for testRig.dialog.Selected().Key != focusThemeKey {
		testRig.press(input.Down)
	}
	testRig.press(input.Right)
	testRig.expectBackground(themeColors[pink]) // a prévia vale mesmo rodando
	testRig.press(input.Esc)
	testRig.expectBackground(black)
}

func TestFooterFollowsState(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.shows("espaço inicia", "1-3 modo", "r reinicia", "e relatório")
	testRig.press(input.PauseToggle)
	frame := testRig.frame()
	if !strings.Contains(frame, "n pula") || strings.Contains(frame, "r reinicia") {
		t.Errorf("rodapé rodando:\n%s", frame)
	}
}

// A hora do sistema pode ser acertada para trás entre o Update e o desenho.
func TestBarAfterTheClockGoesBack(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.press(input.PauseToggle)
	testRig.clock = testRig.clock.Add(-time.Minute)
	bar, _, _ := strings.Cut(testRig.frame(), "\n")
	if strings.Contains(bar, barFull) || !strings.Contains(bar, barEmpty) {
		t.Errorf("barra %q", bar)
	}
}

// Cada linha do diálogo produz um valor do tipo da chave.
func TestSettingsRowsKeepTheKeyType(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.press(input.Settings)
	for range testRig.dialog.Rows {
		testRig.press(input.Right)
		key := testRig.dialog.Selected().Key
		value, want := testRig.dialog.Values[key], schemaField(key)
		isValid := false
		switch typed := value.(type) {
		case int:
			isValid = want.Kind == config.Int
		case bool:
			isValid = want.Kind == config.Bool
		case string:
			isValid = want.Kind == config.String && want.Match.MatchString(typed)
		}
		if !isValid {
			t.Errorf("%s: valor %v", key, value)
		}
		testRig.press(input.Down)
	}
}
