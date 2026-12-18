// Package input traduz os eventos do tcell nos eventos das ferramentas. A leitura
// do tty e o reconhecimento das sequências de escape ficam com o tcell.
package input

import "github.com/gdamore/tcell/v3"

// Kind é o que a pessoa fez.
type Kind int

// Eventos.
const (
	Up Kind = iota + 1
	Down
	Left
	Right
	PauseToggle // p, P ou espaço
	Quit        // q
	Interrupt   // Ctrl+C
	Restart     // r
	Enter
	Esc
	FocusIn
	FocusOut
	Char     // outro caractere imprimível, em Event.Rune
	EOF      // o terminal sumiu
	Settings // c: configurações
	PageUp
	PageDown
	Home
	End
)

// Event é um evento traduzido.
type Event struct {
	Kind Kind
	Rune rune // só em Char
}

var keys = map[tcell.Key]Kind{
	tcell.KeyPgUp:  PageUp,
	tcell.KeyPgDn:  PageDown,
	tcell.KeyHome:  Home,
	tcell.KeyEnd:   End,
	tcell.KeyUp:    Up,
	tcell.KeyDown:  Down,
	tcell.KeyLeft:  Left,
	tcell.KeyRight: Right,
	tcell.KeyEnter: Enter,
	tcell.KeyCtrlJ: Enter, // é como o \n chega
	tcell.KeyEsc:   Esc,
	tcell.KeyCtrlC: Interrupt,
}

var runes = map[rune]Kind{
	'w': Up, 'W': Up, 'k': Up, 'K': Up,
	's': Down, 'S': Down, 'j': Down, 'J': Down,
	'a': Left, 'A': Left, 'h': Left, 'H': Left,
	'd': Right, 'D': Right, 'l': Right, 'L': Right,
	'p': PauseToggle, 'P': PauseToggle, ' ': PauseToggle,
	'q': Quit, 'Q': Quit,
	'r': Restart, 'R': Restart,
	'c': Settings, 'C': Settings,
}

// Translate diz que evento é event; falso quando ele é ignorado. Um event
// nil é o canal de eventos fechado.
func Translate(event tcell.Event) (Event, bool) {
	switch typed := event.(type) {
	case nil, *tcell.EventError:
		return Event{Kind: EOF}, true
	case *tcell.EventFocus:
		if typed.Focused {
			return Event{Kind: FocusIn}, true
		}
		return Event{Kind: FocusOut}, true
	case *tcell.EventKey:
		return key(typed)
	}
	return Event{}, false
}

func key(event *tcell.EventKey) (Event, bool) {
	if !event.Pressed() {
		return Event{}, false
	}
	if event.Key() != tcell.KeyRune {
		kind, ok := keys[event.Key()]
		return Event{Kind: kind}, ok
	}
	text := []rune(event.Str())
	if len(text) != 1 {
		return Event{}, false
	}
	char := text[0]
	// o Ctrl+C também chega como letra quando há outro modificador junto
	if event.Modifiers()&tcell.ModCtrl != 0 {
		if char == 'c' || char == 'C' {
			return Event{Kind: Interrupt}, true
		}
		return Event{}, false
	}
	if kind, ok := runes[char]; ok {
		return Event{Kind: kind}, true
	}
	if char > ' ' && char <= '~' {
		return Event{Kind: Char, Rune: char}, true
	}
	return Event{}, false
}
