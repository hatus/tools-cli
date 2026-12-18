// Package sound toca os sons das ferramentas com o player do sistema; sem ele ou sem o
// arquivo, toca o sino do terminal.
package sound

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

const soundFailed = "não foi possível reproduzir o som"

// job é um som em andamento. Uma goroutine só dele espera o processo, grava o
// resultado em err e fecha done; ela não toca no estado da ferramenta.
type job struct {
	process process
	err     error
	done    chan struct{}
}

// Options é o que uma ferramenta entrega para ter som.
type Options struct {
	Volume int          // de 0 (mudo) a 100
	Dir    string       // onde estão os .wav; vazio: só o sino
	Beep   func()       // toca o sino do terminal
	Warn   func(string) // recebe o aviso de falha, no máximo um
}

// deps são as dependências que os testes trocam.
type deps struct {
	goos     string
	lookPath func(name string) (string, error)
	start    func(argv []string) (process, error)
}

// Player toca os sons. Só a goroutine da ferramenta o usa.
type Player struct {
	volume    int
	dir       string
	argv      []string // o programa que toca; nil: só o sino
	start     func(argv []string) (process, error)
	beep      func()
	warn      func(string)
	hasWarned bool
	jobs      []*job
}

// New cria o tocador.
func New(opts Options) *Player {
	return newPlayer(opts, deps{goos: runtime.GOOS, lookPath: exec.LookPath, start: startCommand})
}

func newPlayer(opts Options, dependencies deps) *Player {
	return &Player{
		volume: opts.Volume,
		dir:    opts.Dir,
		argv:   findPlayer(dependencies.goos, dependencies.lookPath),
		start:  dependencies.start,
		beep:   opts.Beep,
		warn:   opts.Warn,
	}
}

// SetVolume muda o volume dos próximos sons; 0 emudece.
func (p *Player) SetVolume(percent int) { p.volume = percent }

// Play toca o som, sem esperar.
func (p *Player) Play(effect Effect) {
	if p.volume <= 0 {
		return
	}
	p.reap()
	if !p.spawn(effect) {
		p.beep()
	}
}

// spawn abre o player com o arquivo do som e diz se conseguiu.
func (p *Player) spawn(effect Effect) bool {
	if p.argv == nil || p.dir == "" {
		return false
	}
	file := filepath.Join(p.dir, string(effect)+".wav")
	if _, err := os.Stat(file); err != nil {
		return false
	}
	argv := append(p.argv[:len(p.argv):len(p.argv)], volumeArgs(p.argv[0], p.volume)...)
	running, err := p.start(append(argv, file))
	if err != nil {
		return false
	}
	playing := &job{process: running, done: make(chan struct{})}
	go func() {
		playing.err = running.Wait()
		close(playing.done)
	}()
	p.jobs = append(p.jobs, playing)
	return true
}

// reap recolhe os sons que já terminaram, sem esperar pelos outros.
func (p *Player) reap() {
	var pending []*job
	for _, playing := range p.jobs {
		select {
		case <-playing.done:
			p.report(playing.err)
		default:
			pending = append(pending, playing)
		}
	}
	p.jobs = pending
}

// report avisa da falha, uma vez, e desiste do player: um que abre e falha (sem
// sessão de áudio) deixaria tudo mudo; dali em diante toca o sino.
func (p *Player) report(err error) {
	if err == nil {
		return
	}
	p.argv = nil
	if !p.hasWarned {
		p.warn(soundFailed)
		p.hasWarned = true
	}
}

// Stop encerra já o que estiver tocando; o Player segue valendo.
func (p *Player) Stop() { p.Finish(0) }

// Finish espera os sons terminarem por até grace; o que sobrar (player travado)
// é encerrado sem aviso de falha: morto à força, ele sai com erro.
func (p *Player) Finish(grace time.Duration) {
	timeout := time.After(grace)
	for len(p.jobs) > 0 {
		select {
		case <-p.jobs[0].done:
			p.report(p.jobs[0].err)
			p.jobs = p.jobs[1:]
		case <-timeout:
			for _, playing := range p.jobs {
				_ = playing.process.Terminate()
				<-playing.done
			}
			p.jobs = nil
		}
	}
}
