package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"

	"github.com/hatus/tools-cli/internal/config"
	"github.com/hatus/tools-cli/internal/snapshot"
	"github.com/hatus/tools-cli/internal/tool"
)

// rig é uma instalação temporária, sem tty, com ferramentas de mentira.
type rig struct {
	t        *testing.T
	app      *app
	out      *bytes.Buffer
	err      *bytes.Buffer
	terms    chan vt.MockTerm // o terminal simulado de cada tela aberta
	watched  int              // vezes que o app pediu para capturar sinais
	received []string         // argumentos que a ferramenta "eco" recebeu
}

func newRig(t *testing.T, extra ...tool.Tool) *rig {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TOOLS_CLI_SOUNDS", filepath.Join(dir, "sounds")) // vazio: nada toca
	t.Setenv("TOOLS_CLI_CONF", filepath.Join(dir, "conf"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(dir, "data"))
	testRig := &rig{t: t, out: &bytes.Buffer{}, err: &bytes.Buffer{}}
	echo := tool.Tool{
		Name: "eco", Description: "repete o stdin",
		Run: func(_ context.Context, env tool.Env, args []string) int {
			testRig.received = args
			_, _ = io.Copy(env.Stdout, env.Stdin)
			return 7
		},
	}
	testRig.app = &app{
		ctx:          context.Background(),
		signalCode:   func() int { return 143 },
		watchSignals: func() { testRig.watched++ },
		stdin:        strings.NewReader("linha\n"),
		stdout:       testRig.out, stderr: testRig.err,
		tools: newRegistry(append([]tool.Tool{echo}, extra...)...),
		isTTY: func() bool { return false },
	}
	return testRig
}

// withTerminal dá ao rig um terminal simulado de 80x24.
func (r *rig) withTerminal() {
	r.t.Helper()
	r.app.isTTY = func() bool { return true }
	r.terms = make(chan vt.MockTerm, 4)
	r.app.openScreen = func() (tcell.Screen, error) {
		term := vt.NewMockTerm(vt.MockOptSize{X: 80, Y: 24})
		screen, err := tcell.NewTerminfoScreenFromTty(term, screenOptions...)
		if err != nil {
			return nil, err
		}
		if err := screen.Init(); err != nil {
			return nil, err
		}
		r.terms <- term // só depois do Init: o emulador não aceita teclas antes
		return screen, nil
	}
}

func (r *rig) run(args ...string) int {
	r.t.Helper()
	r.out.Reset()
	r.err.Reset()
	return r.app.run(args)
}

func (r *rig) expect(code, want int) {
	r.t.Helper()
	if code != want {
		r.t.Errorf("saiu com %d, esperava %d (stdout %q, stderr %q)", code, want, r.out, r.err)
	}
}

func waitForText(t *testing.T, term vt.MockTerm, want string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		var shown strings.Builder
		for y := range 24 {
			for x := range 80 {
				shown.WriteString(term.GetCell(vt.Coord{X: vt.Col(x), Y: vt.Row(y)}).C)
			}
		}
		if strings.Contains(shown.String(), want) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("não apareceu %q", want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// screenTool é uma ferramenta que abre a tela e roda action.
func screenTool(action func(env tool.Env, screen tcell.Screen)) tool.Tool {
	return tool.Tool{
		Name: "tela", Description: "usa a tela",
		Schema: []config.Field{{Key: "n", Kind: config.Int, Default: 1, Min: 0, Max: 9}},
		Run: func(_ context.Context, env tool.Env, _ []string) int {
			return env.OnScreen(func(screen tcell.Screen) { action(env, screen) })
		},
	}
}

// Sem tty, uma ferramenta sem tela lê o stdin, escreve no stdout e devolve o código.
func TestToolWithoutScreenUsesPipes(t *testing.T) {
	testRig := newRig(t)
	testRig.expect(testRig.run("eco", "50", "-x"), 7)
	if testRig.out.String() != "linha\n" || !slices.Equal(testRig.received, []string{"50", "-x"}) {
		t.Errorf("stdout %q, argumentos %v", testRig.out, testRig.received)
	}
	if testRig.watched != 0 {
		t.Error("capturou sinais sem abrir tela: o Ctrl+C deixaria de matar a leitura")
	}
}

type fullDisk struct{}

func (fullDisk) Write([]byte) (int, error) { return 0, errors.New("disco cheio") }

func TestWriteFailureIsAnError(t *testing.T) {
	testRig := newRig(t)
	testRig.app.stdout = fullDisk{}
	testRig.expect(testRig.run("list"), 1)
}

func TestCommandsAndUsageErrors(t *testing.T) {
	cases := []struct {
		args      []string
		code      int
		out, fail string
	}{
		{[]string{"list"}, 0, "eco\trepete o stdin\n", ""},
		{[]string{"--version"}, 0, "tools dev\n", ""},
		{[]string{"-h"}, 0, "uso: tools", ""},
		{[]string{"list", "x"}, 2, "", "uso: tools list"},
		{[]string{"--nada"}, 2, "", "opção desconhecida"},
		{[]string{"nada"}, 2, "", "ferramenta desconhecida: nada"},
	}
	for _, tc := range cases {
		testRig := newRig(t)
		testRig.expect(testRig.run(tc.args...), tc.code)
		if !strings.Contains(testRig.out.String(), tc.out) || !strings.Contains(testRig.err.String(), tc.fail) {
			t.Errorf("%v: stdout %q, stderr %q", tc.args, testRig.out, testRig.err)
		}
	}
}

func TestScreenToolWithoutTerminal(t *testing.T) {
	testRig := newRig(t, screenTool(func(tool.Env, tcell.Screen) { t.Error("abriu a tela sem tty") }))
	testRig.expect(testRig.run("tela"), 1)
}

// Os avisos da config e da ferramenta saem só depois de a tela fechar.
func TestWarningsAfterScreenCloses(t *testing.T) {
	var testRig *rig
	testRig = newRig(t, screenTool(func(env tool.Env, _ tcell.Screen) {
		env.Warn("de dentro\x1b[2J")
		if testRig.err.Len() != 0 {
			t.Errorf("escreveu no stderr com a tela aberta: %q", testRig.err)
		}
	}))
	testRig.withTerminal()
	conf := config.Dir()
	if err := os.MkdirAll(conf, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(conf, "tela.yaml"), []byte("n: 99\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	testRig.expect(testRig.run("tela"), 0)
	got := testRig.err.String()
	if !strings.Contains(got, "valor inválido em 'n'") || !strings.Contains(got, "tools: de dentro [2J") {
		t.Errorf("stderr: %q", got)
	}
}

func TestPanicRestoresScreen(t *testing.T) {
	testRig := newRig(t, screenTool(func(env tool.Env, _ tcell.Screen) {
		env.Warn("antes do pânico")
		panic("quebrou")
	}))
	testRig.withTerminal()
	defer func() {
		if recover() == nil {
			t.Error("o pânico sumiu")
		}
		// o aviso só é escrito no mesmo defer que chama o Fini
		if !strings.Contains(testRig.err.String(), "antes do pânico") {
			t.Errorf("a tela não foi fechada: %q", testRig.err)
		}
	}()
	testRig.run("tela")
}

func TestSignalEndsToolWithCode(t *testing.T) {
	testRig := newRig(t, screenTool(func(tool.Env, tcell.Screen) {}))
	testRig.withTerminal()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	testRig.app.ctx = ctx
	testRig.expect(testRig.run("tela"), 143)
	testRig.expect(testRig.run(), 143)
	if testRig.watched == 0 {
		t.Error("abriu a tela sem capturar sinais")
	}
}

func TestMenuRunsAToolAndComesBack(t *testing.T) {
	ran := make(chan struct{}, 1)
	testRig := newRig(t, screenTool(func(tool.Env, tcell.Screen) { ran <- struct{}{} }))
	testRig.withTerminal()
	done := make(chan int)
	go func() { done <- testRig.run() }()
	term := <-testRig.terms
	waitForText(t, term, "escolhe")
	term.SendRaw([]byte("2")) // a segunda em ordem de nome: tela
	<-ran
	<-testRig.terms // a tela da ferramenta
	term = <-testRig.terms
	waitForText(t, term, "escolhe")
	term.SendRaw([]byte("q"))
	select {
	case code := <-done:
		testRig.expect(code, 0)
	case <-time.After(5 * time.Second):
		t.Fatal("o menu não fechou")
	}
}

// A tela descarta os caracteres de controle do texto que as ferramentas desenham.
func TestScreenDropsControlChars(t *testing.T) {
	snapshot.Env(t)
	screen, err := tcell.NewTerminfoScreenFromTty(vt.NewMockTerm(vt.MockOptSize{X: 80, Y: 24}), screenOptions...)
	if err != nil {
		t.Fatal(err)
	}
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.PutStr(0, 0, "\x1bá")
	if got, _, _ := screen.Get(0, 0); got != "á" {
		t.Errorf("célula = %q, esperava %q", got, "á")
	}
}
