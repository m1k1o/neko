package xorg

import (
	"bufio"
	"os/exec"
	"strings"
	"testing"

	"github.com/m1k1o/neko/server/pkg/types"
	"github.com/m1k1o/neko/server/pkg/xevent"
)

// startXvfb runs a virtual X server for the test and returns its display name.
func startXvfb(t *testing.T) string {
	t.Helper()

	path, err := exec.LookPath("Xvfb")
	if err != nil {
		t.Skip("Xvfb is not installed")
	}

	// let the server choose a free display and print its number once it is ready
	cmd := exec.Command(path, "-displayfd", "1", "-screen", "0", "1920x1080x24")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})

	number, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil {
		t.Fatalf("Xvfb did not start: %v", err)
	}
	return ":" + strings.TrimSpace(number)
}

// A size without an existing mode must be accepted at the requested rate, and
// the screen must really run at it.
func TestChangeScreenSizeNewMode(t *testing.T) {
	// DisplayOpen returns true when the display could not be opened
	if DisplayOpen(startXvfb(t)) {
		t.Fatal("unable to open display")
	}
	defer DisplayClose()

	// an unsupported rate is an X error, and the default error handler exits
	xevent.SetupErrorHandler()

	for _, size := range []types.ScreenSize{
		{Width: 392, Height: 700, Rate: 30},
		{Width: 840, Height: 390, Rate: 30},
		{Width: 384, Height: 844, Rate: 30},
		// same size at another rate, and back to the mode created above
		{Width: 392, Height: 700, Rate: 60},
		{Width: 392, Height: 700, Rate: 30},
	} {
		got, err := ChangeScreenSize(size)
		if err != nil {
			t.Errorf("ChangeScreenSize(%s): %v", size.String(), err)
			continue
		}
		if got != size {
			t.Errorf("ChangeScreenSize(%s) = %s", size.String(), got.String())
		}
		if current := GetScreenSize(); current != size {
			t.Errorf("GetScreenSize() = %s, want %s", current.String(), size.String())
		}
	}
}
