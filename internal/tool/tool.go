// Package tool define o que o `tools` precisa saber de cada ferramenta.
package tool

import (
	"context"
	"io"

	"github.com/gdamore/tcell/v3"

	"github.com/hatus/tools-cli/internal/config"
)

// Env é o que o `tools` entrega a uma ferramenta.
type Env struct {
	Stdin          io.Reader
	Stdout, Stderr io.Writer
	Config         config.Values
	// SaveConfig grava no <ferramenta>.yaml as chaves mudadas pela pessoa. nil: a
	// configuração é só leitura.
	SaveConfig func(changes config.Values) error
	// Warn guarda um aviso para o stderr, depois de fechar a tela: com ela aberta o
	// texto se perderia.
	Warn func(string)
	// SoundDir é onde estão os .wav; vazio: só o sino do terminal.
	SoundDir string
	// DataDir é onde uma ferramenta guarda dados próprios; vazio: nada é gravado.
	DataDir string
	// OnScreen abre o terminal em tela cheia, roda action e o fecha, também se
	// action entrar em pânico. Devolve o código de saída: 0, 1 se não deu para
	// abrir, ou 128+n se o sinal n encerrou a ferramenta. Ferramenta que só usa
	// stdin e stdout não a chama.
	OnScreen func(action func(screen tcell.Screen)) int
}

// Tool é uma ferramenta do registro. Name casa com ^[a-z0-9][a-z0-9-]*$, não pode
// ser um subcomando do `tools`, e Description cabe numa linha.
type Tool struct {
	Name        string
	Description string
	Schema      []config.Field
	// Run executa a ferramenta com os argumentos que vieram depois do nome e
	// devolve o código de saída.
	Run func(ctx context.Context, env Env, args []string) int
}
