package canvas

import (
	"testing"

	"github.com/gdamore/tcell/v3"

	"github.com/hatus/tools-cli/internal/screentest"
)

func TestOutsideIsIgnored(t *testing.T) {
	_, screen := screentest.New(t, 4, 2)
	target := New(screen)
	target.Text(3, 1, "xyz", tcell.StyleDefault)
	target.Put(-1, 0, "n", tcell.StyleDefault)
	target.Put(4, 0, "n", tcell.StyleDefault)
	target.Put(0, 2, "n", tcell.StyleDefault)
	if glyph, _, _ := target.At(3, 1); glyph != "x" {
		t.Errorf("texto na borda = %q, quero x", glyph)
	}
}

// a cor de uma célula não vaza para quem desenha por cima com o estilo padrão
func TestDefaultStyleDoesNotInheritColor(t *testing.T) {
	_, screen := screentest.New(t, 4, 1)
	target := New(screen)
	red := tcell.StyleDefault.Foreground(tcell.PaletteColor(1)).Background(tcell.PaletteColor(4))
	target.Put(0, 0, "a", red)
	target.Put(0, 0, "b", tcell.StyleDefault)
	if _, style, _ := target.At(0, 0); style != tcell.StyleDefault {
		t.Errorf("estilo herdado: %v", style)
	}
}
