// Package ui são as peças de tela comuns às ferramentas: caixas centralizadas,
// confirmação, diálogo de configurações, aviso de terminal pequeno e o menu.
//
// Todo texto é de uma coluna por caractere (sem emoji nem CJK).
package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gdamore/tcell/v3"

	"github.com/hatus/tools-cli/internal/canvas"
	"github.com/hatus/tools-cli/internal/input"
)

// Estilos comuns às ferramentas.
var (
	Border   = tcell.StyleDefault.Foreground(tcell.PaletteColor(245))
	Title    = tcell.StyleDefault.Foreground(tcell.PaletteColor(220)).Bold(true)
	Dim      = tcell.StyleDefault.Foreground(tcell.PaletteColor(244))
	Selected = tcell.StyleDefault.Foreground(tcell.PaletteColor(0)).Background(tcell.PaletteColor(114)).Bold(true)

	alert = tcell.StyleDefault.Foreground(tcell.PaletteColor(167)).Bold(true)
)

// Frame desenha uma moldura de cantos arredondados.
func Frame(canvas canvas.Canvas, x, y, width, height int) {
	edge := strings.Repeat("─", max(width-2, 0))
	canvas.Text(x, y, "╭"+edge+"╮", Border)
	canvas.Text(x, y+height-1, "╰"+edge+"╯", Border)
	for row := y + 1; row < y+height-1; row++ {
		canvas.Put(x, row, "│", Border)
		canvas.Put(x+width-1, row, "│", Border)
	}
}

// ConfirmBox pergunta antes de uma ação que descarta o ciclo em andamento.
func ConfirmBox(canvas canvas.Canvas, title, warning string) {
	dialog{title: title, titleStyle: Title, sections: [][]row{
		{say(warning)}, {action("Enter", "Sim"), action("Esc", "Não")},
	}}.draw(canvas)
}

// TooSmall troca a tela toda pelo aviso de terminal pequeno; extra são os atalhos
// que valem ali além do q.
func TooSmall(canvas canvas.Canvas, needCols, needRows int, extra ...Hint) {
	canvas.Clear()
	cols, rows := canvas.Size()
	texts := []string{
		"Terminal pequeno",
		fmt.Sprintf("Precisa %dx%d", needCols, needRows),
		fmt.Sprintf("Atual %dx%d", cols, rows),
	}
	for i, text := range texts[:max(min(len(texts), rows-1), 0)] {
		style := Dim
		if i == 0 {
			style = Title
		}
		text = clip(text, cols)
		canvas.Text((cols-utf8.RuneCountInString(text))/2, i, text, style)
	}
	Hints(canvas, 0, rows-1, cols, append([]Hint{{Key: "q", Label: "sair"}}, extra...))
}

// clip corta o texto para caber em width colunas.
func clip(text string, width int) string {
	if runes := []rune(text); len(runes) > width {
		return string(runes[:max(width, 0)])
	}
	return text
}

// Item é uma opção do menu.
type Item struct {
	Label, Detail string
}

// Atalhos do menu: os inteiros e os de tela estreita.
var (
	menuKeys      = []Hint{{Key: "↑↓", Label: "escolhe"}, {Key: "Enter/→", Label: "abre"}, {Key: "1-9", Label: "direto"}, {Key: "q/Esc", Label: "sai"}}
	menuShortKeys = []Hint{{Key: "Enter", Label: "ok"}, {Key: "q/Esc", Label: "sai"}}
)

// Menu desenha a lista centralizada, com o item selected em destaque.
func Menu(canvas canvas.Canvas, title string, items []Item, selected int) {
	cols, rows := canvas.Size()
	texts, longest := menuTexts(items)
	padding := 0
	if cols >= 30 {
		padding = 2
	}
	width := min(max(longest, HintsWidth(menuKeys, cols))+2+2*padding, cols)
	margin := 1
	if len(items)+5 > rows { // lista, linha em branco, atalhos e moldura
		margin = 0
	}
	x, y, width, height := openPanel(canvas, width, len(items)+3+3*margin, title, Title)
	left, inner := x+1+padding, max(width-2-2*padding, 1)
	line := y + 1 + margin
	for i, text := range texts {
		if line >= y+height-1 {
			return
		}
		style := tcell.StyleDefault
		if i == selected {
			style = Selected
		}
		// largura igual em todas as linhas: a faixa do selecionado fica inteira
		text = clipEllipsis(text, min(longest, inner))
		text += strings.Repeat(" ", max(min(longest, inner)-utf8.RuneCountInString(text), 0))
		canvas.Text(left+(inner-utf8.RuneCountInString(text))/2, line, text, style)
		line++
	}
	line += margin
	if line < y+height-1 {
		menuHints(canvas, left, line, inner)
	}
}

// menuTexts são as linhas do menu e a largura da maior.
func menuTexts(items []Item) (texts []string, longest int) {
	texts = make([]string, len(items))
	for i, item := range items {
		texts[i] = fmt.Sprintf(" %-12s %s ", item.Label, item.Detail)
		longest = max(longest, utf8.RuneCountInString(texts[i]))
	}
	return texts, longest
}

// menuHints centraliza os atalhos do menu nas inner colunas a partir de left.
func menuHints(canvas canvas.Canvas, left, line, inner int) {
	keys := menuKeys
	if HintsWidth(keys, inner) > inner {
		keys = menuShortKeys
	}
	Hints(canvas, left+max(inner-HintsWidth(keys, inner), 0)/2, line, inner, keys)
}

// Choice é o efeito de um evento sobre o menu.
type Choice int

// Efeitos.
const (
	Choosing Choice = iota
	Chosen
	Cancelled
)

// MenuKey aplica um evento a um menu de count itens e devolve o item
// selecionado depois dele. As setas dão a volta, e os dígitos escolhem direto.
func MenuKey(event input.Event, selected, count int) (int, Choice) {
	switch event.Kind {
	case input.Quit, input.Interrupt, input.Esc, input.EOF:
		return selected, Cancelled
	case input.Enter, input.Right:
		return selected, Chosen
	case input.Up:
		return (selected + count - 1) % count, Choosing
	case input.Down:
		return (selected + 1) % count, Choosing
	case input.Char:
		if digit := int(event.Rune - '0'); digit >= 1 && digit <= min(count, 9) {
			return digit - 1, Chosen
		}
	}
	return selected, Choosing
}
