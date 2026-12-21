// Package pomodoro é o relógio de pomodoro: ciclos de foco, pausa curta e pausa
// longa.
package pomodoro

import "time"

// mode é o tipo do ciclo.
type mode int

const (
	focusMode mode = iota
	shortBreakMode
	longBreakMode
)

// look são as chaves e os textos de um modo.
type look struct {
	id                    string // o nome dele para o comando de on_cycle_end
	durationKey, themeKey string
	tab, shortTab         string
	message               string
}

const (
	focusMessage = "Hora de focar!"
	breakMessage = "Hora da pausa!"
)

var looks = map[mode]look{
	focusMode: {
		id: "focus", durationKey: focusKey, themeKey: focusThemeKey,
		tab: "Pomodoro", shortTab: "Foco", message: focusMessage,
	},
	shortBreakMode: {
		id: "short_break", durationKey: shortBreakKey, themeKey: shortThemeKey,
		tab: "Pausa curta", shortTab: "Curta", message: breakMessage,
	},
	longBreakMode: {
		id: "long_break", durationKey: longBreakKey, themeKey: longThemeKey,
		tab: "Pausa longa", shortTab: "Longa", message: breakMessage,
	},
}

// nextMode é o ciclo que vem depois de ended, com focusDone focos terminados e uma
// pausa longa a cada interval deles.
func nextMode(ended mode, focusDone, interval int) mode {
	switch {
	case ended != focusMode:
		return focusMode
	case focusDone%interval == 0:
		return longBreakMode
	default:
		return shortBreakMode
	}
}

// reminder é o aviso antes do fim: nos últimos step de tempo (every falso) ou a
// cada step. step zero desliga.
type reminder struct {
	step    time.Duration
	isEvery bool
}

// next é o "faltam X" do próximo lembrete de um ciclo de duração total, abaixo de
// left; zero se não há mais. O começo e o fim do ciclo nunca são lembretes.
func (r reminder) next(total, left time.Duration) time.Duration {
	switch {
	case r.step <= 0:
		return 0
	case r.isEvery:
		passed := (total-left)/r.step + 1
		return max(total-passed*r.step, 0)
	case r.step < left:
		return r.step
	default:
		return 0
	}
}
