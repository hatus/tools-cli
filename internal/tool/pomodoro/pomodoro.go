package pomodoro

import (
	"context"
	"maps"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/hatus/go-libs/tui/canvas"
	"github.com/hatus/go-libs/tui/runloop"

	"github.com/hatus/tools-cli/internal/input"
	"github.com/hatus/tools-cli/internal/sound"
	"github.com/hatus/tools-cli/internal/tool"
)

// finishGrace é quanto o alarme ainda pode tocar depois de a pessoa sair.
const finishGrace = 500 * time.Millisecond

// Definition é o pomodoro no registro do `tools`.
func Definition() tool.Tool {
	return tool.Tool{
		Name:        "pomodoro",
		Description: "relógio de foco e pausas",
		Schema:      Schema(),
		Run:         run,
	}
}

func run(ctx context.Context, env tool.Env, args []string) int {
	if len(args) > 0 && args[0] == reportCommand {
		return runReport(env, args[1:], time.Now())
	}
	overrides, ok := parseArgs(args)
	if !ok {
		env.Warn(usage)
		return 2
	}
	cfg := maps.Clone(env.Config)
	maps.Copy(cfg, overrides)
	return env.OnScreen(func(screen tcell.Screen) {
		alarm := sound.New(sound.Options{
			Volume: cfg.Int(volumeKey), Dir: env.SoundDir,
			Beep: func() { _ = screen.Beep() }, Warn: env.Warn,
		})
		defer alarm.Finish(finishGrace)
		noise := sound.New(sound.Options{
			Volume: cfg.Int(focusVolumeKey), Dir: env.SoundDir,
			Beep: func() {}, Warn: env.Warn, // sem arquivo, o fundo só fica mudo
		})
		defer noise.Stop()
		notify := newNotifier(env.Warn)
		defer notify.report()
		hook := newLauncher(hookFailed, env.Warn, systemProcess())
		defer hook.report()
		session := newSession(options{
			canvas: canvas.New(screen), config: cfg,
			now:    func() time.Time { return time.Now().Round(0) },
			player: alarm, noise: noise, notify: notify.send, command: hook.run, save: env.SaveConfig,
			warn: env.Warn, setTitle: screen.SetTitle,
			history: loadHistory(env.DataDir, env.Warn),
		})
		runloop.Run(ctx, screen, session, input.Translate)
	})
}
