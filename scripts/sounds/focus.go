package main

import (
	"math"
	"time"

	"github.com/hatus/tools-cli/internal/sound"
)

const (
	periodSamples = sampleRate * int(sound.FocusPeriod/time.Second)
	// os ruídos sobram fade além do período: o fim de um toca por cima do começo
	// do seguinte, sem emenda
	fadeSamples = sampleRate / 5
	noiseSeed   = 0x2545f491
	whiteLevel  = 3500
	brownLevel  = 16000 // antes de integrar
	brownLeak   = 64
	brownStep   = 8
)

// random é um xorshift de 32 bits: semente fixa, para o mesmo arquivo sair em
// qualquer máquina.
type random uint32

// sample é um valor uniforme entre -level e level.
func (r *random) sample(level int) int {
	state := uint32(*r)
	state ^= state << 13
	state ^= state >> 17
	state ^= state << 5
	*r = random(state)
	return int(state%uint32(2*level+1)) - level //nolint:gosec // level é uma constante pequena
}

// crossfade faz o começo subir e o fim descer com potência constante.
func crossfade(samples []int16) []int16 {
	for i := range fadeSamples {
		gain := math.Sqrt(float64(i) / float64(fadeSamples))
		last := len(samples) - 1 - i
		samples[i] = int16(float64(samples[i]) * gain)
		samples[last] = int16(float64(samples[last]) * gain)
	}
	return samples
}

func white() []int16 {
	source := random(noiseSeed)
	samples := make([]int16, periodSamples+fadeSamples)
	for i := range samples {
		samples[i] = int16(source.sample(whiteLevel)) //nolint:gosec // |valor| <= whiteLevel
	}
	return crossfade(samples)
}

// brown é o ruído branco integrado, com um vazamento para não sair da faixa.
func brown() []int16 {
	source := random(noiseSeed)
	samples := make([]int16, periodSamples+fadeSamples)
	value := 0
	for i := range samples {
		value += source.sample(brownLevel)/brownStep - value/brownLeak
		samples[i] = int16(max(math.MinInt16, min(math.MaxInt16, value))) //nolint:gosec // limitado acima
	}
	return crossfade(samples)
}

// ticking é um estalo a cada every milissegundos, durante um período.
func ticking(every int) []int16 {
	click := glide{from: 1900, to: 1300, millis: 30, level: 9000, decay: 3}.samples()
	var layers []layer
	for at := 0; at < int(sound.FocusPeriod/time.Millisecond); at += every {
		layers = append(layers, layer{at, click})
	}
	samples := mix(layers)
	return append(samples, make([]int16, periodSamples-len(samples))...)
}
