package sound

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFailureMessageIsSet(t *testing.T) {
	got := withFailureMessage(Options{Volume: 30})
	if got.FailureMessage != soundFailed || got.Volume != 30 {
		t.Errorf("opções: %+v", got)
	}
}

// duration confere que o arquivo versionado em sounds/ é um WAV e diz quanto dura.
func duration(t *testing.T, effect Effect) time.Duration {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "sounds", string(effect)+".wav"))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) <= 44 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		t.Fatalf("%s não é um WAV", effect)
	}
	if size := binary.LittleEndian.Uint32(data[4:8]); int(size) != len(data)-8 {
		t.Errorf("%s: tamanho no cabeçalho = %d, arquivo tem %d", effect, size, len(data))
	}
	// cabeçalho de 44 bytes; o byte rate do fmt fica em 28
	rate := binary.LittleEndian.Uint32(data[28:32])
	return time.Duration(len(data)-44) * time.Second / time.Duration(rate)
}

// Um alarme acaba antes da repetição; um som de foco cobre o intervalo até
// recomeçar.
func TestVersionedFiles(t *testing.T) {
	for _, effect := range AlarmEffects() {
		if length := duration(t, effect); length >= AlarmPeriod {
			t.Errorf("%s dura %v, mais que o intervalo de repetição", effect, length)
		}
	}
	for _, name := range FocusSounds() {
		if length := duration(t, Focus(name)); length < FocusPeriod || length > FocusPeriod+time.Second {
			t.Errorf("%s dura %v", name, length)
		}
	}
}
