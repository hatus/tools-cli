package pomodoro

import (
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"

	"github.com/hatus/tools-cli/internal/canvas"
	"github.com/hatus/tools-cli/internal/config"
	"github.com/hatus/tools-cli/internal/input"
	"github.com/hatus/tools-cli/internal/screentest"
	"github.com/hatus/tools-cli/internal/sound"
)

type fakePlayer struct {
	played []sound.Effect
	volume int
	stops  int
}

func (p *fakePlayer) Play(effect sound.Effect) { p.played = append(p.played, effect) }
func (p *fakePlayer) SetVolume(percent int)    { p.volume = percent }
func (p *fakePlayer) Stop()                    { p.stops++ }

// rig é uma sessão com relógio, som, notificação e gravação de mentira.
type rig struct {
	*Session
	t        *testing.T
	clock    time.Time
	player   *fakePlayer
	noise    *fakePlayer
	notices  []string
	commands [][]string
	saved    []config.Values
	warnings []string
	titles   []string
	saveErr  error
	term     vt.MockTerm
	screen   tcell.Screen
}

func defaults(changes config.Values) config.Values {
	cfg, _ := config.Load("", "", Schema())
	maps.Copy(cfg, changes)
	return cfg
}

func newRig(t *testing.T, changes config.Values) *rig {
	t.Helper()
	return newSizedRig(t, changes, 80, 24)
}

func newSizedRig(t *testing.T, changes config.Values, cols, rows int) *rig {
	t.Helper()
	term, screen := screentest.New(t, cols, rows)
	testRig := &rig{t: t, clock: time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC), player: &fakePlayer{}, noise: &fakePlayer{}, term: term, screen: screen}
	testRig.Session = newSession(options{
		canvas: canvas.New(screen), config: defaults(changes),
		now:     func() time.Time { return testRig.clock },
		player:  testRig.player,
		noise:   testRig.noise,
		history: &history{},
		notify:  func(_, body string) { testRig.notices = append(testRig.notices, body) },
		command: func(argv []string) { testRig.commands = append(testRig.commands, argv) },
		save: func(changes config.Values) error {
			testRig.saved = append(testRig.saved, changes)
			return testRig.saveErr
		},
		warn:     func(text string) { testRig.warnings = append(testRig.warnings, text) },
		setTitle: func(title string) { testRig.titles = append(testRig.titles, title) },
	})
	return testRig
}

// pass avança o relógio e deixa a sessão reagir.
func (r *rig) pass(elapsed time.Duration) {
	r.clock = r.clock.Add(elapsed)
	r.Update()
}

func (r *rig) press(kinds ...input.Kind) (quit bool) {
	for _, kind := range kinds {
		quit = r.HandleEvent(input.Event{Kind: kind})
		r.Update() // como o laço faz depois de cada evento
	}
	return quit
}

func (r *rig) typeKeys(keys string) {
	for _, key := range keys {
		r.HandleEvent(input.Event{Kind: input.Char, Rune: key})
		r.Update()
	}
}

func (r *rig) expect(want mode, left time.Duration, isRunning bool) {
	r.t.Helper()
	if r.mode != want || r.left() != left || r.isRunning != isRunning {
		r.t.Errorf("modo %d, faltam %v, rodando %v; esperava %d, %v, %v",
			r.mode, r.left(), r.isRunning, want, left, isRunning)
	}
}

func TestStartsStopped(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.pass(time.Hour)
	testRig.expect(focusMode, 25*time.Minute, false)
}

func TestPauseAndResumeKeepTheTime(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.press(input.PauseToggle)
	testRig.pass(10 * time.Minute)
	testRig.press(input.PauseToggle)
	testRig.pass(time.Hour)
	testRig.expect(focusMode, 15*time.Minute, false)
	testRig.press(input.PauseToggle)
	testRig.pass(5 * time.Minute)
	testRig.expect(focusMode, 10*time.Minute, true)
}

func TestLongBreakAfterFourthFocus(t *testing.T) {
	testRig := newRig(t, nil)
	var breaks []mode
	for range 4 {
		testRig.typeKeys("n")
		breaks = append(breaks, testRig.mode)
		testRig.typeKeys("n")
	}
	want := []mode{shortBreakMode, shortBreakMode, shortBreakMode, longBreakMode}
	if !slices.Equal(breaks, want) || testRig.focusDone != 4 {
		t.Errorf("pausas %v, %d focos", breaks, testRig.focusDone)
	}
	if len(testRig.player.played) != 0 || len(testRig.notices) != 0 {
		t.Errorf("pular tocou ou notificou: %v %v", testRig.player.played, testRig.notices)
	}
}

