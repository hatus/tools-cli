package pomodoro

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hatus/tools-cli/internal/config"
	"github.com/hatus/tools-cli/internal/input"
	"github.com/hatus/tools-cli/internal/tool"
)

// um fuso fixo a oeste: o CI roda em UTC
var zone = time.FixedZone("teste", -3*60*60)

func on(month time.Month, date, hour int) entry {
	return entry{End: time.Date(2027, month, date, hour, 0, 0, 0, zone), Minutes: 25}
}

func TestSummarize(t *testing.T) {
	// 2027-01-03 é domingo; 23h neste fuso já é o dia seguinte em UTC
	entries := []entry{on(1, 1, 9), on(1, 3, 23), on(1, 4, 9), on(1, 4, 10), on(2, 1, 9)}
	now := time.Date(2027, 1, 5, 8, 0, 0, 0, zone)
	for _, tc := range []struct {
		name        string
		opts        reportOptions
		first       string
		days, count int
	}{
		{"semana começando segunda", reportOptions{weekStart: time.Monday}, "2027-01-04", 7, 2},
		{"semana começando domingo", reportOptions{weekStart: time.Sunday}, "2027-01-03", 7, 3},
		{"semana anterior", reportOptions{weekStart: time.Monday, offset: -1}, "2026-12-28", 7, 2},
		{"mês", reportOptions{span: monthPeriod}, "2027-01-01", 31, 4},
		{"mês seguinte", reportOptions{span: monthPeriod, offset: 1}, "2027-02-01", 28, 1},
	} {
		tc.opts.now = now
		got := summarize(entries, tc.opts)
		count := 0
		for _, entry := range got.days {
			count += entry.count
		}
		if first := got.days[0].date.Format(time.DateOnly); first != tc.first || len(got.days) != tc.days || count != tc.count {
			t.Errorf("%s: desde %s, %d dias, %d focos", tc.name, first, len(got.days), count)
		}
		// hoje ainda sem foco: a sequência vale até ontem (dias 3 e 4)
		if got.streak != 2 || got.totalDays != 4 || got.totalMinutes != 125 || got.today.count != 0 {
			t.Errorf("%s: totais %+v", tc.name, got)
		}
	}
}

func TestHours(t *testing.T) {
	for minutes, want := range map[int]string{0: "0min", 59: "59min", 60: "1h00", 185: "3h05"} {
		if got := hours(minutes); got != want {
			t.Errorf("hours(%d) = %s", minutes, got)
		}
	}
}

func TestHistoryFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "novo")
	var warnings []string
	warn := func(text string) { warnings = append(warnings, text) }
	loadHistory(dir, warn).add(on(1, 4, 9))
	path := filepath.Join(dir, historyFile)
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = file.WriteString("lixo\n{}\n")
	_ = file.Close()
	loaded := loadHistory(dir, warn)
	if len(loaded.entries) != 1 || !loaded.entries[0].End.Equal(on(1, 4, 9).End) || len(warnings) != 1 {
		t.Errorf("lido %v, avisos %v", loaded.entries, warnings)
	}
}

// Uma linha cortada (disco cheio, edição à mão) não leva junto o foco seguinte.
func TestHistoryAfterACutLine(t *testing.T) {
	dir := t.TempDir()
	cut := `{"end":"2027-01-04T09:00:00-03:00","minutes":25}`
	if err := os.WriteFile(filepath.Join(dir, historyFile), []byte(cut), 0o600); err != nil {
		t.Fatal(err)
	}
	warn := func(text string) { t.Errorf("aviso inesperado: %s", text) }
	loadHistory(dir, warn).add(on(1, 4, 10))
	if got := loadHistory(dir, warn).entries; len(got) != 2 {
		t.Errorf("lido %v", got)
	}
}

func TestHistoryWriteFailureWarnsOnce(t *testing.T) {
	blocked := filepath.Join(t.TempDir(), "arquivo")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var warnings []string
	loaded := &history{path: filepath.Join(blocked, historyFile), warn: func(text string) { warnings = append(warnings, text) }}
	loaded.add(on(1, 4, 9))
	loaded.add(on(1, 4, 10))
	if len(warnings) != 1 || len(loaded.entries) != 2 {
		t.Errorf("avisos %v", warnings)
	}
}

// Só o foco que chega a zero entra no histórico, com a hora do prazo.
func TestOnlyCompletedFocusIsRecorded(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.typeKeys("n") // pula o foco
	testRig.typeKeys("n") // e a pausa
	testRig.press(input.PauseToggle)
	testRig.press(input.Restart, input.Enter)
	testRig.press(input.PauseToggle)
	deadline := testRig.clock.Add(25 * time.Minute)
	testRig.pass(9 * time.Hour)
	testRig.press(input.PauseToggle)
	testRig.pass(5 * time.Minute) // a pausa não conta
	entries := testRig.history.entries
	if len(entries) != 1 || entries[0].Minutes != 25 || !entries[0].End.Equal(deadline) {
		t.Errorf("histórico %v", entries)
	}
}

func TestReportCommand(t *testing.T) {
	dir := t.TempDir()
	loadHistory(dir, nil).add(on(1, 4, 9))
	var out bytes.Buffer
	var warnings []string
	env := tool.Env{
		Config: defaults(nil), DataDir: dir, Stdout: &out,
		Warn: func(text string) { warnings = append(warnings, text) },
	}
	now := time.Date(2027, 1, 5, 8, 0, 0, 0, zone)
	if code := runReport(env, nil, now); code != 0 {
		t.Fatalf("código %d", code)
	}
	for _, want := range []string{"horas focadas: 25min\n", "hoje: 0 focos, 0min\n", "sequência: 1\n", "2027-01-04\t1\t25\n2027-01-05\t0\t0\n"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("não achei %q em %q", want, out.String())
		}
	}
	for _, args := range [][]string{{"year"}, {"week", "x"}} {
		if code := runReport(env, args, now); code != 2 {
			t.Errorf("%v: código %d", args, code)
		}
	}
	if !slices.Equal(warnings, []string{usage, usage}) {
		t.Errorf("avisos %v", warnings)
	}
}

func TestReportView(t *testing.T) {
	testRig := newRig(t, config.Values{weekStartKey: mondayStart})
	testRig.history.add(entry{End: testRig.clock, Minutes: 50}) // sexta, 2027-01-01
	testRig.press(input.PauseToggle)
	testRig.typeKeys("e")
	testRig.shows("Relatório", "horas focadas: 50min", "Semana 28/12 a 03/01", "maior dia: 50min", "seg", "sex", "█")
	testRig.press(input.Left)
	testRig.shows("Semana 21/12 a 27/12", "sem focos no período")
	testRig.press(input.Right, input.Right) // não passa do período atual
	testRig.typeKeys("m")
	testRig.shows("Mês 01/2027")
	testRig.pass(25 * time.Minute) // o relógio anda por baixo
	if testRig.mode != shortBreakMode || testRig.modal != reportModal {
		t.Errorf("modo %d, modal %d", testRig.mode, testRig.modal)
	}
	if testRig.press(input.Quit) || testRig.modal != noModal {
		t.Error("q deveria só fechar o relatório")
	}
}
