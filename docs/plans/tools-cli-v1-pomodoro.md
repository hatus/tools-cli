# Plano: tools-cli v1 com pomodoro

> Documento histórico (nota de 2027-01-02): registra como a v1 foi planejada. A
> cópia de pacotes entre repositórios que ele descreve não vale mais: o código
> compartilhado vem dos módulos do `go-libs`. A arquitetura atual está no `AGENTS.md`.

Projeto/raiz: `tools-cli`, em `~/Repositories/tools-cli`. Os caminhos deste plano são relativos a essa raiz, salvo os que começam por `games-cli:`, relativos a `~/Repositories/games-cli`.

Base conhecida: repositório novo. No início da implementação, o repositório já existia com 2 commits (`README.md` e este documento), sem `go.mod`. A base da cópia é o `games-cli` em `origin/main`, revisão `cfaa209` (v0.5.0). O clone local pode estar em `989579b`, um commit atrás; a diferença é só `CHANGELOG.md` e `.release-please-manifest.json`, então serve igualmente para a cópia.

Completude: P1 a P8 e P10 decididas. Só P9 segue aberta (antes do primeiro release).

Aprovação: a pessoa aprovou D1 a D11 e as respostas da seção 12.

## 1. Objetivo

Criar o `tools-cli`: um repositório de ferramentas de CLI/TUI em Go, úteis no dia a dia, com a mesma abordagem do `games-cli`. As ferramentas compartilham código entre si e saem num único binário. A primeira ferramenta é um relógio de pomodoro.

## 2. Contexto e arquitetura atual

O `games-cli` (módulo `github.com/hatus/games-cli`, Go 1.27.4) é a referência e a origem da cópia. Ele traz:

- um binário estático (`games`) para macOS e Linux, amd64 e arm64, sem CGO;
- `tcell/v3` para o terminal, `go.yaml.in/yaml/v3` para a config e `golang.org/x/term` para detectar tty. A CLI usa só a biblioteca padrão, sem cobra;
- um dispatcher em `cmd/games/` e um registro explícito em `registry.go`;
- pacotes comuns em `internal/`;
- `install.sh` com conferência de sha256, CI, release-please e goreleaser;
- convenções de código em `AGENTS.md`, com parte delas verificada por `.golangci.yml`.

Fatos do código que afetam a cópia:

- **Contrato atual.** O `games` abre a tela e a entrega ao jogo: `Play(ctx, screen, env) (gone bool)`. Argumentos depois do nome do jogo são recusados, e não há código de saída por jogo.
- **Ciclo de vida da tela.** `onScreen`, em `games-cli:cmd/games/play.go`, confere o tty, abre a tela, garante `screen.Fini()` mesmo em pânico, imprime os avisos só depois de fechar e devolve `128+n` se um sinal encerrou o programa.
- **Importação.** O Go não permite que o `tools-cli` importe o `internal/` do `games-cli`. Por isso o código é copiado.

## 3. Escopo

### Incluído

- Estrutura do repositório, dispatcher, registro e contrato das ferramentas.
- Cópia e adaptação dos pacotes comuns listados na seção 7.
- Ferramenta `pomodoro`, quase um clone do pomofocus.io só na parte do relógio: TUI, diálogo de configurações, som e notificação do sistema.
- `AGENTS.md`, README, lint, testes, CI, instalador e configuração de release, adaptados do `games-cli`.

### Excluído

- Qualquer alteração no `games-cli`.
- Biblioteca ou terceiro módulo compartilhado entre os dois repositórios.
- O typer, que continua no `games-cli`.
- Daemon, processo em segundo plano e `tools pomodoro status`.
- Os pacotes `loop`, `score` e `backup` do `games-cli`.
- Outras ferramentas além do pomodoro.
- Do Pomofocus: tarefas, templates, conta, Todoist, Mobile Alarm, Hour Format, Small Window, ranking, visão anual e aba de detalhe do relatório.
- Os GIFs do README e `scripts/demo/`, que não foram tratados no planejamento.

Criar o repositório no GitHub, fazer push e publicar release não foram pedidos. Cada uma dessas ações precisa de autorização explícita da pessoa.

## 4. Requisitos funcionais

Os requisitos foram confirmados em E0.

**Dispatcher**

