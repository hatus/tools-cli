package pomodoro

import (
	"maps"
	"testing"

	"github.com/hatus/tools-cli/internal/config"
)

func TestParseArgs(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want config.Values
		ok   bool
	}{
		{nil, config.Values{}, true},
		{[]string{"50", "10"}, config.Values{focusKey: 50, shortBreakKey: 10}, true},
		{[]string{"50", "10", "30"}, config.Values{focusKey: 50, shortBreakKey: 10, longBreakKey: 30}, true},
		{args: []string{"0"}},
		{args: []string{"181"}},
		{args: []string{"25", "61"}},
		{args: []string{"abc"}},
		{args: []string{"1", "1", "1", "1"}},
	} {
		got, ok := parseArgs(tc.args)
		if ok != tc.ok || !maps.Equal(got, tc.want) {
			t.Errorf("%v: %v, %v", tc.args, got, ok)
		}
	}
}
