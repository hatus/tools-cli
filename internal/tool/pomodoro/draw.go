package pomodoro

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"

	"github.com/hatus/tools-cli/internal/ui"
)

const (
	minCols = 22
	minRows = 8
	// bigRows é a altura a partir da qual cabe o relógio grande e o que o cerca.
	bigRows  = 14
	barFull  = "━"
	barEmpty = "─"
)

// Cores do fundo escuro e de contraste.
const (
	black = 0x000000
	white = 0xffffff
	gray  = 0x8a8a8a
)

// background é o fundo do quadro e o destaque suave sobre ele. Com o diálogo
// aberto vale a cor que está sendo escolhida; rodando, o escuro, se ligado.
func (s *Session) background() (back, soft int32) {
	values := s.config
	switch {
	case s.modal == settingsModal:
		values = s.dialog.Values
	case s.isRunning && values.Bool(darkKey):
		return black, gray
	}
	back = themeColors[values.Text(looks[s.mode].themeKey)]
	return back, lighten(back)
}

// palette são os estilos do quadro, todos sobre o fundo dele.
type palette struct{ text, soft, inverse tcell.Style }

func (s *Session) palette() palette {
	backRGB, softRGB := s.background()
	back, front := color.NewHexColor(backRGB), color.NewHexColor(white)
	base := tcell.StyleDefault.Background(back)
	return palette{
		text:    base.Foreground(front).Bold(true),
		soft:    base.Foreground(color.NewHexColor(softRGB)),
		inverse: tcell.StyleDefault.Background(front).Foreground(back).Bold(true),
	}
}

// clock é o tempo que falta, em MM:SS, arredondado para cima.
func (s *Session) clock() string {
	seconds := int((s.left() + time.Second - 1) / time.Second)
	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}

// Draw redesenha o quadro e o título do terminal.
func (s *Session) Draw() {
	s.updateTitle()
	cols, rows := s.canvas.Size()
	if cols < minCols || rows < minRows {
		ui.TooSmall(s.canvas, minCols, minRows)
		return
	}
	if s.modal == reportModal {
		s.drawReport(cols, rows)
		return
	}
	s.drawClock(cols, rows)
	switch s.modal {
	case confirmModal:
		ui.ConfirmBox(s.canvas, confirmTitles[s.pending.kind], confirmWarning)
	case settingsModal:
		s.drawSettings()
	}
}

func (s *Session) updateTitle() {
	if title := s.clock() + " – " + s.message(); title != s.title {
		s.title = title
		s.setTitle(title)
	}
}

func (s *Session) drawClock(cols, rows int) {
	styles := s.palette()
	s.fill(cols, rows, styles)
	s.drawBar(cols, styles)
	face := []string{s.clock()}
	if big := bigText(s.clock()); rows >= bigRows && utf8.RuneCountInString(big[0]) <= cols {
		face = big
	}
	// abas, relógio, botão, número do ciclo e frase, com um respiro entre eles
	gap := 0
	if rows >= len(face)+8 {
		gap = 1
	}
	y := max((rows-len(face)-4-3*gap)/2, 1)
	s.drawTabs(y, cols, styles)
	y += 1 + gap
	for _, line := range face {
		s.center(y, line, styles.text)
		y++
	}
	y += gap
	button := "  INICIAR  "
	if s.isRunning {
		button = "  PAUSAR  "
	}
	s.center(y, button, styles.inverse)
	y += 1 + gap
	s.center(y, fmt.Sprintf("#%d", s.focusDone+1), styles.soft)
	s.center(y+1, s.message(), styles.text)
	if y+2 < rows {
		s.drawKeys(rows-1, cols, styles)
	}
}

// fill pinta o quadro todo com o fundo atual.
func (s *Session) fill(cols, rows int, styles palette) {
	for y := range rows {
		s.canvas.Text(0, y, strings.Repeat(" ", cols), styles.text)
	}
}

// drawBar é o progresso do ciclo, na primeira linha.
func (s *Session) drawBar(cols int, styles palette) {
	// negativo se a hora recuar entre o Update e o desenho: falta mais que o total
	done := max(int(int64(cols)*int64(s.total-s.left())/int64(s.total)), 0)
	s.canvas.Text(0, 0, strings.Repeat(barFull, done), styles.text)
	s.canvas.Text(done, 0, strings.Repeat(barEmpty, cols-done), styles.soft)
}

func (s *Session) drawTabs(y, cols int, styles palette) {
	modes := []mode{focusMode, shortBreakMode, longBreakMode}
	labels := make([]string, len(modes))
	width := 0
	for i, entry := range modes {
		labels[i] = " " + looks[entry].tab + " "
		width += utf8.RuneCountInString(labels[i])
	}
	if width > cols {
		width = 0
		for i, entry := range modes {
			labels[i] = " " + looks[entry].shortTab + " "
			width += utf8.RuneCountInString(labels[i])
		}
	}
	x := max((cols-width)/2, 0)
	for i, label := range labels {
		style := styles.soft
		if modes[i] == s.mode {
			style = styles.inverse
		}
		s.canvas.Text(x, y, label, style)
		x += utf8.RuneCountInString(label)
	}
}

// Rodapés, do mais completo ao menor.
var (
	runningKeys = []string{
		"espaço pausa · n pula · c config · e relatório · q sai",
		"space · n pula · c · e · q sai",
		"n pula · q sai",
	}
	stoppedKeys = []string{
		"espaço inicia · 1-3 modo · r reinicia · c config · e relatório · q sai",
		"space · 1-3 modo · r · c config · e · q sai",
		"c config · q sai",
	}
)

// drawKeys é o rodapé do estado atual, na versão mais completa que couber.
func (s *Session) drawKeys(y, cols int, styles palette) {
	footers := stoppedKeys
	if s.isRunning {
		footers = runningKeys
	}
	for _, keys := range footers {
		if utf8.RuneCountInString(keys) <= cols {
			s.center(y, keys, styles.soft)
			return
		}
	}
}

// center escreve text no meio da linha y.
func (s *Session) center(y int, text string, style tcell.Style) {
	cols, _ := s.canvas.Size()
	s.canvas.Text(max((cols-utf8.RuneCountInString(text))/2, 0), y, text, style)
}

// drawSettings desenha o diálogo de configurações, ou o aviso se ele não couber.
func (s *Session) drawSettings() {
	if ui.SettingsFits(s.canvas) {
		ui.SettingsBox(s.canvas, &s.dialog.Settings)
		return
	}
	cols, rows := ui.SettingsNeed()
	ui.TooSmall(s.canvas, cols, rows, ui.Hint{Key: "Esc", Label: "volta"})
}