- RF1. `tools <nome> [argumentos]` executa a ferramenta, repassa os argumentos e sai com o código que ela devolver.
- RF2. Uma ferramenta pode funcionar sem tela, lendo do stdin e escrevendo no stdout (por exemplo, `cat x.json | tools json`). A tela só abre quando a ferramenta precisa dela.

**Pomodoro**

- RF3. `tools pomodoro` abre o relógio parado, em foco, com 25 minutos de foco, 5 de pausa e 15 de pausa longa a cada 4 focos. A tela tem o fundo na cor do modo, o relógio em dígitos grandes, as abas dos 3 modos, a barra de progresso, `#N` e o texto do modo. O título do terminal mostra o tempo restante.
- RF4. `tools pomodoro [foco [pausa [pausa_longa]]]` muda as durações só naquela execução. Argumento inválido sai com código 2.
- RF5. `pomodoro.yaml` e um diálogo na tela (`c`) configuram durações, intervalo da pausa longa, início automático (pausas e foco, separados), alarme (som, volume, repetições), som de foco (som e volume), notificação, lembrete (nos últimos N min ou a cada N), fundo escuro ao rodar, cor de cada modo, início da semana e, só no arquivo, `on_cycle_end`. Duração salva no diálogo vale no ciclo atual só se ele estiver parado e intocado; senão, no próximo.
- RF6. Teclas: espaço inicia e pausa; `1`, `2`, `3` trocam de modo; `n` pula; `r` reinicia; `c` abre as configurações; `e` abre o relatório; `q` sai. O rodapé mostra as do estado atual. Com o relógio rodando, trocar, pular, reiniciar e sair pedem confirmação, e o relógio continua contando. Um foco pulado conta para a pausa longa.
- RF7. No fim de cada ciclo, o programa toca o alarme escolhido, repetido conforme a config, envia uma notificação do sistema (`osascript` no macOS, `notify-send` no Linux) e executa `on_cycle_end`, sem shell, com os argumentos `<acabou> <próximo>`. Pular não faz nada disso.
- RF7a. Rodando, o fundo é preto (`dark_when_running`); parado, é a cor do modo (`red`, `teal`, `blue`, `orange`, `purple`, `pink`, `green`, `slate`; padrões `red`, `teal`, `blue`). Com o diálogo aberto aparece a cor em edição.
- RF7b. O lembrete só notifica e não depende de `notify`: `reminder.minutes` em 0 o desliga. O som de foco (`tick_fast`, `tick_slow`, `white`, `brown`) toca só com o foco rodando.
- RF7c. Cada foco que chega a zero (pulado ou reiniciado não) é acrescentado a `pomodoro-history.jsonl` no diretório de dados, com a hora do prazo. `tools pomodoro report [week|month]` e a tecla `e` mostram horas focadas, dias com foco, sequência de dias, hoje e o período dia a dia.
- RF8. Perder o foco do terminal não pausa o relógio. O uso normal é deixá-lo em outra janela.
- RF9. O tempo restante continua contando enquanto a máquina está suspensa.
- RF10. O relógio roda em primeiro plano: fechar o terminal encerra o pomodoro.

## 5. Requisitos não funcionais

- RNF1 (**Aprovado**, por ser a mesma abordagem do `games-cli`): Go, um binário estático, macOS e Linux, amd64 e arm64, sem CGO.
- RNF2. As regras do `games-cli` continuam valendo, adaptadas:
  - uma só goroutine no laço da tela;
  - `Fini()` garantido e sinais tratados;
  - avisos no stderr só depois de fechar a tela;
  - cada ferramenta grava apenas os próprios arquivos: o `<ferramenta>.yaml`, por `SaveConfig` e só com as chaves mudadas, e os dados dela sob `DataDir`;
  - os `.example` nunca são lidos em execução;
  - nada de registro por `init()`.
- RNF3. Convenções de código iguais às do `games-cli:AGENTS.md`: identificadores em inglês; comentários, commits e textos para a pessoa em pt-BR; `golangci-lint run` sem erros.
- RNF4. `rules.go` é puro, sem tty, relógio nem I/O. `session.go` é uma máquina de estados testável sem terminal, com relógio injetado. `draw.go` só desenha.
- RNF5. Commits só quando a pessoa pedir.

## 6. Decisões arquiteturais

### Aprovadas pela pessoa