func TestCycleEndRingsAndNotifies(t *testing.T) {
	testRig := newRig(t, config.Values{repeatKey: 3, alarmKey: sound.Wood})
	testRig.press(input.PauseToggle)
	testRig.pass(25 * time.Minute)
	testRig.expect(shortBreakMode, 5*time.Minute, false)
	for range 5 {
		testRig.pass(sound.AlarmPeriod)
	}
	want := sound.Alarm(sound.Wood)
	if !slices.Equal(testRig.player.played, []sound.Effect{want, want, want}) {
		t.Errorf("tocou %v", testRig.player.played)
	}
	if !slices.Equal(testRig.notices, []string{breakMessage}) {
		t.Errorf("notificou %v", testRig.notices)
	}
}

func TestKeyStopsAlarmRepeats(t *testing.T) {
	testRig := newRig(t, config.Values{repeatKey: 5, notifyKey: false})
	testRig.press(input.PauseToggle)
	testRig.pass(25 * time.Minute)
	testRig.press(input.PauseToggle)
	testRig.pass(sound.AlarmPeriod)
	if len(testRig.player.played) != 1 || len(testRig.notices) != 0 {
		t.Errorf("tocou %v, notificou %v", testRig.player.played, testRig.notices)
	}
}

// Ao acordar de uma suspensão longa, só o ciclo vencido termina.
func TestSuspensionEndsOnlyTheOverdueCycle(t *testing.T) {
	testRig := newRig(t, config.Values{autoBreaksKey: true, autoFocusKey: true})
	testRig.press(input.PauseToggle)
	testRig.pass(8 * time.Hour)
	testRig.expect(shortBreakMode, 5*time.Minute, true)
}

func TestKeyAfterSuspensionSeesTheNewCycle(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.press(input.PauseToggle)
	testRig.clock = testRig.clock.Add(time.Hour)
	testRig.press(input.PauseToggle) // antes de o laço chamar Update
	testRig.expect(shortBreakMode, 5*time.Minute, true)
}

func TestAutoStart(t *testing.T) {
	testRig := newRig(t, config.Values{autoBreaksKey: true})
	testRig.press(input.PauseToggle)
	testRig.pass(25 * time.Minute)
	testRig.expect(shortBreakMode, 5*time.Minute, true)
	testRig.pass(5 * time.Minute)
	testRig.expect(focusMode, 25*time.Minute, false)
}

func TestFocusOutChangesNothing(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.press(input.PauseToggle)
	testRig.press(input.FocusOut)
	testRig.pass(time.Minute)
	testRig.expect(focusMode, 24*time.Minute, true)
}

func TestConfirmWhileRunning(t *testing.T) {
	for _, tc := range []struct {
		name string
		ask  func(*rig)
		want mode
		left time.Duration
	}{
		{"trocar", func(r *rig) { r.typeKeys("3") }, longBreakMode, 15 * time.Minute},
		{"pular", func(r *rig) { r.typeKeys("n") }, shortBreakMode, 5 * time.Minute},
		{"reiniciar", func(r *rig) { r.press(input.Restart) }, focusMode, 25 * time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testRig := newRig(t, nil)
			testRig.press(input.PauseToggle)
			testRig.pass(time.Minute)
			tc.ask(testRig)
			testRig.pass(time.Minute) // o relógio anda com a pergunta aberta
			testRig.press(input.Esc)
			testRig.expect(focusMode, 23*time.Minute, true)
			tc.ask(testRig)
			testRig.press(input.Enter)
			testRig.expect(tc.want, tc.left, false)
		})
	}
}

func TestStoppedActionsDoNotAsk(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.typeKeys("2")
	testRig.expect(shortBreakMode, 5*time.Minute, false)
	if !testRig.press(input.Quit) {
		t.Error("parado, q deveria sair direto")
	}
}

