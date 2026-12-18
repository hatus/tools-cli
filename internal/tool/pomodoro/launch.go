package pomodoro

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// processDeps são as dependências que os testes trocam.
type processDeps struct {
	lookPath func(name string) (string, error)
	// start abre o comando e devolve a função que espera por ele.
	start func(argv []string) (wait func() error, err error)
}

func systemProcess() processDeps { return processDeps{lookPath: exec.LookPath, start: startProcess} }

func startProcess(argv []string) (func() error, error) {
	cmd := exec.Command(argv[0], argv[1:]...) // sem saída: vai para /dev/null
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd.Wait, nil
}

// launcher abre programas sem esperar por eles. Uma falha vira um aviso, um só, e
// o relógio segue. Só a goroutine do laço o usa.
type launcher struct {
	deps      processDeps
	warn      func(string)
	message   string // o começo do aviso de falha
	failures  chan error
	hasWarned bool
}

func newLauncher(message string, warn func(string), deps processDeps) *launcher {
	return &launcher{deps: deps, warn: warn, message: message, failures: make(chan error, 1)}
}

// run executa argv, com os argumentos separados, sem passar por um shell.
func (l *launcher) run(argv []string) {
	l.report()
	program := argv[0]
	path, err := l.deps.lookPath(expandHome(program))
	if err != nil {
		l.fail(fmt.Errorf("%s: %w", program, err))
		return
	}
	argv[0] = path
	wait, err := l.deps.start(argv)
	if err != nil {
		l.fail(fmt.Errorf("%s: %w", program, err))
		return
	}
	go func() {
		if err := wait(); err != nil {
			select {
			case l.failures <- fmt.Errorf("%s: %w", program, err):
			default:
			}
		}
	}()
}

// report avisa de uma falha que uma execução anterior tenha deixado.
func (l *launcher) report() {
	select {
	case err := <-l.failures:
		l.fail(err)
	default:
	}
}

func (l *launcher) fail(err error) {
	if !l.hasWarned {
		l.warn(l.message + ": " + err.Error())
		l.hasWarned = true
	}
}

// expandHome troca o ~/ do começo pela pasta da pessoa: sem shell, ninguém mais o
// faria.
func expandHome(path string) string {
	rest, isHome := strings.CutPrefix(path, "~/")
	if !isHome {
		return path
	}
	return filepath.Join(os.Getenv("HOME"), rest)
}
