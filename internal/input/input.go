// Package input são os eventos das ferramentas: os do go-libs/tui/input, com as teclas
// padrão dele.
package input

import (
	"github.com/gdamore/tcell/v3"
	lib "github.com/hatus/go-libs/tui/input"
)

// Kind é o que a pessoa fez.
type Kind = lib.Kind

// Event é um evento traduzido.
type Event = lib.Event

// Eventos.
const (
	Up          = lib.Up
	Down        = lib.Down
	Left        = lib.Left
	Right       = lib.Right
	PauseToggle = lib.PauseToggle
	Quit        = lib.Quit
	Interrupt   = lib.Interrupt
	Restart     = lib.Restart
	Enter       = lib.Enter
	Esc         = lib.Esc
	FocusIn     = lib.FocusIn
	FocusOut    = lib.FocusOut
	Char        = lib.Char
	EOF         = lib.EOF
	Settings    = lib.Settings
	PageUp      = lib.PageUp
	PageDown    = lib.PageDown
	Home        = lib.Home
	End         = lib.End
)

// Translate diz que evento é event; falso quando ele é ignorado. Um event
// nil é o canal de eventos fechado.
func Translate(event tcell.Event) (Event, bool) {
	return lib.Translate(event)
}