- **D1.** Repositório próprio chamado `tools-cli`, só para ferramentas do dia a dia, com a mesma abordagem do `games-cli`.
- **D2.** "Compartilhamento de código" significa entre as ferramentas do `tools-cli`, não entre ele e o `games-cli`.
- **D3.** A primeira ferramenta é um relógio de pomodoro.

### Aprovadas em E0

- **D4.** Todo o código comum fica em `internal/`, e o do `games-cli` é copiado. Alternativa rejeitada: um terceiro módulo, que traria versionamento e release extra para pouco código.
- **D5.** O binário se chama `tools`.
- **D6.** Contrato das ferramentas:

  ```go
  type Tool struct {
  	Name        string
  	Description string
  	Schema      []config.Field
  	Run         func(ctx context.Context, env Env, args []string) int // Env traz stdin, stdout e stderr
  }
  ```

  Justificativa: ferramentas precisam de argumentos, pipe e código de saída, o que o contrato dos jogos não oferece.
- **D7.** Código nasce dentro da ferramenta e só sobe para `internal/` quando a segunda ferramenta precisar. A exceção é o que já vem pronto do `games-cli`. Por isso, a notificação do sistema começa em `internal/tool/pomodoro/`.
- **D8.** Uma ferramenta nunca importa outra, só os pacotes comuns.
- **D9.** O pomodoro guarda o horário de término do ciclo e calcula o restante a cada redesenho, uma vez por segundo. O horário usa a hora real (`time.Now().Round(0)`), porque o relógio monotônico do Go para durante a suspensão da máquina.
- **D10.** O pomodoro roda em primeiro plano. Alternativa rejeitada na v1: um daemon, que exigiria processo em segundo plano, socket e estado em disco.
- **D11.** O typer fica no `games-cli`: tem partida, resultado e recorde, depende de `score` e já foi publicado. Critério geral: o que se abre para bater a própria marca é jogo; o que se abre para resolver ou apoiar outra tarefa é ferramenta.

## 7. Componentes e arquivos envolvidos

Tudo abaixo é criação prevista. A coluna "Origem" aponta para o `games-cli`.

| Destino | Origem | Adaptação necessária |
|---|---|---|
| `cmd/tools/` | `cmd/games/main.go`, `registry.go`, `play.go` | Novo contrato (D6). Saem `data.go`, o placar e o `store`. Preservar `notifySignals`, o tratamento de erro no stdout e a limpeza de caracteres de controle. |
| `internal/tool/` | `internal/game/game.go`, `run.go` | `Tool` e `Env`. O laço de `run.go` é genérico e deve ser aproveitado (veja a nota 1). |
| `internal/tool/pomodoro/` | estrutura de `internal/game/snake/` | Código novo: regras, sessão, desenho, config e notificação. |
| `internal/canvas/` | igual | Só o caminho de importação. |
| `internal/input/` | igual | Textos que falam em jogo. Veja a nota 2. |
| `internal/screentest/` | igual | Nenhuma além das importações, se houver. |
| `internal/xdg/` | igual | O diretório `games-cli` está fixo no código. |
| `internal/config/` | igual | Veja a nota 3. |
| `internal/sound/` | igual | Veja a nota 4. |
| `internal/ui/` | `ui.go`, `dialog.go`, `settings.go` | Veja a nota 5. |
| `conf/pomodoro.yaml.example` | formato de `conf/snake.yaml.example` | Todas as chaves do schema, com o valor padrão. |
| `scripts/sounds/`, `sounds/` | igual | Gerar só os sons do `tools-cli`. |
| `install.sh`, `scripts/test-install.sh` | igual | `REPO_URL`, `MODULE_MARK`, `TARGET`, nomes `games_<os>_<arch>.tar.gz`, variáveis `GAMES_CLI_*` e os textos. |
| `.goreleaser.yaml` | igual | `project_name`, ids, `main`, `binary` e `name_template`. Manter o nome dos arquivos sem versão. |
| `.github/workflows/ci.yml`, `release.yml` | igual | Conferir referências ao `games-cli`. |
| `release-please-config.json`, `.release-please-manifest.json` | igual | Manifest novo. Não copiar o `CHANGELOG.md`. |
| `.golangci.yml`, `.gitignore`, `Makefile` | igual | Trocar `/games`, `GAMES_CLI_*` e os alvos. Sem o alvo `gif`. |
| `AGENTS.md`, `README.md` | `AGENTS.md`, `README.md` | Reescrever para o `tools-cli`. |
| `LICENSE` | igual | Veja P10. |

