<p align="center">
  <img src="docs/assets/pomodoro.png" alt="Print do relógio do tools-cli no terminal" width="49%">
  <img src="docs/assets/report.png" alt="Print do relatório de focos do tools-cli no terminal" width="49%">
</p>

<p align="center">
  <a href="https://github.com/hatus/tools-cli/releases/latest"><img alt="release" src="https://img.shields.io/github/v/release/hatus/tools-cli?style=for-the-badge&labelColor=1E1E2E&color=A6E3A1"></a>
  <a href="https://github.com/hatus/tools-cli/actions/workflows/ci.yml"><img alt="ci" src="https://img.shields.io/github/actions/workflow/status/hatus/tools-cli/ci.yml?style=for-the-badge&labelColor=1E1E2E&label=ci"></a>
  <a href="go.mod"><img alt="go" src="https://img.shields.io/github/go-mod/go-version/hatus/tools-cli?style=for-the-badge&labelColor=1E1E2E&color=89DCEB"></a>
  <a href="LICENSE"><img alt="licença" src="https://img.shields.io/badge/licen%C3%A7a-MIT-F9E2AF?style=for-the-badge&labelColor=1E1E2E"></a>
</p>

<h3 align="center">Ferramentas de terminal para o dia a dia, a começar por um pomodoro.<br>Um binário só, sem dependências, para macOS e Linux.</h3>

<p align="center">
  <a href="#instalação">Instalação</a> ·
  <a href="#comandos">Comandos</a> ·
  <a href="#pomodoro">Pomodoro</a> ·
  <a href="#sons">Sons</a> ·
  <a href="#notificação-e-lembrete">Notificação</a> ·
  <a href="#configuração">Configuração</a> ·
  <a href="#histórico">Histórico</a> ·
  <a href="#perguntas-frequentes">FAQ</a> ·
  <a href="#desenvolvimento">Desenvolvimento</a>
</p>

```bash
curl -fsSL https://raw.githubusercontent.com/hatus/tools-cli/main/install.sh | bash
```

---

## Por quê

