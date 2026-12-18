# tools-cli

Ferramentas de terminal para o dia a dia, num único binário (`tools`), sem
dependências, para macOS e Linux (amd64 e arm64).

## Instalação

```bash
curl -fsSL https://raw.githubusercontent.com/hatus/tools-cli/main/install.sh | bash
```

O instalador baixa o último release, confere o sha256 e instala em
`~/.local/bin/tools`. Ele nunca sobrescreve um arquivo que não seja do tools-cli,
nem uma config que você editou. `TOOLS_CLI_VERSION=0.1.0` fixa a versão.

Do código-fonte, com Go: `make dev` abre o menu sem instalar.

## Comandos

```bash
tools                      # menu
tools <nome> [argumentos]  # executa a ferramenta
tools list                 # nome<TAB>descrição
tools --version
```

## Pomodoro

```bash
tools pomodoro          # 25 min de foco, 5 de pausa, 15 de pausa longa
tools pomodoro 50 10    # só nesta execução: foco 50, pausa 10
tools pomodoro 50 10 30 # e pausa longa de 30
tools pomodoro report         # focos da semana, sem abrir a tela
tools pomodoro report month   # focos do mês
```

Inspirado no [Pomofocus](https://pomofocus.io/), só a parte do relógio. O relógio
abre parado. A cada 4 focos vem a pausa longa. No fim de cada ciclo ele toca um
alarme e manda uma notificação do sistema.

| Tecla | O que faz |
|---|---|
| espaço | inicia ou pausa |
| `1` `2` `3` | foco, pausa curta, pausa longa |
| `n` | pula o ciclo |
| `r` | reinicia o ciclo |
| `c` | configurações |
| `e` | relatório (`←→` período, `m` semana ou mês) |
| `q` | sai |

Com o relógio rodando, trocar de modo, pular, reiniciar e sair pedem
confirmação.

- O relógio continua com o terminal em outra janela e com a máquina suspensa. Ao
  acordar depois do fim de um ciclo, o seguinte conta a partir dali.
- Ele roda em primeiro plano: fechar o terminal encerra o pomodoro.
- Rodando, o fundo fica preto; parado, volta a cor do modo. As cores e o escuro se
  mudam nas configurações.
- Há som de foco (tique-taque ou ruído branco e marrom), com volume próprio, e um
  lembrete nos últimos N minutos ou a cada N.
- A notificação usa `osascript` no macOS (pode pedir permissão) e `notify-send`
  no Linux. O som usa `afplay`, `pw-play`, `paplay` ou `aplay` (o `aplay` não tem
  volume). Sem eles, toca o sino do terminal e o relógio segue.

## Configuração

`~/.config/tools-cli/pomodoro.yaml` (ou `TOOLS_CLI_CONF`). As chaves, com os
limites, estão em [`conf/pomodoro.yaml.example`](conf/pomodoro.yaml.example). O
diálogo da tecla `c` grava só o que você mudou e mantém os comentários do arquivo.

Os sons ficam em `~/.local/share/tools-cli/sounds` (ou `TOOLS_CLI_SOUNDS`).

## Histórico

Cada foco que chega ao fim (pulado ou reiniciado não conta) vira uma linha em
`~/.local/share/tools-cli/pomodoro-history.jsonl`. O `report` imprime os totais e
um dia por linha (`data`, focos e minutos, separados por TAB).

## Comando no fim do ciclo

`on_cycle_end` no yaml é um programa (caminho ou nome no `PATH`), executado sem
shell quando um ciclo chega ao fim, com os argumentos `<ciclo que acabou>
<próximo>`: `focus`, `short_break` ou `long_break`.

## Desenvolvimento

`make` lista os atalhos. As convenções estão no [`AGENTS.md`](AGENTS.md).

## Licença

[MIT](LICENSE)