Notas sobre a cópia:

1. **`internal/loop` e `internal/game/run.go` são coisas diferentes.** `internal/loop` trata de tique fixo, pausa por foco e contagem de retomada, e não vai. `run.go` é o laço de eventos numa só goroutine, com `Session.Timeout()` dizendo quando acordar. Ele serve para o redesenho de 1 em 1 segundo.
2. **Teclas em `internal/input`.** Espaço e `p` chegam como `PauseToggle`, `r` como `Restart` e `q` como `Quit`. Já `n` chega como `Char`, com a letra em `Event.Rune`. `FocusOut` deve ser ignorado pelo pomodoro.
3. **`internal/config`.** `Dir()` usa `GAMES_CLI_CONF` e o diretório `games-cli`. `Load` lê `games.yaml` como arquivo comum. `Common` traz `resume_seconds` e `pause_on_focus_out`, que são chaves de jogo; a segunda contradiz RF8. Nenhuma das duas deve ir.
4. **`internal/sound`.** `Dir()` usa `GAMES_CLI_SOUNDS`. `effect.go` só tem efeitos de jogo (`eat*`, `levelup`, `died`, `record`, `finish`). A mensagem `soundFailed` fala em "som do jogo". Preservar o sino do terminal como alternativa.
5. **`internal/ui`.** Vão `Frame`, `dialog.go`, `Menu`, `TooSmall`, `Hints` e as configurações (`settings.go`). Ficam de fora `GameOver`, `PauseBox`, `CountdownBox` e `typing.go`. `HelpBox` lista teclas de movimento e `QuitBox` fala em pontos: não servem como estão. O menu usa o rótulo "joga".
6. **`EnablePaste`.** A função `start`, em `main.go`, liga a colagem por causa do typer. O pomodoro não precisa disso.

## 8. Etapas de implementação

### E0 — Confirmar as decisões

#### Objetivo
Resolver as pendências antes de escrever código.

#### Arquivos envolvidos
Este plano.

#### Alterações necessárias
Apresentar à pessoa, de uma só vez, as decisões propostas (D4 a D11) e as pendências da seção 12, com as recomendações. Registrar as respostas.

#### Dependências
Nenhuma.

#### Critérios de conclusão
P1 a P4 respondidas, e as propostas aceitas ou corrigidas pela pessoa.

### E1 — Base do repositório e pacotes comuns

#### Objetivo
Ter um módulo Go que compila, com os pacotes comuns copiados e testados.

#### Arquivos envolvidos
`go.mod`, `.gitignore`, `.golangci.yml`, `Makefile`, `AGENTS.md`, `internal/canvas/`, `internal/input/`, `internal/screentest/`, `internal/xdg/`, `internal/config/`, `internal/sound/`, `internal/ui/`.

#### Alterações necessárias
- Criar o módulo e copiar os pacotes com os respectivos testes, conforme a seção 7.
- Remover o que é de jogo e adaptar nomes, variáveis de ambiente e mensagens.
- Escrever o `AGENTS.md` com as regras de RNF2 a RNF4, D7 e D8.

#### Dependências
E0, em especial P2 e P3.

#### Critérios de conclusão
`go vet ./...`, `golangci-lint run` e `go test -race ./...` passam. Uma busca por `games-cli`, `GAMES_CLI` e `games.yaml` no código não encontra resíduos.

### E2 — Contrato e dispatcher

#### Objetivo
Ter o binário `tools` executando ferramentas registradas.

#### Arquivos envolvidos
`internal/tool/`, `cmd/tools/`.

#### Alterações necessárias
- Definir `Tool` e `Env` e trazer o laço de `run.go`.
- Escrever o dispatcher e o registro explícito, com repasse de argumentos e código de saída.
- Implementar a abertura da tela conforme a resposta a P1, sem perder as garantias descritas na seção 2.

#### Dependências
E1, P1 e P4.

#### Critérios de conclusão
Testes com ferramentas falsas comprovam:
- o repasse dos argumentos e do código de saída;
- uma ferramenta sem tela lendo do stdin e escrevendo no stdout, sem tty;
- a tela fechada depois de pânico e de sinal;
- os avisos impressos só depois de fechar a tela.