Foco e pausa sem sair do terminal onde você já trabalha. O **tools-cli** abre o
relógio na hora, sem aba de navegador, conta nem lista de tarefas. O pomodoro é
inspirado no [Pomofocus](https://pomofocus.io/), só a parte do relógio.

### Destaques

- **Um binário, sem dependências.** macOS e Linux, amd64 e arm64. Instala sem
  `sudo` em `~/.local/bin`.
- **O fundo acompanha o estado.** Cada modo tem a sua cor; com o relógio rodando,
  a tela fica preta.
- **Sons próprios.** Cinco alarmes e quatro sons de foco, iguais no macOS e no
  Linux. Notificação do sistema e lembrete antes do fim do ciclo.
- **Relatório dos focos.** Horas focadas, dias com foco e sequência, na tela
  (`e`) e por comando, para usar em um script.
- **Configuração dentro do relógio.** `c` abre o diálogo. Só o que você mudou é
  gravado no YAML, e os comentários do arquivo ficam.
- **Instalador cuidadoso.** Confere o sha256, nunca sobrescreve um arquivo que
  não seja do tools-cli nem a config que você editou.

---

## Instalação

```bash
# Último release
curl -fsSL https://raw.githubusercontent.com/hatus/tools-cli/main/install.sh | bash

# Abre o relógio
tools pomodoro

# Foco de 50 minutos e pausa de 10, só desta vez
tools pomodoro 50 10
```

O instalador baixa o último release, confere o sha256, instala em
`~/.local/bin/tools`, cria o `pomodoro.yaml` em `~/.config/tools-cli/`, copia os
sons para `~/.local/share/tools-cli/sounds/` e os avisos de licença de terceiros
para `~/.local/share/tools-cli/`.

> [!NOTE]
> Coloque `~/.local/bin` no `PATH` para chamar `tools` de qualquer pasta.

<details>
<summary><b>Atualizar</b></summary>

Rode a mesma linha de novo. A config que você editou fica como está.

</details>

<details>
<summary><b>Instalar uma versão específica</b></summary>

```bash
curl -fsSL <url do install.sh> | TOOLS_CLI_VERSION=0.1.0 bash
```

Releases antigos não trazem o `THIRD_PARTY_LICENSES`: a instalação segue igual,
sem copiá-lo. O de uma versão instalada antes continua no lugar.

</details>

<details>
<summary><b>Desinstalar</b></summary>

```bash
rm ~/.local/bin/tools
```

Config fica em `~/.config/tools-cli/`; sons, histórico e avisos de licença, em
`~/.local/share/tools-cli/`. Apague se quiser.

Essas pastas seguem o XDG: `XDG_CONFIG_HOME` e `XDG_DATA_HOME` só valem se forem
caminhos absolutos; senão vale `$HOME`. Se você usava um valor relativo, os
arquivos antigos ficaram dentro da pasta de onde o programa era aberto: mova-os
para o novo lugar ou aponte a variável para aquela pasta com o caminho
absoluto.

</details>

---

## Comandos

| Comando | O que faz |
|---|---|
| `tools` | menu para escolher a ferramenta |
| `tools <nome> [argumentos]` | executa a ferramenta (`tools pomodoro`) |
| `tools pomodoro [foco [pausa [pausa_longa]]]` | abre o relógio; as durações, em minutos, valem só desta execução |
| `tools pomodoro report [week\|month]` | focos da semana ou do mês, sem abrir a tela |
| `tools list` | ferramentas, uma por linha: `nome<TAB>descrição` |
| `tools -h` | ajuda |
| `tools --version` | versão |

Código de saída: `0` ok, `1` erro (também se não há terminal), `2` uso errado ou
ferramenta desconhecida, `128+n` se o sinal `n` encerrou a tela.

---

## Pomodoro

<p align="center">
  <img src="docs/assets/pomodoro.gif" alt="O relógio do tools-cli no terminal: rodando, os três modos, o diálogo de configurações e o relatório" width="720">
</p>

Foco de 25 minutos, pausa curta de 5 e, a cada 4 focos, pausa longa de 15. O
relógio abre parado, em foco. O ciclo seguinte começa quando você manda, ou
sozinho com `auto_start.breaks` e `auto_start.focus`. Pular um foco conta para a
pausa longa.

No fim de um ciclo o relógio toca o alarme, manda uma notificação e roda o
`on_cycle_end`, se houver. Pular o ciclo não faz nada disso.

> [!TIP]
> Para silenciar o fim do ciclo, defina `alarm.volume: 0` e `notify: false` em
> `pomodoro.yaml`, ou mude os dois no diálogo de configurações (`c`).

### Teclas

| Tecla | Ação |
|---|---|
| espaço, `p`, `P` | inicia / pausa |
| `1` `2` `3` | foco, pausa curta, pausa longa |
| `n` | pula o ciclo |
| `r` | reinicia o ciclo |
| `c` | abre as configurações |
| `e` | abre o relatório |
| `q` | sai |
| `Ctrl+C` | sai na hora |

Com o relógio rodando, trocar de modo, pular, reiniciar e sair pedem confirmação:
`Enter` confirma e `Esc` cancela. O relógio segue contando por baixo da pergunta.

### Cores e fundo escuro

Parado, o fundo é a cor do modo: vermelho no foco, verde-azulado na pausa curta e
azul na pausa longa. Rodando, fica preto (`dark_when_running`), e ao pausar a cor
volta. `theme.focus`, `theme.short_break` e `theme.long_break` aceitam `red`,
`teal`, `blue`, `orange`, `purple`, `pink`, `green` e `slate`. Num terminal sem
24 bits de cor, o tcell aproxima para as 256 cores.

### Configurações no relógio

`c` abre o diálogo **Configurações**, com durações, início automático, alarme,
som de foco, notificação, lembrete, cores, fundo escuro e início da semana. O
`on_cycle_end` só se muda no `pomodoro.yaml`.

| Tecla | Ação |
|---|---|
| `↑` `↓` | escolhem o item |
| `←` `→` | mudam o valor |
| `PgUp` / `PgDn` | mudam de 10 em 10 |
| `Home` / `End` | vão ao limite |
| espaço | marca, desmarca ou troca a opção |
| `Enter` | salva |
| `Esc`, `q` | descartam |

Só o que você mudou é gravado no `pomodoro.yaml`, e os comentários do arquivo
ficam. As cores aparecem na tela enquanto você escolhe. Uma duração nova vale no
ciclo atual só se ele ainda não começou; o resto vale na hora. As durações dadas
na linha de comando valem só daquela execução e nunca são gravadas.

### Relatório

`e` troca o relógio pelo relatório, que mostra as horas focadas, os dias com foco,
a sequência de dias seguidos (sem foco hoje ainda, ela conta até ontem), os focos
de hoje e um gráfico por dia. O relógio continua andando por baixo.

| Tecla | Ação |
|---|---|
| `←` `→` | período anterior / seguinte |
| `m` | alterna semana e mês |
| `Esc`, `q`, `e` | voltam ao relógio |

A semana começa na segunda; use `report.week_start: sunday` para o domingo. Por
comando, o mesmo resumo sai em texto, e depois dele vem um dia por linha (`data`,
focos e minutos, separados por TAB):

```text
$ tools pomodoro report month
horas focadas: 34h10
dias com foco: 17
sequência: 9
hoje: 5 focos, 2h05

2026-12-15	3	75
2026-12-16	2	50
2026-12-17	6	150
...
```

---

## Sons

Os sons são do próprio tools-cli e iguais no macOS e no Linux. O instalador os
grava em `~/.local/share/tools-cli/sounds/` (ou em `$XDG_DATA_HOME`); para usar
outro diretório, defina `TOOLS_CLI_SOUNDS` na instalação e ao rodar.

No macOS quem toca é o `afplay`. No Linux, o primeiro instalado entre `pw-play`
(PipeWire), `paplay` (PulseAudio) e `aplay` (ALSA, sem controle de volume). Sem
player, sem o arquivo ou se o player falhar, o alarme usa o alerta do terminal e
o som de foco fica mudo.

**Alarme.** `alarm.sound`: `bell`, `digital`, `kitchen`, `wood` ou `bird`. Toca
`alarm.repeat` vezes (1 a 10), a cada 2 segundos, com o volume de `alarm.volume`.
Apertar espaço interrompe a repetição.

**Som de foco.** `focus_sound.sound`: `none` (padrão), `tick_fast`, `tick_slow`,
`white` ou `brown`, com o volume próprio de `focus_sound.volume`. Toca em laço
só enquanto o foco roda; pausar, trocar de modo ou chegar a pausa o cala.

---

## Notificação e lembrete

No fim de cada ciclo, uma notificação do sistema: `osascript` no macOS (pode
pedir permissão em Ajustes do Sistema) e `notify-send` no Linux. Se o programa
não existe ou falha, o relógio segue e o aviso sai ao fechar a tela. Para
desligar, `notify: false`.

O lembrete avisa antes do fim: `reminder.mode: last` notifica uma vez, quando
faltam `reminder.minutes` minutos; `every` notifica a cada `reminder.minutes`.
Com 0 (padrão), fica desligado. É só uma notificação ("Faltam N min"), sem som, e
vale mesmo com `notify: false`.

### Comando no fim do ciclo

`on_cycle_end` é um programa, por caminho (`~/` vale) ou nome no `PATH`, executado
sem shell quando um ciclo chega ao fim. Recebe dois argumentos: o ciclo que
acabou e o próximo, `focus`, `short_break` ou `long_break`.

```yaml
on_cycle_end: ~/.local/bin/ciclo-acabou
```

```bash
#!/usr/bin/env bash
# $1: o ciclo que acabou; $2: o próximo
echo "$(date '+%F %T') $1 -> $2" >> ~/pomodoro.log
```

Ele não roda quando você pula o ciclo, e uma falha vira um aviso ao sair.

---

## Configuração

O `install.sh` cria o `pomodoro.yaml` em `${XDG_CONFIG_HOME:-~/.config}/tools-cli/`,
a partir de `conf/pomodoro.yaml.example` (que também vem no arquivo do release e
documenta cada chave). O `.yaml` é seu.

Cada chave é resolvida nesta ordem, e a última que a define vence:

```text
┌──────────┐      ┌───────────────┐      ┌─────────────┐
│  padrão  │ ───▶ │ pomodoro.yaml │ ───▶ │ argumentos  │
└──────────┘      └───────────────┘      └─────────────┘
                                          só as durações,
                                          só esta execução
```

Chave desconhecida ou valor inválido volta ao padrão com um aviso, impresso ao
sair.

---

## Histórico

Cada foco que chega a zero vira uma linha em
`${XDG_DATA_HOME:-~/.local/share}/tools-cli/pomodoro-history.jsonl`, com a hora do
fim e os minutos:

```json
{"end":"2026-12-21T10:25:00-03:00","minutes":25}
```

Foco pulado ou reiniciado não entra. Uma linha que não se entende é ignorada, com
um aviso. Para levar o histórico a outra máquina, copie o arquivo.

---

## Perguntas frequentes

<details>
<summary><b>Funciona no Windows?</b></summary>

Não. Os releases são para macOS e Linux, em amd64 e arm64.

</details>

<details>
<summary><b>Onde ficam a config, os sons e o histórico?</b></summary>

Config em `${XDG_CONFIG_HOME:-~/.config}/tools-cli/`; sons e histórico em
`${XDG_DATA_HOME:-~/.local/share}/tools-cli/`.

</details>

<details>
<summary><b>O relógio para se eu trocar de janela?</b></summary>

Não. Ele segue contando em outra janela e com a máquina suspensa; ao acordar
depois do fim de um ciclo, o seguinte conta a partir dali. Fechar o terminal
encerra o pomodoro: ele roda em primeiro plano.

</details>

<details>
<summary><b>Por que o fundo ficou preto?</b></summary>

É o `dark_when_running`: rodando, a tela fica preta, e ao pausar a cor do modo
volta. Para manter a cor, defina `dark_when_running: false`.

</details>

<details>
<summary><b>Que tamanho de terminal precisa?</b></summary>

22 colunas por 8 linhas; o relatório, 32 por 12. Os dígitos grandes aparecem a
partir de 14 linhas.

</details>

<details>
<summary><b>Atualizar apaga minha config?</b></summary>

Não. O instalador só cria os `.yaml` que ainda não existem. Os sons, que não são
config, são sobrescritos a cada instalação.

</details>

---

## Desenvolvimento

Precisa do Go (versão em `go.mod`).

```bash
make dev                         # menu sem instalar, com config e dados em .dev/
make dev ARGS=pomodoro           # o pomodoro direto
make lint                        # go vet e golangci-lint
make test                        # go test -race
make sounds                      # regera os .wav de sounds/
make gif                         # regrava o GIF e os prints do README (precisa de vhs e python3)
bash scripts/test-install.sh     # testa o install.sh contra um release local
bash scripts/test-third-party-licenses.sh   # testa os avisos de licença
```

Fora do `make dev`, aponte `TOOLS_CLI_CONF` e `XDG_DATA_HOME` para caminhos
temporários, para não mexer na sua config nem no seu histórico, e
`TOOLS_CLI_SOUNDS=sounds` para ouvir os sons do repositório.

Convenções para agentes e contribuidores: [`AGENTS.md`](AGENTS.md).

### Gates, pacotes e release

A CI roda em todo PR, em todo push na `main` e uma vez por semana, no Ubuntu e
no macOS: `go mod tidy -diff`, `go build`, `go vet`, `golangci-lint` (que também
cobra o `gofmt`), `go test -race`, os testes dos avisos de licença e do
instalador e, no Ubuntu, o `shellcheck` e os pacotes de teste. O `govulncheck`
roda à parte.

Para gerar e conferir os pacotes sem publicar nada:

```bash
goreleaser release --snapshot --clean   # os quatro pacotes em dist/
bash scripts/check-packages.sh          # confere o conteúdo de cada um
```

Cada pacote traz o binário, `LICENSE`, `README.md`, `THIRD_PARTY_LICENSES`, os
exemplos de config e os sons. O release é do
[release-please](https://github.com/googleapis/release-please): o merge do PR de
release cria a tag, e o GoReleaser compila essa tag, sem alterar `go.mod` nem
`go.sum`.

A CI e o release usam o GoReleaser `v2.20.7`; a CI usa o `golangci-lint`
`v2.15.0`. As GitHub Actions estão fixadas pelo SHA do commit, com a versão no
comentário.

### go-libs

A tela, o som, a configuração e os diretórios XDG vêm dos módulos
[`tui`](https://github.com/hatus/go-libs/tree/main/tui),
[`sound`](https://github.com/hatus/go-libs/tree/main/sound) e
[`config`](https://github.com/hatus/go-libs/tree/main/config) do `go-libs`,
nas versões fixadas em `go.mod`. O Dependabot abre o PR de atualização. Para
atualizar um deles à mão, rode
`go get github.com/hatus/go-libs/<módulo>@vX.Y.Z && go mod tidy`.

Para testar uma mudança local num módulo, crie um `go.work` na pasta que contém
os dois clones, fora dos repositórios (o app compila sem ele):

```bash
go work init ./go-libs/tui ./tools-cli
```

Antes do PR, valide com a versão publicada (`GOWORK=off make lint test`). Não
use `replace` no `go.mod`.

---

## Agradecimentos

- [Pomofocus](https://pomofocus.io/): a inspiração do relógio
- [tcell](https://github.com/gdamore/tcell): a camada de terminal
- [go.yaml.in/yaml](https://github.com/yaml/go-yaml): leitura e escrita do YAML, com os comentários
- [VHS](https://github.com/charmbracelet/vhs): a gravação do GIF e dos prints

## Licença

[MIT](LICENSE) © hatus

O binário inclui o Go e módulos de terceiros, cada um sob a própria licença. Os
textos vão no `THIRD_PARTY_LICENSES` de cada pacote, gerado no release por
[`scripts/third-party-licenses.sh`](scripts/third-party-licenses.sh).
