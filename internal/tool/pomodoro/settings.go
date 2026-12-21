package pomodoro

import (
	"maps"

	"github.com/hatus/tools-cli/internal/config"
	"github.com/hatus/tools-cli/internal/input"
	"github.com/hatus/tools-cli/internal/ui"
)

const readOnly = "Sem onde gravar a configuração."

// settingRows são as linhas do diálogo, na ordem. Tipo e limites vêm de Schema().
var settingRows = []ui.SettingRow{
	{Key: focusKey, Label: "Foco (min)", Short: "Foco", Hint: "Duração do foco."},
	{Key: shortBreakKey, Label: "Pausa curta (min)", Short: "Curta", Hint: "Duração da pausa curta."},
	{Key: longBreakKey, Label: "Pausa longa (min)", Short: "Longa", Hint: "Duração da pausa longa."},
	{Key: intervalKey, Label: "Focos até a longa", Short: "Intervalo", Hint: "Focos entre pausas longas."},
	{Key: autoBreaksKey, Label: "Inicia pausas", Short: "Auto pausa", Hint: "A pausa começa sozinha."},
	{Key: autoFocusKey, Label: "Inicia focos", Short: "Auto foco", Hint: "O foco começa sozinho."},
	{Key: alarmKey, Label: "Alarme", Hint: "Toca no fim do ciclo."},
	{Key: volumeKey, Label: "Volume (%)", Short: "Volume", Hint: "0 desliga o som. PgUp/PgDn: de 10 em 10."},
	{Key: repeatKey, Label: "Repetições", Short: "Repete", Hint: "Vezes que o alarme toca."},
	{Key: focusSoundKey, Label: "Som de foco", Short: "Fundo", Hint: "Toca enquanto o foco roda."},
	{Key: focusVolumeKey, Label: "Volume do foco (%)", Short: "Vol. foco", Hint: "0 desliga o som de foco."},
	{Key: notifyKey, Label: "Notificação", Short: "Notifica", Hint: "Aviso do sistema no fim do ciclo."},
	{Key: reminderModeKey, Label: "Lembrete", Hint: "last: nos últimos N min; every: a cada N."},
	{Key: reminderMinutesKey, Label: "Lembrete (min)", Short: "Lemb. min", Hint: "0 desliga o lembrete."},
	{Key: darkKey, Label: "Escuro ao rodar", Short: "Escuro", Hint: "Fundo preto com o relógio andando."},
	{Key: focusThemeKey, Label: "Cor do foco", Short: "Cor foco", Hint: "Fundo da tela no foco."},
	{Key: shortThemeKey, Label: "Cor da pausa curta", Short: "Cor curta", Hint: "Fundo na pausa curta."},
	{Key: longThemeKey, Label: "Cor da pausa longa", Short: "Cor longa", Hint: "Fundo na pausa longa."},
	{Key: weekStartKey, Label: "Início da semana", Short: "Semana", Hint: "Primeiro dia no relatório."},
}

// settingsDialog é o diálogo do pomodoro sobre o ui.Settings.
type settingsDialog struct {
	ui.Settings
	initial map[string]any
}

func newSettingsDialog(cfg config.Values) *settingsDialog {
	dialog := &settingsDialog{}
	for _, row := range settingRows {
		field := schemaField(row.Key)
		switch field.Kind {
		case config.Int:
			row.Kind, row.Min, row.Max = ui.RangeKind, field.Min, field.Max
		case config.String:
			row.Kind, row.Options = ui.ChoiceKind, choices(row.Key)
		}
		dialog.Rows = append(dialog.Rows, row)
	}
	dialog.initial = maps.Clone(map[string]any(cfg))
	dialog.Values = maps.Clone(dialog.initial)
	return dialog
}

// changes são só as chaves que a pessoa mudou desde que o diálogo abriu.
func (d *settingsDialog) changes() config.Values {
	out := config.Values(maps.Clone(d.Values))
	maps.DeleteFunc(out, func(key string, value any) bool { return d.initial[key] == value })
	return out
}

func (s *Session) openSettings() {
	if !ui.SettingsFits(s.canvas) {
		return
	}
	s.dialog = newSettingsDialog(s.config)
	if s.save == nil {
		s.dialog.Error = readOnly
	}
	s.modal = settingsModal
}

// settingsEvent trata uma tecla com o diálogo de configurações aberto.
func (s *Session) settingsEvent(event input.Event) {
	// escondido (terminal pequeno demais), só dá para fechar
	if !ui.SettingsFits(s.canvas) && event.Kind != input.Esc && event.Kind != input.Quit {
		return
	}
	switch s.dialog.Key(event) {
	case ui.SettingsCancel:
		s.closeModal()
	case ui.SettingsSave:
		s.saveSettings()
	}
}

// saveSettings grava o que mudou e aplica. Uma duração nova vale no ciclo atual só
// se ele ainda não começou. Se a gravação falha, o diálogo continua aberto.
func (s *Session) saveSettings() {
	changes := s.dialog.changes()
	if len(changes) == 0 {
		s.closeModal()
		return
	}
	if s.save == nil {
		s.dialog.Error = readOnly
		return
	}
	if err := s.save(changes); err != nil {
		s.dialog.Error = "Não salvou: " + config.SaveReason(err) + "."
		s.warn(err.Error())
		return
	}
	isUntouched := !s.isRunning && s.remaining == s.total
	next := maps.Clone(s.config)
	maps.Copy(next, changes)
	s.config = next
	s.player.SetVolume(next.Int(volumeKey))
	s.noise.SetVolume(next.Int(focusVolumeKey))
	s.stopAmbient() // recomeça com o som e o volume novos
	if isUntouched {
		s.setMode(s.mode)
	}
	s.planReminder()
	s.closeModal()
}
