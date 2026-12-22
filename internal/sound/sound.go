// Package sound são os sons das ferramentas; quem toca é o cli-kit/sound.
package sound

import kit "github.com/hatus/cli-kit/sound"

const soundFailed = "não foi possível reproduzir o som"

// Player toca os sons. Só a goroutine da ferramenta o usa.
type Player = kit.Player

// Options é o que uma ferramenta entrega para ter som. FailureMessage é
// preenchida por New.
type Options = kit.Options

// New cria o tocador.
func New(opts Options) *Player {
	return kit.New(withFailureMessage(opts))
}

func withFailureMessage(opts Options) Options {
	opts.FailureMessage = soundFailed
	return opts
}
