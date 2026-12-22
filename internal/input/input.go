// Package input são os eventos das ferramentas: os do cli-kit, com as teclas
// padrão dele.
package input

import (
	"github.com/gdamore/tcell/v3"
	kit "github.com/hatus/cli-kit/input"
)

// Kind é o que a pessoa fez.
type Kind = kit.Kind

// Event é um evento traduzido.
type Event = kit.Event

// Eventos.
const (
	Up          = kit.Up
	Down        = kit.Down
	Left        = kit.Left
	Right       = kit.Right
	PauseToggle = kit.PauseToggle
	Quit        = kit.Quit
	Interrupt   = kit.Interrupt
	Restart     = kit.Restart
	Enter       = kit.Enter
	Esc         = kit.Esc
	FocusIn     = kit.FocusIn
	FocusOut    = kit.FocusOut
	Char        = kit.Char
	EOF         = kit.EOF
	Settings    = kit.Settings
	PageUp      = kit.PageUp
	PageDown    = kit.PageDown
	Home        = kit.Home
	End         = kit.End
)

// Translate diz que evento é event; falso quando ele é ignorado. Um event
// nil é o canal de eventos fechado.
func Translate(event tcell.Event) (Event, bool) {
	return kit.Translate(event)
}
