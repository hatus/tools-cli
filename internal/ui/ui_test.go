package ui

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/hatus/tools-cli/internal/canvas"
	"github.com/hatus/tools-cli/internal/input"
	"github.com/hatus/tools-cli/internal/screentest"
)

func newCanvas(t *testing.T, cols, rows int) canvas.Canvas {
	t.Helper()
	_, screen := screentest.New(t, cols, rows)
	return canvas.New(screen)
}

// text é o quadro desenhado, uma linha da tela por linha.
func text(target canvas.Canvas) string {
	cols, rows := target.Size()
	lines := make([]string, rows)
	for y := range lines {
		var b strings.Builder
		for x := range cols {
			glyph, _, _ := target.At(x, y)
			b.WriteString(glyph)
		}
		lines[y] = b.String()
	}
	return strings.Join(lines, "\n")
}

func match(t *testing.T, target canvas.Canvas, pattern, what string) {
	t.Helper()
	if got := text(target); !regexp.MustCompile(pattern).MatchString(got) {
		t.Errorf("%s: %q não está em\n%s", what, pattern, got)
	}
}

func noEllipsis(t *testing.T, target canvas.Canvas, what string) {
	t.Helper()
	if got := text(target); strings.Contains(got, "…") {
		t.Errorf("%s: texto cortado\n%s", what, got)
	}
}

func TestSmall(t *testing.T) {
	target := newCanvas(t, 40, 12)
	TooSmall(target, 60, 20)
	match(t, target, `Terminal pequeno`, "aviso")
	match(t, target, `Precisa 60x20`, "tamanho necessário")
	match(t, target, `Atual 40x12`, "tamanho atual")
	match(t, target, `q sair`, "saída")
}

func TestConfirmBox(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {22, 12}} {
		target := newCanvas(t, size[0], size[1])
		ConfirmBox(target, "Pular?", "O ciclo atual será descartado.")
		match(t, target, `Pular\?`, "título")
		match(t, target, `Enter +Sim`, "confirma")
		match(t, target, `Esc +Não`, "volta")
		noEllipsis(t, target, "aviso")
	}
}

func TestTinyScreensDoNotPanic(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {2, 2}, {5, 1}, {1, 5}, {3, 3}} {
		target := newCanvas(t, size[0], size[1])
		ConfirmBox(target, "Sair?", "aviso")
		TooSmall(target, 22, 12)
		Menu(target, "tools", []Item{{"relogio", "cronômetro"}}, 0)
	}
}

func TestMenu(t *testing.T) {
	target := newCanvas(t, 60, 12)
	Menu(target, "tools", []Item{{"relogio", "cronômetro"}, {"outro", ""}}, 1)
	match(t, target, `tools[\s\S]*relogio +cronômetro[\s\S]*outro[\s\S]*↑↓ escolhe +Enter/→ abre +1-9 direto +q/Esc sai`, "itens")

	selected := 0
	cols, rows := target.Size()
	for y := range rows {
		for x := range cols {
			if _, style, _ := target.At(x, y); style == Selected {
				selected++
			}
		}
	}
	// " %-12s %s " com o detalhe mais longo: a faixa cobre a linha inteira
	if want := utf8.RuneCountInString(" relogio      cronômetro "); selected != want {
		t.Errorf("faixa do selecionado com %d colunas, quero %d", selected, want)
	}
}

func TestMenuKey(t *testing.T) {
	for _, tc := range []struct {
		name     string
		ev       input.Event
		selected int
		want     int
		choice   Choice
	}{
		{"cima dá a volta", input.Event{Kind: input.Up}, 0, 2, Choosing},
		{"baixo dá a volta", input.Event{Kind: input.Down}, 2, 0, Choosing},
		{"enter", input.Event{Kind: input.Enter}, 1, 1, Chosen},
		{"direita", input.Event{Kind: input.Right}, 1, 1, Chosen},
		{"dígito", input.Event{Kind: input.Char, Rune: '3'}, 0, 2, Chosen},
		{"dígito sem item", input.Event{Kind: input.Char, Rune: '4'}, 1, 1, Choosing},
		{"zero", input.Event{Kind: input.Char, Rune: '0'}, 1, 1, Choosing},
		{"q", input.Event{Kind: input.Quit}, 1, 1, Cancelled},
		{"ctrl+c", input.Event{Kind: input.Interrupt}, 1, 1, Cancelled},
		{"esc", input.Event{Kind: input.Esc}, 1, 1, Cancelled},
		{"eof", input.Event{Kind: input.EOF}, 1, 1, Cancelled},
		{"outro", input.Event{Kind: input.Restart}, 1, 1, Choosing},
	} {
		got, choice := MenuKey(tc.ev, tc.selected, 3)
		if got != tc.want || choice != tc.choice {
			t.Errorf("%s: %d e %d, quero %d e %d", tc.name, got, choice, tc.want, tc.choice)
		}
	}
}
