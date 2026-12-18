// Package canvas desenha na tela do tcell, um caractere por coluna.
package canvas

import "github.com/gdamore/tcell/v3"

// Canvas é uma tela de células. Fora dela, nada é desenhado.
type Canvas struct {
	screen tcell.Screen
}

// New desenha em screen, que o chamador abre e fecha.
func New(screen tcell.Screen) Canvas {
	return Canvas{screen: screen}
}

// Size devolve as colunas e as linhas.
func (c Canvas) Size() (int, int) {
	return c.screen.Size()
}

// Clear apaga o quadro inteiro.
func (c Canvas) Clear() {
	c.screen.Clear()
}

// At devolve o glifo, o estilo e a largura da célula, como o tcell.Screen.
func (c Canvas) At(x, y int) (string, tcell.Style, int) {
	return c.screen.Get(x, y)
}

// Put escreve um glifo de uma coluna.
func (c Canvas) Put(x, y int, glyph string, style tcell.Style) {
	cols, rows := c.screen.Size()
	if x < 0 || y < 0 || x >= cols || y >= rows {
		return
	}
	c.screen.Put(x, y, glyph, style)
}

// Text escreve um caractere por coluna, a partir de x.
func (c Canvas) Text(x, y int, text string, style tcell.Style) {
	for _, char := range text {
		c.Put(x, y, string(char), style)
		x++
	}
}
