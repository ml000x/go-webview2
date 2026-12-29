//go:build windows

package edge

import (
	"os"
	"os/exec"
	"testing"

	"golang.org/x/sys/windows"
)

const focusChildEnv = "GO_WEBVIEW2_FOCUS_CHILD"

// The old behaviour was os.Exit(1), so the call has to run in a child process.
func TestFocusSurvivesMoveFocusError(t *testing.T) {
	if os.Getenv(focusChildEnv) == "1" {
		e := NewChromium()
		e.controller = &ICoreWebView2Controller{vtbl: &_ICoreWebView2ControllerVtbl{
			MoveFocus: NewComProc(func(this, reason uintptr) uintptr {
				return uintptr(windows.E_INVALIDARG)
			}),
		}}
		e.Focus()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestFocusSurvivesMoveFocusError$")
	cmd.Env = append(os.Environ(), focusChildEnv+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Focus ended the process: %v\n%s", err, out)
	}
}

func TestFocusWithoutController(t *testing.T) {
	NewChromium().Focus()
}