func TestQuit(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.press(input.PauseToggle)
	if testRig.press(input.Quit) || testRig.modal != confirmModal {
		t.Fatal("rodando, q deveria perguntar")
	}
	if !testRig.press(input.Enter) {
		t.Error("Enter deveria sair")
	}
	for _, kind := range []input.Kind{input.Interrupt, input.EOF} {
		if !newRig(t, nil).press(kind) {
			t.Errorf("evento %d deveria sair já", kind)
		}
	}
}

// Se o ciclo acaba com a pergunta aberta, o Enter não descarta o ciclo novo.
func TestConfirmGoesStaleWhenCycleEnds(t *testing.T) {
	testRig := newRig(t, config.Values{autoBreaksKey: true})
	testRig.press(input.PauseToggle)
	testRig.typeKeys("n")
	testRig.pass(25 * time.Minute)
	testRig.press(input.Enter)
	testRig.expect(shortBreakMode, 5*time.Minute, true)
	if testRig.modal != noModal || len(testRig.player.played) != 1 {
		t.Errorf("modal %d, tocou %v", testRig.modal, testRig.player.played)
	}
}

func TestClockRunsWithSettingsOpen(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.press(input.PauseToggle, input.Settings)
	testRig.pass(25 * time.Minute)
	if testRig.mode != shortBreakMode || testRig.modal != settingsModal || len(testRig.player.played) != 1 {
		t.Errorf("modo %d, modal %d, tocou %v", testRig.mode, testRig.modal, testRig.player.played)
	}
}

func TestTimeout(t *testing.T) {
	testRig := newRig(t, config.Values{repeatKey: 2})
	if got := testRig.Timeout(); got != idleWait {
		t.Errorf("parado: %v", got)
	}
	testRig.press(input.PauseToggle)
	if got := testRig.Timeout(); got != time.Second {
		t.Errorf("no segundo cheio: %v", got)
	}
	testRig.pass(300 * time.Millisecond)
	if got := testRig.Timeout(); got != 700*time.Millisecond {
		t.Errorf("no meio do segundo: %v", got)
	}
	testRig.pass(25 * time.Minute)
	if got := testRig.Timeout(); got != sound.AlarmPeriod {
		t.Errorf("entre repetições: %v", got)
	}
}

// Salvar muda o ciclo parado e intocado; um ciclo começado segue como está.
func TestSaveSettings(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.press(input.Settings, input.Right, input.Enter)
	testRig.expect(focusMode, 26*time.Minute, false)
	if len(testRig.saved) != 1 || !maps.Equal(testRig.saved[0], config.Values{focusKey: 26}) {
		t.Errorf("gravou %v", testRig.saved)
	}
	testRig.press(input.PauseToggle)
	testRig.pass(time.Minute)
	testRig.press(input.Settings, input.Right, input.Enter)
	testRig.expect(focusMode, 25*time.Minute, true)
	testRig.press(input.Restart, input.Enter)
	testRig.expect(focusMode, 27*time.Minute, false)
}

func TestSaveWithoutChangesDoesNotWrite(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.press(input.Settings, input.Right, input.Left, input.Enter)
	if len(testRig.saved) != 0 || testRig.modal != noModal {
		t.Errorf("gravou %v, modal %d", testRig.saved, testRig.modal)
	}
}

func TestSaveFailureKeepsDialog(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.saveErr = errors.New("disco cheio")
	testRig.press(input.Settings, input.Right, input.Enter)
	testRig.expect(focusMode, 25*time.Minute, false)
	if testRig.modal != settingsModal || testRig.dialog.Error == "" || len(testRig.warnings) != 1 {
		t.Errorf("modal %d, avisos %v", testRig.modal, testRig.warnings)
	}
}

func TestSettingsVolumeApplies(t *testing.T) {
	testRig := newRig(t, nil)
	testRig.press(input.Settings)
	for testRig.dialog.Selected().Key != volumeKey {
		testRig.press(input.Down)
	}
	testRig.press(input.PageUp, input.Enter)
	if testRig.player.volume != 60 {
		t.Errorf("volume %d", testRig.player.volume)
	}
}

func TestHookRunsOnlyOnNaturalEnd(t *testing.T) {
	testRig := newRig(t, config.Values{hookKey: "meu-comando"})
	testRig.typeKeys("nn")
	testRig.press(input.PauseToggle)
	testRig.pass(25 * time.Minute)
	want := [][]string{{"meu-comando", "focus", "short_break"}}
	if !slices.EqualFunc(testRig.commands, want, slices.Equal) {
		t.Errorf("comandos %v", testRig.commands)
	}
}

