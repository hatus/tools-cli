package pomodoro

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// historyFile é o arquivo do histórico no diretório de dados: um JSON por linha,
// um por foco terminado.
const historyFile = "pomodoro-history.jsonl"

const historyFailed = "não foi possível gravar o histórico"

// entry é um foco terminado.
type entry struct {
	End     time.Time `json:"end"`
	Minutes int       `json:"minutes"`
}

// history são os focos terminados, na memória e, se há caminho, no arquivo.
type history struct {
	path      string // vazio: só na memória
	entries   []entry
	warn      func(string)
	hasWarned bool
}

// loadHistory lê o histórico de dir; dir vazio não lê nem grava nada. Linha que
// não se entende é ignorada, com um aviso.
func loadHistory(dir string, warn func(string)) *history {
	loaded := &history{warn: warn}
	if dir == "" {
		return loaded
	}
	loaded.path = filepath.Join(dir, historyFile)
	data, err := os.ReadFile(loaded.path)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			warn(fmt.Sprintf("não foi possível ler o histórico: %v", err))
		}
		return loaded
	}
	ignored := 0
	for line := range bytes.Lines(data) {
		var parsed entry
		switch {
		case len(bytes.TrimSpace(line)) == 0:
		case json.Unmarshal(line, &parsed) != nil, parsed.End.IsZero(), parsed.Minutes <= 0:
			ignored++
		default:
			loaded.entries = append(loaded.entries, parsed)
		}
	}
	if ignored > 0 {
		warn(fmt.Sprintf("%s: %d linha(s) inválida(s) ignorada(s)", loaded.path, ignored))
	}
	return loaded
}

// add soma um foco. Uma falha de gravação vira um aviso, um só.
func (h *history) add(done entry) {
	h.entries = append(h.entries, done)
	if h.path == "" {
		return
	}
	if err := appendEntry(h.path, done); err != nil && !h.hasWarned {
		h.warn(historyFailed + ": " + err.Error())
		h.hasWarned = true
	}
}

// appendEntry acrescenta a linha numa escrita só: dois relógios abertos não
// misturam as linhas.
func appendEntry(path string, done entry) (err error) {
	line, err := json.Marshal(done)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	isCut, err := endsMidLine(file)
	if err != nil {
		return err
	}
	if isCut { // sem a quebra, este foco se perderia junto com a linha cortada
		line = append([]byte{'\n'}, line...)
	}
	_, err = file.Write(append(line, '\n'))
	return err
}

// endsMidLine diz se o arquivo termina no meio de uma linha.
func endsMidLine(file *os.File) (bool, error) {
	info, err := file.Stat()
	if err != nil || info.Size() == 0 {
		return false, err
	}
	last := make([]byte, 1)
	if _, err := file.ReadAt(last, info.Size()-1); err != nil {
		return false, err
	}
	return last[0] != '\n', nil
}
