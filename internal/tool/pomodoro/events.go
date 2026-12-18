package pomodoro

import "github.com/hatus/tools-cli/internal/input"

// HandleEvent aplica um evento; true para sair. A perda de foco do terminal é
// ignorada: o relógio costuma ficar em outra janela.
func (s *Session) HandleEvent(event input.Event) (quit bool) {
	switch event.Kind {
	case input.EOF, input.Interrupt:
		return true
	case input.FocusIn, input.FocusOut:
		return false
	}
	// a tecla pode chegar antes do relógio, logo depois de a máquina acordar
	s.Update()
	switch s.modal {
	case settingsModal:
		s.settingsEvent(event)
		return false
	case confirmModal:
		return s.confirmEvent(event)
	case reportModal:
		s.reportEvent(event)
		return false
	}
	return s.clockEvent(event)
}

// clockEvent trata uma tecla sem caixa aberta.
func (s *Session) clockEvent(event input.Event) (quit bool) {
	switch event.Kind {
	case input.PauseToggle:
		s.toggle()
	case input.Restart:
		return s.ask(action{kind: resetAction})
	case input.Quit:
		return s.ask(action{kind: quitAction})
	case input.Settings:
		s.openSettings()
	case input.Char:
		return s.charEvent(event.Rune)
	}
	return false
}

// charEvent trata as teclas próprias do pomodoro.
func (s *Session) charEvent(key rune) (quit bool) {
	switch key {
	case 'e', 'E':
		s.openReport()
	case 'n', 'N':
		return s.ask(action{kind: skipAction})
	case '1', '2', '3':
		if next := mode(key - '1'); next != s.mode {
			return s.ask(action{kind: switchAction, mode: next})
		}
	}
	return false
}

func (s *Session) toggle() {
	s.ringsLeft = 0
	if s.isRunning {
		s.pause()
		return
	}
	s.start()
}

func (s *Session) confirmEvent(event input.Event) (quit bool) {
	switch event.Kind {
	case input.Enter:
		s.closeModal()
		return s.perform(s.pending)
	case input.Esc:
		s.closeModal()
	}
	return false
}
