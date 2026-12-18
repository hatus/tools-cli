package pomodoro

import (
	"errors"
	"slices"
	"testing"
	"time"
)

type notifyRig struct {
	argvs    [][]string
	warnings []string
	*notifier
}

func newNotifyRig(goos string, lookErr, waitErr error) *notifyRig {
	testRig := &notifyRig{}
	deps := processDeps{
		lookPath: func(name string) (string, error) { return name, lookErr },
		start: func(argv []string) (func() error, error) {
			testRig.argvs = append(testRig.argvs, argv)
			return func() error { return waitErr }, nil
		},
	}
	warn := func(text string) { testRig.warnings = append(testRig.warnings, text) }
	testRig.notifier = &notifier{launcher: newLauncher(notifyFailed, warn, deps), goos: goos}
	return testRig
}

func TestNotifyCommand(t *testing.T) {
	hostile := `"; do shell script "x`
	for goos, want := range map[string][]string{
		"linux": {"notify-send", "--", "Pomodoro", hostile},
		"darwin": {
			"/usr/bin/osascript", "-e", "on run argv", "-e",
			"display notification (item 1 of argv) with title (item 2 of argv)",
			"-e", "end run", hostile, "Pomodoro",
		},
	} {
		testRig := newNotifyRig(goos, nil, nil)
		testRig.send("Pomodoro", hostile)
		if len(testRig.argvs) != 1 || !slices.Equal(testRig.argvs[0], want) {
			t.Errorf("%s: %q", goos, testRig.argvs)
		}
	}
}

func TestNotifyWithoutProgramWarnsOnce(t *testing.T) {
	testRig := newNotifyRig("linux", errors.New("não instalado"), nil)
	testRig.send("a", "b")
	testRig.send("a", "b")
	want := []string{notifyFailed + ": notify-send: não instalado"}
	if len(testRig.argvs) != 0 || !slices.Equal(testRig.warnings, want) {
		t.Errorf("%v %v", testRig.argvs, testRig.warnings)
	}
}

func TestNotifyFailureIsReported(t *testing.T) {
	testRig := newNotifyRig("linux", nil, errors.New("exit status 1"))
	testRig.send("a", "b")
	deadline := time.Now().Add(time.Second)
	for len(testRig.warnings) == 0 && time.Now().Before(deadline) {
		testRig.report()
		time.Sleep(time.Millisecond)
	}
	if !slices.Equal(testRig.warnings, []string{notifyFailed + ": notify-send: exit status 1"}) {
		t.Errorf("avisos %v", testRig.warnings)
	}
}

func TestExpandHome(t *testing.T) {
	t.Setenv("HOME", "/h")
	for path, want := range map[string]string{"~/bin/x": "/h/bin/x", "/abs": "/abs", "nome": "nome", "~outro": "~outro"} {
		if got := expandHome(path); got != want {
			t.Errorf("expandHome(%q) = %q", path, got)
		}
	}
}
