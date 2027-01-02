// Package sound são os sons das ferramentas; quem toca é o go-libs/sound.
package sound

import soundlib "github.com/hatus/go-libs/sound"

const soundFailed = "não foi possível reproduzir o som"

// Player toca os sons. Só a goroutine da ferramenta o usa.
type Player = soundlib.Player

// Options é o que uma ferramenta entrega para ter som. FailureMessage é
// preenchida por New.
type Options = soundlib.Options

// New cria o tocador.
func New(opts Options) *Player {
	return soundlib.New(withFailureMessage(opts))
}

func withFailureMessage(opts Options) Options {
	opts.FailureMessage = soundFailed
	return opts
}
