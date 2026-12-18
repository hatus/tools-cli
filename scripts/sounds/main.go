// Command sounds sintetiza os alarmes e os sons de foco em WAV (PCM de 16 bits, mono).
// A conta é toda em inteiros: o mesmo arquivo sai em qualquer máquina.
//
// Uso: go run ./scripts/sounds <dir>   (make sounds)
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/hatus/tools-cli/internal/sound"
)

const (
	sampleRate     = 22050
	bytesPerSample = 2
	attackSamples  = sampleRate * 4 / 1000  // evita o estalo no começo da nota
	releaseSamples = sampleRate * 25 / 1000 // e no fim
	squareLevel    = 7000                   // a quadrada soa mais forte que a triangular
	triangleLevel  = 15000
)

const (
	glideAttack  = sampleRate * 2 / 1000
	glideRelease = sampleRate * 6 / 1000
)

// glide é um tom triangular que desliza de from a to Hz enquanto some; decay é o
// expoente do sumiço (1 é linear).
type glide struct{ from, to, millis, level, decay int }

// layer é um trecho que começa em atMillis dentro de um som.
type layer struct {
	atMillis int
	samples  []int16
}

type shape int

const (
	square shape = iota
	triangle
)

// note é uma nota: freq em Hz (0 é silêncio) e duração em milissegundos.
type note struct{ freq, ms int }

type effect struct {
	shape shape
	notes []note
}

// strike é uma batida de sino: a fundamental e dois parciais que somem juntos.
func strike(atMillis, freq, millis, level int) []layer {
	partials := []glide{
		{from: freq, to: freq, millis: millis, level: level, decay: 3},
		{from: freq * 2, to: freq * 2, millis: millis, level: level / 2, decay: 4},
		{from: freq * 12 / 5, to: freq * 12 / 5, millis: millis, level: level / 4, decay: 5},
	}
	layers := make([]layer, len(partials))
	for i, partial := range partials {
		layers[i] = layer{atMillis, partial.samples()}
	}
	return layers
}

func bell() []int16 {
	return mix(append(strike(0, 880, 900, 13000), strike(550, 880, 1200, 13000)...))
}

func digital() []int16 {
	var notes []note
	for range 2 {
		for range 4 {
			notes = append(notes, note{1568, 80}, note{0, 60})
		}
		notes = append(notes, note{0, 240})
	}
	return synthesize(effect{square, notes})
}

// kitchen é a campainha de um timer mecânico: duas notas alternadas bem rápido.
func kitchen() []int16 {
	var notes []note
	for range 28 {
		notes = append(notes, note{2093, 25}, note{1865, 25})
	}
	return synthesize(effect{triangle, notes})
}

func wood() []int16 {
	knock := glide{from: 620, to: 420, millis: 110, level: 24000, decay: 3}.samples()
	return mix([]layer{{0, knock}, {180, knock}, {600, knock}, {780, knock}})
}

func bird() []int16 {
	chirp := glide{from: 2200, to: 3400, millis: 90, level: 14000, decay: 1}.samples()
	trill := glide{from: 3200, to: 2400, millis: 140, level: 14000, decay: 1}.samples()
	var layers []layer
	for _, start := range []int{0, 700} {
		layers = append(layers, layer{start, chirp}, layer{start + 120, chirp}, layer{start + 260, trill})
	}
	return mix(layers)
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "uso: sounds <dir>")
		os.Exit(2)
	}
	if err := write(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "sounds:", err)
		os.Exit(1)
	}
}

func write(dir string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	for name, samples := range render() {
		data, err := encode(samples)
		if err != nil {
			return err
		}
		path := filepath.Join(dir, string(name)+".wav")
		if err := os.WriteFile(path, data, 0o644); err != nil { //nolint:gosec // asset público do repo
			return err
		}
	}
	return nil
}

