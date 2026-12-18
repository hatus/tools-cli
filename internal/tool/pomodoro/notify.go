package pomodoro

import "runtime"

const (
	notifyFailed = "não foi possível enviar a notificação do sistema"
	hookFailed   = "o comando de on_cycle_end falhou"
)

// notifier manda notificações pelo programa do sistema.
type notifier struct {
	*launcher
	goos string
}

func newNotifier(warn func(string)) *notifier {
	return &notifier{launcher: newLauncher(notifyFailed, warn, systemProcess()), goos: runtime.GOOS}
}

// notifyCommand é o comando que notifica em goos. Título e texto vão como
// argumentos, nunca dentro de um script; nil se o sistema não é suportado.
func notifyCommand(goos, title, body string) []string {
	switch goos {
	case "darwin":
		return []string{
			"/usr/bin/osascript", "-e", "on run argv",
			"-e", "display notification (item 1 of argv) with title (item 2 of argv)",
			"-e", "end run", body, title,
		}
	case "linux":
		return []string{"notify-send", "--", title, body}
	default:
		return nil
	}
}

// send envia a notificação.
func (n *notifier) send(title, body string) {
	if argv := notifyCommand(n.goos, title, body); argv != nil {
		n.run(argv)
	}
}