### E3 — Regras e sessão do pomodoro

#### Objetivo
Ter a lógica completa do pomodoro, testada sem terminal.

#### Arquivos envolvidos
`internal/tool/pomodoro/`: `rules.go`, `session.go`, o arquivo do schema e os testes.

#### Alterações necessárias
- Regras puras: sequência de foco, pausa e pausa longa.
- Sessão com relógio injetado: horário de término, pausar, retomar, pular, reiniciar e terminar ciclo.
- Schema da config, com constantes para as chaves, e leitura dos argumentos de RF4.

#### Dependências
E1, P5, P6 e P7.

#### Critérios de conclusão
Testes cobrem a sequência com pausa longa no 4º ciclo, pausar e retomar sem perder tempo, pular, reiniciar, um salto do relógio equivalente à suspensão e a perda de foco sem efeito.

### E4 — Tela, som e notificação

#### Objetivo
Ter `tools pomodoro` utilizável.

#### Arquivos envolvidos
`internal/tool/pomodoro/` (`draw.go`, execução e notificação), `cmd/tools/registry.go`, `conf/pomodoro.yaml.example`, `scripts/sounds/`, `sounds/`.

#### Alterações necessárias
- Desenhar o relógio, o tipo do ciclo e as teclas, com o aviso de terminal pequeno.
- Tocar o som e enviar a notificação no fim do ciclo. O comando recebe argumentos separados, sem passar por um shell.
- Registrar a ferramenta e criar o `.example`.

#### Dependências
E2, E3 e P8.

#### Critérios de conclusão
Testes de tela com o terminal simulado passam. Um teste garante que o `.example` corresponde ao schema, como o `TestExampleConfigsMatchSchemas` do `games-cli`. A falta do `osascript`, do `notify-send` ou do player de som não derruba o relógio.

### E5 — Instalador, CI, release e README

#### Objetivo
Deixar o projeto pronto para publicar, sem publicar.

#### Arquivos envolvidos
`install.sh`, `scripts/test-install.sh`, `.goreleaser.yaml`, `.github/workflows/`, `release-please-config.json`, `.release-please-manifest.json`, `README.md`, `LICENSE`.

#### Alterações necessárias
Copiar e adaptar conforme a seção 7. O `install.sh` deve continuar compatível com o bash 3.2, com o corpo dentro de `main`, e não sobrescrever um arquivo alheio em `~/.local/bin/tools`.

#### Dependências
E4, P9 e P10.

#### Critérios de conclusão
`bash scripts/test-install.sh` e `shellcheck install.sh scripts/*.sh` passam. `goreleaser release --snapshot --clean` gera os 4 binários em `dist/`.

## 9. Estratégia de testes

Comandos herdados do `games-cli:AGENTS.md`:

```bash
go vet ./...
golangci-lint run
go test -race ./...
bash scripts/test-install.sh
shellcheck install.sh scripts/*.sh
goreleaser release --snapshot --clean
```

O último exige um repositório git. Se ele ainda não existir, peça autorização à pessoa para criá-lo e para o primeiro commit.

- Regras e sessão: testes sem tty, com relógio injetado.
- Tela: terminal simulado de `internal/screentest`.
- Ao rodar à mão, apontar a config e os sons para diretórios temporários pelas variáveis de ambiente de P3, para não tocar nos arquivos reais.
- Verificações manuais: um ciclo curto com som e notificação; o relógio em outra janela; suspender e acordar a máquina durante um ciclo; `Ctrl+C` e fechamento do terminal.

## 10. Critérios de aceitação

- **C1.** `tools pomodoro` inicia com 25/5/15 e pausa longa a cada 4 ciclos. Evidência: testes das regras e do schema.
- **C2.** `tools pomodoro 50 10` vale só para aquela execução. Evidência: teste que confere as durações e o `pomodoro.yaml` inalterado.
- **C3.** As teclas de RF6 funcionam. Evidência: testes da sessão.
- **C4.** Perder o foco não pausa, e o tempo de suspensão é contado. Evidência: testes da sessão e verificação manual.
- **C5.** O fim do ciclo toca som e notifica no macOS e no Linux, e a falta desses programas não encerra o relógio. Evidência: testes com dependências trocadas e verificação manual na plataforma disponível; informar a que não foi verificada.
- **C6.** O terminal é restaurado após saída normal, sinal e pânico. Evidência: testes do dispatcher.
- **C7.** Uma ferramenta sem tela funciona com pipe. Evidência: teste do dispatcher com ferramenta falsa.
- **C8.** Todos os comandos da seção 9 passam. Evidência: saída dos comandos.
- **C9.** O `games-cli` não foi alterado. Evidência: `git status` limpo naquele repositório.

