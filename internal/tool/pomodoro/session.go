package pomodoro

import (
	"fmt"
	"time"

	"github.com/hatus/tools-cli/internal/canvas"
	"github.com/hatus/tools-cli/internal/config"
	"github.com/hatus/tools-cli/internal/sound"
)

// idleWait é quanto o laço dorme quando não há relógio nem alarme andando.
const idleWait = time.Hour

// player toca o alarme.
type player interface {
	Play(effect sound.Effect)
	SetVolume(percent int)
}

// options é o que a sessão recebe de fora.
type options struct {
	canvas canvas.Canvas
	config config.Values
	// now é a hora real, sem o relógio monotônico, que para com a máquina suspensa.
	now      func() time.Time
	player   player
	noise    ambient // o som de fundo do foco
	notify   func(title, body string)
	command  func(argv []string)               // executa o on_cycle_end
	save     func(changes config.Values) error // nil: config só de leitura
	warn     func(string)
	setTitle func(string)
	history  *history
}

// Session é o relógio em andamento. Parado, o que falta está em remaining;
// rodando, é a distância até deadline.
type Session struct {
	options

	mode      mode
	isRunning bool
	deadline  time.Time
	remaining time.Duration
	total     time.Duration // duração do ciclo atual
	lastSeen  time.Time     // a hora no último Update
	// reminderAt é o "faltam X" do próximo lembrete; zero se não há.
	reminderAt time.Duration
	focusDone  int

	ambientName string // o som de fundo que está tocando
	nextAmbient time.Time

	ringsLeft int // repetições do alarme que ainda faltam
	nextRing  time.Time

	modal   modal
	pending action
	dialog  *settingsDialog
	report  reportState
	title   string // o último título posto no terminal
}

func newSession(opts options) *Session {
	session := &Session{options: opts}
	session.setMode(focusMode)
	return session
}

// setMode deixa o ciclo de next parado e cheio.
func (s *Session) setMode(next mode) {
	s.mode = next
	s.total = time.Duration(s.config.Int(looks[next].durationKey)) * time.Minute
	s.remaining = s.total
	s.isRunning = false
	s.planReminder()
}

func (s *Session) reminder() reminder {
	return reminder{
		step:    time.Duration(s.config.Int(reminderMinutesKey)) * time.Minute,
		isEvery: s.config.Text(reminderModeKey) == remindEvery,
	}
}

func (s *Session) planReminder() { s.reminderAt = s.reminder().next(s.total, s.left()) }

// remind notifica quando o relógio passa do ponto do lembrete. Depois de uma
// suspensão sai um aviso só, com o que falta de fato.
func (s *Session) remind() {
	left := s.left()
	if !s.isRunning || s.reminderAt == 0 || left > s.reminderAt {
		return
	}
	if left > 0 {
		minutes := int((left + time.Minute - 1) / time.Minute)
		s.notify("Pomodoro", fmt.Sprintf("Faltam %d min", minutes))
	}
	s.planReminder()
}

func (s *Session) message() string { return looks[s.mode].message }

// left é quanto falta no ciclo atual.
func (s *Session) left() time.Duration {
	if !s.isRunning {
		return s.remaining
	}
	return max(s.deadline.Sub(s.now()), 0)
}

func (s *Session) start() {
	s.deadline = s.now().Add(s.remaining)
	s.isRunning = true
}

func (s *Session) pause() {
	s.remaining = s.left()
	s.isRunning = false
}

// Update anda o relógio: encerra o ciclo vencido (histórico, comando e alarme) ou
// manda o lembrete, acerta o som de fundo e repete o alarme. Encerra um ciclo por
// vez: ao acordar de uma suspensão longa, o próximo conta a partir de agora.
func (s *Session) Update() {
	now := s.now()
	s.followClockBack(now)
	isDone := s.isRunning && !now.Before(s.deadline)
	if isDone {
		s.complete()
	} else {
		s.remind()
	}
	s.syncAmbient() // antes do alarme, para o fundo não tocar por cima
	if isDone {
		s.announce()
	}
	if s.ringsLeft > 0 && !now.Before(s.nextRing) {
		s.ring()
	}
}

// followClockBack acompanha um acerto da hora do sistema para trás: os prazos
// recuam o mesmo tanto, para nada atrasar. Para a frente não há o que distinguir
// de uma suspensão, e o ciclo vence.
func (s *Session) followClockBack(now time.Time) {
	if back := s.lastSeen.Sub(now); back > 0 {
		s.deadline = s.deadline.Add(-back)
		s.nextRing = s.nextRing.Add(-back)
		s.nextAmbient = s.nextAmbient.Add(-back)
	}
	s.lastSeen = now
}

// complete encerra um ciclo que chegou a zero: diferente de um pulado, ele conta
// e dispara o comando de on_cycle_end.
func (s *Session) complete() {
	// o prazo, e não a hora atual: um foco que venceu com a máquina suspensa conta
	// no dia em que acabou
	ended, finished := s.mode, entry{End: s.deadline, Minutes: int(s.total / time.Minute)}
	s.finishCycle()
	if ended == focusMode {
		s.history.add(finished)
	}
	if program := s.config.Text(hookKey); program != "" {
		s.command([]string{program, looks[ended].id, looks[s.mode].id})
	}
}

// finishCycle passa ao próximo ciclo, que começa sozinho se a config mandar.
func (s *Session) finishCycle() {
	if s.mode == focusMode {
		s.focusDone++
	}
	s.setMode(nextMode(s.mode, s.focusDone, s.config.Int(intervalKey)))
	// a pergunta era sobre o ciclo que acabou: não vale para o novo
	if s.modal == confirmModal {
		s.closeModal()
	}
	autoStart := autoBreaksKey
	if s.mode == focusMode {
		autoStart = autoFocusKey
	}
	if s.config.Bool(autoStart) {
		s.start()
	}
}

// announce toca o alarme e notifica o fim do ciclo.
func (s *Session) announce() {
	s.ringsLeft = s.config.Int(repeatKey)
	s.ring()
	if s.config.Bool(notifyKey) {
		s.notify("Pomodoro", s.message())
	}
}

func (s *Session) ring() {
	s.player.Play(sound.Alarm(s.config.Text(alarmKey)))
	s.ringsLeft--
	s.nextRing = s.now().Add(sound.AlarmPeriod)
}

// Timeout acorda o laço na próxima virada de segundo do relógio, na próxima
// repetição do alarme ou no recomeço do som de fundo.
func (s *Session) Timeout() time.Duration {
	wait := idleWait
	if s.isRunning {
		left := s.left()
		wait = left % time.Second
		if wait == 0 && left > 0 {
			wait = time.Second
		}
	}
	if s.ringsLeft > 0 {
		wait = min(wait, max(s.nextRing.Sub(s.now()), 0))
	}
	if s.ambientName != "" {
		wait = min(wait, max(s.nextAmbient.Sub(s.now()), 0))
	}
	return wait
}

// Resize não tem o que refazer: o desenho se ajusta ao tamanho a cada quadro.
func (s *Session) Resize() {}
