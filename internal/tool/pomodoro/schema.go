package pomodoro

import (
	"regexp"
	"strings"

	"github.com/hatus/tools-cli/internal/config"
	"github.com/hatus/tools-cli/internal/sound"
)

// Chaves do pomodoro.yaml.
const (
	focusKey           = "timer.focus"
	shortBreakKey      = "timer.short_break"
	longBreakKey       = "timer.long_break"
	intervalKey        = "long_break_interval"
	autoBreaksKey      = "auto_start.breaks"
	autoFocusKey       = "auto_start.focus"
	alarmKey           = "alarm.sound"
	volumeKey          = "alarm.volume"
	repeatKey          = "alarm.repeat"
	focusSoundKey      = "focus_sound.sound"
	focusVolumeKey     = "focus_sound.volume"
	notifyKey          = "notify"
	reminderModeKey    = "reminder.mode"
	reminderMinutesKey = "reminder.minutes"
	darkKey            = "dark_when_running"
	focusThemeKey      = "theme.focus"
	shortThemeKey      = "theme.short_break"
	longThemeKey       = "theme.long_break"
	weekStartKey       = "report.week_start"
	hookKey            = "on_cycle_end"
)

// Valores das chaves de escolha.
const (
	noSound     = "none"
	remindLast  = "last"
	remindEvery = "every"
	mondayStart = "monday"
	sundayStart = "sunday"
)

// choices são os valores aceitos por cada chave de escolha; a validação do yaml e
// o diálogo saem daqui.
func choices(key string) []string {
	switch key {
	case alarmKey:
		return sound.Alarms()
	case focusSoundKey:
		return append([]string{noSound}, sound.FocusSounds()...)
	case reminderModeKey:
		return []string{remindLast, remindEvery}
	case focusThemeKey, shortThemeKey, longThemeKey:
		return themeNames()
	case weekStartKey:
		return []string{mondayStart, sundayStart}
	default:
		return nil
	}
}

func choiceField(key, fallback string) config.Field {
	pattern := `^(?:` + strings.Join(choices(key), "|") + `)$`
	return config.Field{Key: key, Kind: config.String, Default: fallback, Match: regexp.MustCompile(pattern)}
}

func intField(key string, fallback, least, most int) config.Field {
	return config.Field{Key: key, Kind: config.Int, Default: fallback, Min: least, Max: most}
}

func boolField(key string, fallback bool) config.Field {
	return config.Field{Key: key, Kind: config.Bool, Default: fallback}
}

// Schema são as chaves do pomodoro.yaml, com os padrões e limites. As durações
// são em minutos e os volumes em porcentagem.
func Schema() []config.Field {
	return []config.Field{
		intField(focusKey, 25, 1, 180),
		intField(shortBreakKey, 5, 1, 60),
		intField(longBreakKey, 15, 1, 90),
		intField(intervalKey, 4, 1, 12),
		boolField(autoBreaksKey, false),
		boolField(autoFocusKey, false),
		choiceField(alarmKey, sound.Bell),
		intField(volumeKey, 50, 0, 100),
		intField(repeatKey, 1, 1, 10),
		choiceField(focusSoundKey, noSound),
		intField(focusVolumeKey, 50, 0, 100),
		boolField(notifyKey, true),
		choiceField(reminderModeKey, remindLast),
		intField(reminderMinutesKey, 0, 0, 180),
		boolField(darkKey, true),
		choiceField(focusThemeKey, red),
		choiceField(shortThemeKey, teal),
		choiceField(longThemeKey, blue),
		choiceField(weekStartKey, mondayStart),
		{Key: hookKey, Kind: config.String, Default: ""},
	}
}

// schemaField é o campo de uma chave do schema.
func schemaField(key string) config.Field {
	for _, field := range Schema() {
		if field.Key == key {
			return field
		}
	}
	return config.Field{}
}
