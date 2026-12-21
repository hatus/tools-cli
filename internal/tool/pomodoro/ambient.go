package pomodoro

import "github.com/hatus/tools-cli/internal/sound"

// ambient toca o som de fundo do foco.
type ambient interface {
	Play(effect sound.Effect)
	SetVolume(percent int)
	Stop()
}

// wantedAmbient é o som que deve estar tocando agora; vazio: nenhum.
func (s *Session) wantedAmbient() string {
	name := s.config.Text(focusSoundKey)
	isSilent := name == noSound || s.config.Int(focusVolumeKey) == 0
	if !s.isRunning || s.mode != focusMode || isSilent {
		return ""
	}
	return name
}

// syncAmbient liga, recomeça ou corta o som de fundo conforme o relógio.
func (s *Session) syncAmbient() {
	name, now := s.wantedAmbient(), s.now()
	if name != s.ambientName {
		s.stopAmbient()
		s.ambientName, s.nextAmbient = name, now
	}
	if name != "" && !now.Before(s.nextAmbient) {
		s.noise.Play(sound.Focus(name))
		s.nextAmbient = now.Add(sound.FocusPeriod)
	}
}

func (s *Session) stopAmbient() {
	if s.ambientName != "" {
		s.noise.Stop()
		s.ambientName = ""
	}
}
