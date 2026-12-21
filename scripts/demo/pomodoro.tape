# Grava docs/assets/pomodoro.gif, pomodoro.png e report.png. Rode com `make gif`,
# que compila o tools em .dev/demo/bin, põe no PATH e aponta a config e os dados
# para .dev/demo, com o histórico de exemplo do history.py. A config fica vazia
# (os padrões): nenhum ciclo chega ao fim aqui, então nada toca nem notifica.

Output docs/assets/pomodoro.gif

Set Shell bash
Set FontSize 20
Set Width 900
Set Height 520
Set Padding 16
Set Framerate 24
Set Theme "Catppuccin Mocha"
Set TypingSpeed 80ms
Env TERM "xterm-256color"
# sem isto o tcell aproxima as cores para as 256 do terminal
Env COLORTERM "truecolor"

Hide
# a primeira execução de um binário novo demora: roda uma vez fora do quadro
Type "tools --version && clear"
Enter
Sleep 2s
Type "clear"
Enter
Show

Sleep 500ms
Type "tools pomodoro"
Sleep 500ms
Enter
Sleep 2s
Screenshot docs/assets/pomodoro.png

# roda (fundo escuro) e pausa (volta a cor)
Space
Sleep 4s
Space
Sleep 1500ms

# os outros modos, cada um com a sua cor
Type "2"
Sleep 1500ms
Type "3"
Sleep 1500ms
Type "1"
Sleep 1s

# configurações: a cor do foco muda na hora; Esc descarta
Type "c"
Sleep 1s
Up 4
Sleep 800ms
Right
Sleep 1200ms
Right
Sleep 1200ms
Escape
Sleep 1s

# relatório: semana e mês
Type "e"
Sleep 2s
Screenshot docs/assets/report.png
Sleep 500ms
Type "m"
Sleep 2500ms
Type "q"
Sleep 800ms
Type "q"
Sleep 1s
