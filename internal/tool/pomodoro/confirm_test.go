package pomodoro

import (
	"regexp"
	"strings"
	"testing"

	"github.com/hatus/go-libs/tui/canvas"
	"github.com/hatus/go-libs/tui/screentest"
)

func TestConfirmBox(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {22, 12}} {
		_, screen := screentest.New(t, size[0], size[1])
		target := canvas.New(screen)
		confirmBox(target, "Pular?", "O ciclo atual será descartado.")
		var frame strings.Builder
		cols, rows := target.Size()
		for y := range rows {
			for x := range cols {
				glyph, _, _ := target.At(x, y)
				frame.WriteString(glyph)
			}
			frame.WriteByte('\n')
		}
		got := frame.String()
		for _, pattern := range []string{`Pular\?`, `Enter +Sim`, `Esc +Não`} {
			if !regexp.MustCompile(pattern).MatchString(got) {
				t.Errorf("%q não está em\n%s", pattern, got)
			}
		}
		if strings.Contains(got, "…") {
			t.Errorf("texto cortado\n%s", got)
		}
	}
}
