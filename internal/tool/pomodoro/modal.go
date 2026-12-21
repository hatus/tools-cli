package pomodoro

// modal é a caixa aberta por cima do relógio, que continua andando.
type modal int

const (
	noModal modal = iota
	confirmModal
	settingsModal
	reportModal
)

// actionKind é uma ação que descarta o ciclo em andamento.
type actionKind int

const (
	switchAction actionKind = iota
	skipAction
	resetAction
	quitAction
)

// action é o que a pessoa pediu; mode só vale em switchAction.
type action struct {
	kind actionKind
	mode mode
}

// confirmTitles são as perguntas de cada ação.
var confirmTitles = map[actionKind]string{
	switchAction: "Trocar de modo?",
	skipAction:   "Pular o ciclo?",
	resetAction:  "Reiniciar?",
	quitAction:   "Sair?",
}

const confirmWarning = "O ciclo em andamento será perdido."

// ask faz a ação, perguntando antes se o relógio está rodando; true para sair.
func (s *Session) ask(wanted action) (quit bool) {
	if !s.isRunning {
		return s.perform(wanted)
	}
	s.modal, s.pending = confirmModal, wanted
	return false
}

// perform faz a ação; true para sair.
func (s *Session) perform(wanted action) (quit bool) {
	s.ringsLeft = 0
	switch wanted.kind {
	case switchAction:
		s.setMode(wanted.mode)
	case skipAction:
		s.finishCycle()
	case resetAction:
		s.setMode(s.mode)
	case quitAction:
		return true
	}
	return false
}

func (s *Session) closeModal() {
	s.modal = noModal
	s.dialog = nil
}
