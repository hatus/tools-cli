package pomodoro

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/hatus/tools-cli/internal/config"
	"github.com/hatus/tools-cli/internal/tool"
)

// reportCommand é a palavra que pede o relatório na linha de comando.
const reportCommand = "report"

// Períodos aceitos por `tools pomodoro report`.
var periodNames = map[string]period{"week": weekPeriod, "month": monthPeriod}

func weekStart(cfg config.Values) time.Weekday {
	if cfg.Text(weekStartKey) == sundayStart {
		return time.Sunday
	}
	return time.Monday
}

// runReport é o `tools pomodoro report [week|month]`: imprime o resumo e um dia
// por linha (data, focos e minutos, separados por TAB), sem abrir a tela.
func runReport(env tool.Env, args []string, now time.Time) int {
	span, ok := weekPeriod, len(args) == 0
	if len(args) == 1 {
		span, ok = periodNames[args[0]]
	}
	if !ok {
		env.Warn(usage)
		return 2
	}
	loaded := loadHistory(env.DataDir, env.Warn)
	result := summarize(loaded.entries, reportOptions{now: now, span: span, weekStart: weekStart(env.Config)})
	writeReport(env.Stdout, result)
	return 0
}

func focuses(count int) string {
	if count == 1 {
		return "1 foco"
	}
	return fmt.Sprintf("%d focos", count)
}

// writeReport escreve o relatório; o erro de escrita quem vê é o dispatcher.
func writeReport(out io.Writer, result summary) {
	var text strings.Builder
	fmt.Fprintf(&text, "horas focadas: %s\n", hours(result.totalMinutes))
	fmt.Fprintf(&text, "dias com foco: %d\n", result.totalDays)
	fmt.Fprintf(&text, "sequência: %d\n", result.streak)
	fmt.Fprintf(&text, "hoje: %s, %s\n\n", focuses(result.today.count), hours(result.today.minutes))
	for _, entry := range result.days {
		fmt.Fprintf(&text, "%s\t%d\t%d\n", entry.date.Format(time.DateOnly), entry.count, entry.minutes)
	}
	_, _ = io.WriteString(out, text.String())
}
