// Comando tools: o menu e as ferramentas de terminal do tools-cli.
//
//	tools                      menu próprio (TUI)
//	tools <nome> [argumentos]  executa a ferramenta
//	tools list                 nome<TAB>descrição, uma ferramenta por linha
//	tools --version            versão
//	tools -h                   ajuda
//
// Ambiente: TOOLS_CLI_CONF sobrepõe o diretório da config; TOOLS_CLI_SOUNDS, o
// dos sons; XDG_DATA_HOME, a base dos dados (o histórico do pomodoro). Saída: 0
// ok, 1 erro, 2 uso errado ou ferramenta desconhecida, 128+n se um sinal n
// encerrou a tela.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/gdamore/tcell/v3"
	"golang.org/x/term"
)

// version é preenchida no release com -ldflags "-X main.version=...".
var version = "dev"

const help = `uso: tools [comando]

  tools                      menu
  tools <nome> [argumentos]  executa a ferramenta (veja ` + "`tools list`" + `)
  tools list                 ferramentas: nome<TAB>descrição
  tools --version            versão
  tools -h                   esta ajuda
`

// app é o que os comandos usam do mundo de fora. Os testes trocam o terminal.
type app struct {
	ctx          context.Context
	signalCode   func() int // 128+n do sinal que cancelou ctx
	watchSignals func()     // passa a capturar os sinais; chamada ao abrir a tela
	stdin        io.Reader
	stdout       io.Writer
	stderr       io.Writer
	tools        registry
	isTTY        func() bool
	openScreen   func() (tcell.Screen, error)

	warnings []string // avisos da ferramenta, impressos com a tela fechada
	outErr   error    // o primeiro erro ao escrever no stdout
}

func main() {
	ctx, signalCode, watchSignals := notifySignals()
	application := &app{
		ctx: ctx, signalCode: signalCode, watchSignals: watchSignals,
		stdin: os.Stdin, stdout: os.Stdout, stderr: os.Stderr,
		tools:      newRegistry(builtinTools()...),
		isTTY:      stdinAndStdoutAreTerminals,
		openScreen: openScreen,
	}
	os.Exit(application.run(os.Args[1:]))
}

// notifySignals devolve um contexto que o primeiro SIGINT, SIGTERM ou SIGHUP
// cancela, o código desse sinal e a função que começa a captura. Até ela ser
// chamada o sinal mata o processo: uma ferramenta sem tela, parada na leitura do
// stdin, precisa obedecer ao Ctrl+C.
func notifySignals() (context.Context, func() int, func()) {
	ctx, cancel := context.WithCancel(context.Background())
	signals := make(chan os.Signal, 1)
	var first atomic.Int32
	watch := sync.OnceFunc(func() {
		signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
		go func() {
			for sig := range signals {
				if number, ok := sig.(syscall.Signal); ok && first.CompareAndSwap(0, int32(number)) {
					cancel()
				}
			}
		}()
	})
	return ctx, func() int { return 128 + int(first.Load()) }, watch
}

func stdinAndStdoutAreTerminals() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

// screenOptions vale para a tela real e para a dos testes: o tcell descarta os
// caracteres de controle do texto desenhado.
var screenOptions = []tcell.TerminfoScreenOption{tcell.OptSanitizeContent(true)}

func openScreen() (tcell.Screen, error) {
	screen, err := tcell.NewScreen(screenOptions...)
	if err != nil {
		return nil, err
	}
	if err := screen.Init(); err != nil {
		return nil, err
	}
	return screen, nil
}

// Write escreve no stdout e guarda o primeiro erro: run o devolve como falha, e
// uma saída truncada (disco cheio) não sai com 0.
func (a *app) Write(data []byte) (int, error) {
	written, err := a.stdout.Write(data)
	if err != nil && a.outErr == nil {
		a.outErr = err
	}
	return written, err
}

func (a *app) out(text string) { _, _ = io.WriteString(a, text) }

// unsafeInMessage são os caracteres de controle fora TAB e quebra de linha.
var unsafeInMessage = regexp.MustCompile(`[\x00-\x08\x0b-\x1f\x7f-\x9f]+`)

// say escreve uma mensagem do tools no stderr. Os erros citam texto de fora (a
// config, os argumentos): nada de escape no terminal.
func (a *app) say(format string, args ...any) {
	message := unsafeInMessage.ReplaceAllString(fmt.Sprintf(format, args...), " ")
	_, _ = io.WriteString(a.stderr, "tools: "+message+"\n")
}

// fail escreve o erro no stderr e devolve o código de saída.
func (a *app) fail(code int, format string, args ...any) int {
	a.say(format, args...)
	return code
}

func (a *app) run(args []string) (code int) {
	defer func() {
		if a.outErr != nil && code == 0 {
			code = a.fail(1, "erro ao escrever a saída: %v", a.outErr)
		}
	}()
	if len(args) == 0 {
		return a.menu()
	}
	name, rest := args[0], args[1:]
	if command, ok := commands[name]; ok {
		return command(a, rest)
	}
	if strings.HasPrefix(name, "-") {
		return a.fail(2, "opção desconhecida: %s\n%s", name, help)
	}
	found, ok := a.tools.find(name)
	if !ok {
		return a.fail(2, "ferramenta desconhecida: %s (veja `tools list`)", name)
	}
	return a.runTool(found, rest)
}

// commands são os subcomandos do `tools`. Um novo entra aqui, no texto de help e
// em reserved.
var commands = map[string]func(a *app, args []string) int{
	"-h":        (*app).showHelp,
	"--help":    (*app).showHelp,
	"help":      (*app).showHelp,
	"--version": (*app).showVersion,
	"list":      (*app).list,
}

func (a *app) showHelp([]string) int {
	a.out(help)
	return 0
}

func (a *app) showVersion(args []string) int {
	if len(args) > 0 {
		return a.fail(2, "uso: tools --version")
	}
	a.out("tools " + version + "\n")
	return 0
}

// list é o `tools list`.
func (a *app) list(args []string) int {
	if len(args) > 0 {
		return a.fail(2, "uso: tools list")
	}
	a.out(a.tools.list())
	return 0
}
