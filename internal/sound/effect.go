package sound

import (
	"time"

	soundlib "github.com/hatus/go-libs/sound"
)

// Effect é o nome de um som: o arquivo <Effect>.wav.
type Effect = soundlib.Effect

// AlarmPeriod é o intervalo entre as repetições de um alarme. Cada .wav de alarme
// é mais curto que isto, para uma repetição não tocar por cima da outra.
const AlarmPeriod = 2 * time.Second

// Alarmes disponíveis.
const (
	Bell    = "bell"
	Digital = "digital"
	Kitchen = "kitchen"
	Wood    = "wood"
	Bird    = "bird"
)

// Alarms são os nomes dos alarmes, na ordem em que aparecem para escolha.
func Alarms() []string { return []string{Bell, Digital, Kitchen, Wood, Bird} }

// Alarm é o som do alarme name.
func Alarm(name string) Effect { return Effect("alarm-" + name) }

// FocusPeriod é de quanto em quanto tempo o som de foco recomeça.
const FocusPeriod = 10 * time.Second

// Sons de fundo do foco.
const (
	TickFast = "tick_fast"
	TickSlow = "tick_slow"
	White    = "white"
	Brown    = "brown"
)

// FocusSounds são os nomes dos sons de foco, na ordem em que aparecem.
func FocusSounds() []string { return []string{TickFast, TickSlow, White, Brown} }

// Focus é o som de fundo name.
func Focus(name string) Effect { return Effect("focus-" + name) }

// AlarmEffects são os sons dos alarmes; os de foco vêm de FocusSounds.
func AlarmEffects() []Effect {
	var effects []Effect
	for _, name := range Alarms() {
		effects = append(effects, Alarm(name))
	}
	return effects
}