func TestReminders(t *testing.T) {
	for _, tc := range []struct {
		name  string
		mode  string
		steps []time.Duration
		want  []string
	}{
		{"nos últimos", remindLast, []time.Duration{14 * time.Minute, time.Minute, 5 * time.Minute}, []string{"Faltam 10 min"}},
		{"a cada", remindEvery, []time.Duration{10 * time.Minute, time.Minute, 9 * time.Minute}, []string{"Faltam 15 min", "Faltam 5 min"}},
		{"após suspensão sai um só", remindEvery, []time.Duration{22 * time.Minute}, []string{"Faltam 3 min"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testRig := newRig(t, config.Values{reminderModeKey: tc.mode, reminderMinutesKey: 10})
			testRig.press(input.PauseToggle)
			for _, step := range tc.steps {
				testRig.pass(step)
			}
			if !slices.Equal(testRig.notices, tc.want) {
				t.Errorf("notificou %v, esperava %v", testRig.notices, tc.want)
			}
		})
	}
}

// Um ciclo que venceu com a máquina suspensa só notifica o fim.
func TestNoReminderForAnEndedCycle(t *testing.T) {
	testRig := newRig(t, config.Values{reminderMinutesKey: 10})
	testRig.press(input.PauseToggle)
	testRig.pass(time.Hour)
	if !slices.Equal(testRig.notices, []string{breakMessage}) {
		t.Errorf("notificou %v", testRig.notices)
	}
}

func TestFocusSoundFollowsTheClock(t *testing.T) {
	testRig := newRig(t, config.Values{focusSoundKey: sound.White, notifyKey: false})
	noise := testRig.noise
	expect := func(step string, plays, stops int) {
		t.Helper()
		if len(noise.played) != plays || noise.stops != stops {
			t.Errorf("%s: tocou %d e parou %d, esperava %d e %d", step, len(noise.played), noise.stops, plays, stops)
		}
	}
	expect("parado", 0, 0)
	testRig.press(input.PauseToggle)
	expect("rodando", 1, 0)
	if got := testRig.Timeout(); got != time.Second {
		t.Errorf("acorda em %v", got)
	}
	testRig.pass(sound.FocusPeriod)
	expect("recomeço", 2, 0)
	testRig.press(input.PauseToggle)
	expect("pausa", 2, 1)
	testRig.press(input.PauseToggle)
	testRig.pass(25 * time.Minute)
	expect("fim do foco", 3, 2)
	testRig.press(input.PauseToggle)
	expect("pausa rodando", 3, 2)
}

func TestFocusSoundOff(t *testing.T) {
	for _, changes := range []config.Values{nil, {focusSoundKey: sound.Brown, focusVolumeKey: 0}} {
		testRig := newRig(t, changes)
		testRig.press(input.PauseToggle)
		if len(testRig.noise.played) != 0 {
			t.Errorf("%v: tocou %v", changes, testRig.noise.played)
		}
	}
}

// Acertar a hora do sistema para trás não atrasa o fim do ciclo, o alarme nem o
// som de foco.
func TestClockSetBackKeepsTheSchedule(t *testing.T) {
	testRig := newRig(t, config.Values{focusSoundKey: sound.White, repeatKey: 2, autoBreaksKey: true})
	testRig.press(input.PauseToggle)
	testRig.pass(10 * time.Minute)
	sounds := len(testRig.noise.played)
	testRig.pass(-time.Hour)
	testRig.pass(sound.FocusPeriod)
	if got := len(testRig.noise.played); got != sounds+1 {
		t.Errorf("som de foco tocou %d vezes, esperava %d", got, sounds+1)
	}
	testRig.pass(15*time.Minute - sound.FocusPeriod)
	if testRig.mode != shortBreakMode {
		t.Fatalf("o foco não terminou no tempo: faltam %v", testRig.left())
	}
	testRig.pass(-time.Hour)
	testRig.pass(sound.AlarmPeriod)
	if got := len(testRig.player.played); got != 2 {
		t.Errorf("o alarme tocou %d vezes, esperava 2", got)
	}
	if got := testRig.left(); got != 5*time.Minute-sound.AlarmPeriod {
		t.Errorf("faltam %v na pausa", got)
	}
}
