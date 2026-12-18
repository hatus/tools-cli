package pomodoro

import (
	"fmt"
	"time"
)

// period é o intervalo que o relatório detalha dia a dia.
type period int

const (
	weekPeriod period = iota
	monthPeriod
)

const daysPerWeek = 7

// day são os focos de um dia do calendário.
type day struct {
	date           time.Time // meia-noite UTC do dia, só para contar e nomear
	count, minutes int
}

// summary é o relatório: os totais de sempre e os dias de um período.
type summary struct {
	totalMinutes, totalDays, streak int
	today                           day
	days                            []day
}

// reportOptions diz o que resumir. O fuso é o de now.
type reportOptions struct {
	now       time.Time
	span      period
	offset    int // 0 é o período atual, -1 o anterior
	weekStart time.Weekday
}

// civil é o dia do calendário de moment no fuso dado. Em UTC, andar dias não
// tropeça no horário de verão.
func civil(moment time.Time, zone *time.Location) time.Time {
	year, month, date := moment.In(zone).Date()
	return time.Date(year, month, date, 0, 0, 0, 0, time.UTC)
}

func summarize(entries []entry, opts reportOptions) summary {
	var result summary
	byDay := map[time.Time]day{}
	for _, done := range entries {
		date := civil(done.End, opts.now.Location())
		total := byDay[date]
		byDay[date] = day{date: date, count: total.count + 1, minutes: total.minutes + done.Minutes}
		result.totalMinutes += done.Minutes
	}
	today := civil(opts.now, opts.now.Location())
	result.totalDays = len(byDay)
	result.streak = streak(byDay, today)
	result.today = byDay[today]
	result.today.date = today
	first, end := bounds(today, opts)
	for date := first; date.Before(end); date = date.AddDate(0, 0, 1) {
		total := byDay[date]
		total.date = date
		result.days = append(result.days, total)
	}
	return result
}

// streak são os dias seguidos com foco até hoje; sem foco hoje ainda, até ontem.
func streak(byDay map[time.Time]day, today time.Time) (length int) {
	date := today
	if byDay[date].count == 0 {
		date = date.AddDate(0, 0, -1)
	}
	for byDay[date].count > 0 {
		length++
		date = date.AddDate(0, 0, -1)
	}
	return length
}

// bounds são o primeiro dia do período e o primeiro depois dele.
func bounds(today time.Time, opts reportOptions) (first, end time.Time) {
	if opts.span == monthPeriod {
		first = time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, opts.offset, 0)
		return first, first.AddDate(0, 1, 0)
	}
	since := (int(today.Weekday()) - int(opts.weekStart) + daysPerWeek) % daysPerWeek
	first = today.AddDate(0, 0, opts.offset*daysPerWeek-since)
	return first, first.AddDate(0, 0, daysPerWeek)
}

// hours escreve minutos como 45min ou 3h05.
func hours(minutes int) string {
	if minutes < 60 {
		return fmt.Sprintf("%dmin", minutes)
	}
	return fmt.Sprintf("%dh%02d", minutes/60, minutes%60)
}
