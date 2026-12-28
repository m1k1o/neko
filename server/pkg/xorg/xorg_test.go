package xorg

import (
	"bufio"
	"os/exec"
	"strings"
	"testing"
	"time"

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

// Dynamically mapped keysyms (not present on the active keyboard layout) must
// flush the XKB map update and wait briefly before dispatching the first
// KeyPress so clients (such as GTK's input method in Chromium) can process
// XkbMapNotify and refresh their keymap. Subsequent presses of the same keysym
// and keys already on the layout must not incur this delay.
func TestKeyDownDynamicKeysymSettle(t *testing.T) {
	if DisplayOpen(startXvfb(t)) {
		t.Fatal("unable to open display")
	}
	defer DisplayClose()
	defer ResetKeys()

	xevent.SetupErrorHandler()

	const minSettleDelay = 25 * time.Millisecond

	// Key already present on the default US layout should not wait.
	start := time.Now()
	if err := KeyDown(0x0061); err != nil { // 'a'
		t.Fatalf("KeyDown('a'): %v", err)
	}
	if elapsed := time.Since(start); elapsed >= minSettleDelay {
		t.Errorf("layout key 'a' waited %v, want < %v", elapsed, minSettleDelay)
	}
	if err := KeyUp(0x0061); err != nil {
		t.Fatalf("KeyUp('a'): %v", err)
	}

	// Off-layout keysyms from issue #771: é, ж, 🙂.
	for _, tc := range []struct {
		name   string
		keysym uint32
	}{
		{name: "e-acute", keysym: 0x00e9},
		{name: "cyrillic-zhe", keysym: 0x01000436},
		{name: "slightly-smiling-face", keysym: 0x0101f642},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// First press dynamically maps a spare keycode and must wait for clients
			// to observe the XKB map change before sending the key event.
			start := time.Now()
			if err := KeyDown(tc.keysym); err != nil {
				t.Fatalf("first KeyDown(%#x): %v", tc.keysym, err)
			}
			if elapsed := time.Since(start); elapsed < minSettleDelay {
				t.Errorf("first KeyDown(%#x) returned in %v, want >= %v settle delay after XkbAddKeyKeysym", tc.keysym, elapsed, minSettleDelay)
			}

			// KeyUp reuses the mapped keycode and must not wait.
			start = time.Now()
			if err := KeyUp(tc.keysym); err != nil {
				t.Fatalf("first KeyUp(%#x): %v", tc.keysym, err)
			}
			if elapsed := time.Since(start); elapsed >= minSettleDelay {
				t.Errorf("first KeyUp(%#x) waited %v, want < %v", tc.keysym, elapsed, minSettleDelay)
			}

			// Second press finds the keysym already in the XKB map and must not wait.
			start = time.Now()
			if err := KeyDown(tc.keysym); err != nil {
				t.Fatalf("second KeyDown(%#x): %v", tc.keysym, err)
			}
			if elapsed := time.Since(start); elapsed >= minSettleDelay {
				t.Errorf("second KeyDown(%#x) waited %v, want < %v (already mapped)", tc.keysym, elapsed, minSettleDelay)
			}
			if err := KeyUp(tc.keysym); err != nil {
				t.Fatalf("second KeyUp(%#x): %v", tc.keysym, err)
			}
		})
	}
}
