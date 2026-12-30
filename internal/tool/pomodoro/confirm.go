package pomodoro

import (
	"github.com/hatus/go-libs/tui"
	"github.com/hatus/go-libs/tui/canvas"
)

// confirmBox pergunta antes de uma ação que descarta o ciclo em andamento.
func confirmBox(target canvas.Canvas, title, warning string) {
	tui.Dialog{Title: title, TitleStyle: tui.Title(), Sections: [][]tui.Row{
		{tui.Say(warning)}, {tui.Action("Enter", "Sim"), tui.Action("Esc", "Não")},
	}}.Draw(target, tui.Area{})
}