// render são as amostras de todos os sons.
func render() map[sound.Effect][]int16 {
	return map[sound.Effect][]int16{
		sound.Alarm(sound.Bell):     bell(),
		sound.Alarm(sound.Digital):  digital(),
		sound.Alarm(sound.Kitchen):  kitchen(),
		sound.Alarm(sound.Wood):     wood(),
		sound.Alarm(sound.Bird):     bird(),
		sound.Focus(sound.TickFast): ticking(500),
		sound.Focus(sound.TickSlow): ticking(1000),
		sound.Focus(sound.White):    white(),
		sound.Focus(sound.Brown):    brown(),
	}
}

func (g glide) samples() []int16 {
	samples := make([]int16, sampleRate*g.millis/1000)
	total, phase := len(samples), 0
	for i := range samples {
		phase = (phase + g.from + (g.to-g.from)*i/total) % sampleRate
		left, whole := 1, 1
		for range g.decay {
			left, whole = left*(total-i), whole*total
		}
		value := triangleWave(phase, g.level) * left / whole
		gain := envelope(i, total, glideAttack, glideRelease)
		samples[i] = int16(value * gain / glideRelease) //nolint:gosec // |value| <= g.level
	}
	return samples
}

// mix soma os trechos, cortando o que passar do limite de 16 bits.
func mix(layers []layer) []int16 {
	var sum []int
	for _, part := range layers {
		start := sampleRate * part.atMillis / 1000
		if end := start + len(part.samples); end > len(sum) {
			sum = append(sum, make([]int, end-len(sum))...)
		}
		for i, value := range part.samples {
			sum[start+i] += int(value)
		}
	}
	samples := make([]int16, len(sum))
	for i, value := range sum {
		samples[i] = int16(max(math.MinInt16, min(math.MaxInt16, value))) //nolint:gosec // limitado acima
	}
	return samples
}

func synthesize(sfx effect) []int16 {
	var samples []int16
	for _, tone := range sfx.notes {
		total := sampleRate * tone.ms / 1000
		for i := range total {
			value := oscillate(sfx.shape, i*tone.freq%sampleRate)
			samples = append(samples, int16(value*envelope(i, total, attackSamples, releaseSamples)/releaseSamples)) //nolint:gosec // |value| <= triangleLevel
		}
	}
	return samples
}

// oscillate é o valor da onda na fase phase, de 0 a sampleRate-1. A fase 0 vale
// 0 em qualquer nota: a de freq 0 (silêncio) não sai dela e fica muda; as outras
// passam por ela e ganham uma amostra zerada.
func oscillate(form shape, phase int) int {
	if phase == 0 {
		return 0
	}
	if form == triangle {
		return triangleWave(phase, triangleLevel)
	}
	if phase < sampleRate/2 {
		return squareLevel
	}
	return -squareLevel
}

// triangleWave é a onda triangular de amplitude level na fase phase.
func triangleWave(phase, level int) int {
	rise := 4 * level * phase / sampleRate
	if rise > 2*level {
		rise = 4*level - rise
	}
	return rise - level
}

// envelope é o ganho da amostra i, de 0 a release: sobe nas primeiras attack
// amostras e desce nas últimas release.
func envelope(i, total, attack, release int) int {
	return min(i*release/attack, total-i, release)
}

// encode monta o arquivo WAV.
func encode(samples []int16) ([]byte, error) {
	dataSize := len(samples) * bytesPerSample
	header := []any{
		[]byte("RIFF"), uint32(36 + dataSize), []byte("WAVE"), //nolint:gosec // poucos KB
		[]byte("fmt "), uint32(16), uint16(1), uint16(1), // PCM, mono
		uint32(sampleRate), uint32(sampleRate * bytesPerSample), uint16(bytesPerSample), uint16(8 * bytesPerSample),
		[]byte("data"), uint32(dataSize), samples, //nolint:gosec // poucos KB
	}
	var out bytes.Buffer
	for _, field := range header {
		if err := binary.Write(&out, binary.LittleEndian, field); err != nil {
			return nil, err
		}
	}
	return out.Bytes(), nil
}
