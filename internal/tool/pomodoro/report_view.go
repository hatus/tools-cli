package pomodoro

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/hatus/tools-cli/internal/input"
	"github.com/hatus/tools-cli/internal/ui"
)

const (
	reportCols = 32 // cabe um mês, uma coluna por dia
	reportRows = 12
	// chartRows é a altura máxima das barras.
	chartRows = 10
)

// eighths são as barras de 1/8 a 8/8 de uma célula.
var eighths = []string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}

var weekdayNames = []string{"dom", "seg", "ter", "qua", "qui", "sex", "sáb"}

// reportState é o que a visão do relatório está mostrando.
type reportState struct {
	span   period
	offset int
}

func (s *Session) openReport() {
	s.report = reportState{}
	s.modal = reportModal
}

// reportEvent trata uma tecla com o relatório aberto.
func (s *Session) reportEvent(event input.Event) {
	switch {
	case event.Kind == input.Esc || event.Kind == input.Quit:
		s.closeModal()
	case event.Kind == input.Left:
		s.report.offset--
	case event.Kind == input.Right:
		s.report.offset = min(s.report.offset+1, 0)
	case event.Kind == input.Char && (event.Rune == 'e' || event.Rune == 'E'):
		s.closeModal()
	case event.Kind == input.Char && (event.Rune == 'm' || event.Rune == 'M'):
		s.report = reportState{span: weekPeriod + monthPeriod - s.report.span}
	}
}

// drawReport desenha os totais e o gráfico do período sobre o fundo do modo.
func (s *Session) drawReport(cols, rows int) {
	if cols < reportCols || rows < reportRows {
		ui.TooSmall(s.canvas, reportCols, reportRows, ui.Hint{Key: "Esc", Label: "volta"})
		return
	}
	styles := s.palette()
	s.fill(cols, rows, styles)
	result := summarize(s.history.entries, reportOptions{
		now: s.now(), span: s.report.span, offset: s.report.offset, weekStart: weekStart(s.config),
	})
	s.center(0, "Relatório", styles.inverse)
	s.center(1, "horas focadas: "+hours(result.totalMinutes), styles.text)
	s.center(2, fmt.Sprintf("dias com foco: %d · sequência: %d", result.totalDays, result.streak), styles.text)
	s.center(3, "hoje: "+focuses(result.today.count)+" · "+hours(result.today.minutes), styles.text)
	s.center(5, s.periodTitle(result.days), styles.inverse)
	s.drawChart(result.days, cols, min(rows-9, chartRows), styles)
	s.center(rows-1, "←→ período · m semana/mês · Esc volta", styles.soft)
}

func (s *Session) periodTitle(days []day) string {
	first, last := days[0].date, days[len(days)-1].date
	if s.report.span == monthPeriod {
		return " Mês " + first.Format("01/2006") + " "
	}
	return " Semana " + first.Format("02/01") + " a " + last.Format("02/01") + " "
}

// drawChart desenha uma barra por dia, da linha 7 para baixo, com os nomes dos
// dias na linha de baixo e o maior valor na de cima.
func (s *Session) drawChart(days []day, cols, height int, styles palette) {
	most := 0
	for _, entry := range days {
		most = max(most, entry.minutes)
	}
	const top = 7
	if most == 0 {
		s.center(top+height/2, "sem focos no período", styles.soft)
		return
	}
	s.center(top-1, "maior dia: "+hours(most), styles.soft)
	// largura de cada dia: a semana tem folga para o nome, o mês vai apertado
	width := min(cols/len(days), 5)
	left := (cols - width*len(days)) / 2
	for i, entry := range days {
		x := left + i*width
		level := (entry.minutes*height*len(eighths) + most - 1) / most
		for row := range height {
			filled := min(level-row*len(eighths), len(eighths))
			if filled > 0 {
				glyph := strings.Repeat(eighths[filled-1], max(width-1, 1))
				s.canvas.Text(x, top+height-1-row, glyph, styles.text)
			}
		}
		s.drawDayLabel(x, top+height, width, entry, styles)
	}
}

// drawDayLabel nomeia o dia: o da semana quando cabe, senão o número de 5 em 5.
func (s *Session) drawDayLabel(x, y, width int, entry day, styles palette) {
	label := weekdayNames[entry.date.Weekday()]
	if s.report.span == monthPeriod {
		number := entry.date.Day()
		if number != 1 && number%5 != 0 {
			return
		}
		label = strconv.Itoa(number)
	}
	if s.report.span == weekPeriod && utf8.RuneCountInString(label) > width {
		label = string([]rune(label)[:width])
	}
	s.canvas.Text(x, y, label, styles.soft)
}