## 11. Riscos e restrições

- **Resíduos da cópia.** Nomes do `games-cli` esquecidos fariam o `tools-cli` ler a config, ou o instalador trocar o binário, do outro projeto. A busca por resíduos em E1 deve ser repetida em E5, incluindo os scripts.
- **Nome `tools`.** É genérico e pode colidir com outro programa no `PATH`.
- **Notificações.** Dependem do sistema: permissão no macOS e um serviço de notificação ativo no Linux.
- **Hora real.** Um ajuste manual do relógio do sistema muda o tempo restante. É o custo de contar o tempo de suspensão.
- **Divergência dos repositórios.** Uma correção nos pacotes copiados precisa ser levada à mão de um para o outro. Reavaliar uma biblioteca comum só se isso se tornar frequente.

## 12. Decisões

A coluna "Recomendação" guarda a sugestão original; a coluna "Situação" diz o que vale.

| Id | Questão | Situação | Impacto e etapas | Recomendação |
|---|---|---|---|---|
| P1 | Quem abre e fecha a tela, já que `Run` não a recebe? | Aceita a recomendação | Bloqueia E2. Define onde ficam `Fini()`, sinais e avisos. | `Env` oferece uma função, implementada no dispatcher a partir do `onScreen`, que abre a tela, executa a ação e fecha. A ferramenta a chama quando precisa. |
| P2 | Caminho do módulo Go | Aceita a recomendação | Bloqueia E1: está em todas as importações e no `install.sh`. | `github.com/hatus/tools-cli` |
| P3 | Diretórios, variáveis de ambiente e arquivo de config comum | Aceita a recomendação | Bloqueia E1: `config`, `xdg` e `sound`. | `~/.config/tools-cli`, `~/.local/share/tools-cli`, `TOOLS_CLI_CONF` e `TOOLS_CLI_SOUNDS`. Sem arquivo comum na v1, pois ainda não há chave comum. |
| P4 | `tools` sem argumentos abre um menu? Existem `tools list` e `tools size`? | Aceita a recomendação | Bloqueia E2. | Menu e `list`, como no `games`; sem `size` na v1. |
| P5 | Histórico de pomodoros ("6 hoje") | Há histórico, em um arquivo JSON por linha, sem SQLite | E3. Com histórico, entram SQLite, migração e backup. | Fora da v1. Dá para somar depois com um campo novo em `Env`. O contador vale só enquanto a ferramenta está aberta. |
| P6 | Nomes das chaves e limites dos valores em `pomodoro.yaml`; validação dos argumentos; padrão do início automático | Chaves: `timer.focus`, `timer.short_break`, `timer.long_break`, `long_break_interval`, `auto_start.breaks`, `auto_start.focus`, `alarm.sound` (`bell`, `digital`, `kitchen`, `wood`, `bird`), `alarm.volume`, `alarm.repeat`, `notify`. Início automático desligado | E3. | Definir em E3 e mostrar à pessoa. |
| P7 | Se a máquina acorda depois do fim do ciclo, o próximo começa de quando? | Aceita a recomendação | E3. | Encerrar só o ciclo vencido e contar o próximo a partir do momento em que acordou. |
| P8 | Qual som toca no fim do ciclo? Há um diálogo de configurações na tela? | Diálogo na tela (`settings.go` é copiado) e cinco alarmes, com volume e repetições | E4. | Um som novo gerado por `scripts/sounds`. Sem diálogo na v1: a config é editada no arquivo. Nesse caso, não copiar `settings.go` agora. |
| P9 | Versão inicial no manifest do release-please | Resolvida. `initial-version: 0.1.0` em `release-please-config.json`; o manifest segue em `0.0.0`, que o release-please ignora no primeiro release. | E5. | Nenhuma. |
| P10 | Licença | Aceita a recomendação | E5. O goreleaser inclui o `LICENSE` no pacote. | A mesma do `games-cli`. |
