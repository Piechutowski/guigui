# Text.prevWordStart never returns when the caret is in a line with invalid UTF-8, so Ctrl+Left freezes the app

- **Shows as:** hang, `hang: Ctrl+Left in a line with invalid UTF-8 did not return within 5 seconds`
- **Where:** `basicwidget/internal/textwidget/textinput.go:74`, in `(*Text).prevWordStart`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** a display and input

## What happens

A selectable `basicwidget.Text` shows two lines, `cafe latte` and
`caf\xe9 latte`. The second line holds the byte `0xE9`, which is "é" in
Latin-1 and is not valid UTF-8. The user clicks in the text, moves the
caret to the end of the second line and presses Ctrl+Left.

The tick that handles the key never ends. The main goroutine loops
inside `prevWordStart`, so the app runs no further tick and draws no
further frame. It has to be killed.

The text here is not editable. Showing such bytes and letting the user
select them is enough. The same script, run against a multiline
`basicwidget.TextInput` with the same value, hangs the same way. That
run also logs `ERROR textinput: TextBeforeCaret is not valid UTF-8`
many times while the input has the focus, before Ctrl+Left is pressed.
The text of that message is in Ebitengine's `exp/textinput`
(`session.go:137`). The app keeps running after it. The `Text` of this
reproduction logs nothing.

The caret does not have to be at the end of the line. A test placed
inside the package, calling `prevWordStart` directly on the single line
`caf\xe9 latte`, did not return within one second for the caret at
bytes 1, 4 and 10. It returned at byte 0.

The first byte of the line is an exception when the line before it is
valid. The same test on the two-line value returned 5 for the caret at
byte 11, the first byte of the second line, because the step back from
there reads the first line. It did not return for the caret at bytes 12
and 21.

Three more key chords call the same function: Option+Left in Command
mode (`textinput.go:626`), and Alt+B in Emacs mode or
Control+Option+B in Command mode (`textinput.go:696`). Each also works
with Shift. Only Ctrl+Left was run.

## What should happen

Ctrl+Left should end the tick. Where the caret lands in a line that
cannot be segmented is upstream's choice: the start of the line, one
byte back, or no move at all.

The two forward functions already make that choice. `nextWordEnd` and
`nextWordStart` leave their loop when the grapheme step makes no
progress (`textinput.go:97` and `textinput.go:168`). `prevWordStart`
has no such check. In a variant of the script, Ctrl+Right with the
caret at byte 5 walked into the second line and returned, with the
caret at byte 21.

## Reproduction

The program at the module root is a headless host. It builds `./guest`,
which is the app under test, runs it through Ebitengine's `exp/vmhost`,
and injects one mouse click and the key presses. The guest prints its
selection once per tick and the host reads it.

The host checks every step before the last one:

1. A click in the text gives it the focus.
2. Ctrl+Home puts the caret at byte 0.
3. Ctrl+Right moves it to byte 5, the start of `latte` in the first
   line. Word motion works in a valid line.
4. Ctrl+Left moves it back to byte 0. So does the backward motion.
5. Ctrl+End puts it at byte 21, the end of the second line.
6. Ctrl+Left. The host gives this step 5 seconds. Then it kills the
   guest and reports the hang.

The guest sets `KeyBindingModeControlDefault`, so the same keys work on
every system, macOS included. The guest also ends itself after 60
seconds, so a host that is interrupted leaves no spinning process.

```sh
cd bugs/text_prev_word_start_hangs_on_invalid_utf8/repro
GUIGUI_COLOR_MODE=dark xvfb-run -a -s "-screen 0 1280x1024x24" go run .
```

Exit status 0 means the defect is absent, 1 means it shows, 2 means the
harness itself failed.

`main.go`, the host:

```go
package main

import (
	"bufio"
	"errors"
	"fmt"
	"image"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/vmhost"
)

const (
	windowWidth  = 640
	windowHeight = 480

	settleTickCount = 10

	acceptTimeout    = 20 * time.Second
	guestIdleTimeout = 20 * time.Second
	guestExitTimeout = 30 * time.Second
	hangTimeout      = 5 * time.Second
	runTimeout       = 45 * time.Second
)

var (
	errHang   = errors.New("the guest did not finish the tick")
	textPoint = image.Pt(100, 20)
)

type step struct {
	name      string
	key       ebiten.Key
	caretWant int
}

var stepsBeforeHang = []step{
	{name: "Ctrl+Home", key: ebiten.KeyHome, caretWant: 0},
	{name: "Ctrl+Right", key: ebiten.KeyArrowRight, caretWant: 5},
	{name: "Ctrl+Left", key: ebiten.KeyArrowLeft, caretWant: 0},
	{name: "Ctrl+End", key: ebiten.KeyEnd, caretWant: 21},
}

type guestProcess struct {
	command    *exec.Cmd
	connection net.Conn
	output     *bufio.Reader
}

type driver struct {
	session *vmhost.GuestSession
	guest   guestProcess
	caret   int

	finished bool
	closed   bool
	closeErr error
}

func (driver *driver) ticksAdvance(count int) error {
	for tick := 0; tick < count; tick++ {
		driver.session.AdvanceTicks(1)
		if !driver.session.WaitTicks() {
			return fmt.Errorf("a tick did not run: %w", driver.session.Err())
		}
		line, err := driver.guest.output.ReadString('\n')
		if err != nil {
			return fmt.Errorf("reading the selection the guest prints failed: %w", err)
		}
		var start, end int
		if _, err := fmt.Sscan(line, &start, &end); err != nil {
			return fmt.Errorf("the guest printed %q: %w", line, err)
		}
		if start != end {
			return fmt.Errorf("the guest selects bytes %d to %d, want a caret", start, end)
		}
		driver.caret = end
	}
	return nil
}

func (driver *driver) click(point image.Point) error {
	driver.session.MoveCursor(float64(point.X), float64(point.Y))
	if err := driver.ticksAdvance(1); err != nil {
		return err
	}
	driver.session.PressMouseButton(ebiten.MouseButtonLeft)
	if err := driver.ticksAdvance(1); err != nil {
		return err
	}
	driver.session.ReleaseMouseButton(ebiten.MouseButtonLeft)
	return driver.ticksAdvance(settleTickCount)
}

func (driver *driver) controlPress(key ebiten.Key) error {
	driver.session.PressKey(ebiten.KeyControlLeft)
	driver.session.PressKey(key)
	if err := driver.ticksAdvance(1); err != nil {
		return err
	}
	driver.session.ReleaseKey(key)
	driver.session.ReleaseKey(ebiten.KeyControlLeft)
	return driver.ticksAdvance(settleTickCount)
}

func (driver *driver) script() error {
	if err := driver.ticksAdvance(settleTickCount); err != nil {
		return err
	}
	if err := driver.click(textPoint); err != nil {
		return err
	}
	fmt.Printf("caret at byte %d after a click in the text\n", driver.caret)
	for _, step := range stepsBeforeHang {
		if err := driver.controlPress(step.key); err != nil {
			return err
		}
		fmt.Printf("caret at byte %d after %s\n", driver.caret, step.name)
		if driver.caret != step.caretWant {
			return fmt.Errorf("the caret is at byte %d after %s, want %d", driver.caret, step.name, step.caretWant)
		}
	}

	process := driver.guest.command.Process
	timer := time.AfterFunc(hangTimeout, func() {
		_ = process.Kill()
	})
	err := driver.controlPress(ebiten.KeyArrowLeft)
	if !timer.Stop() {
		return errHang
	}
	if err != nil {
		return err
	}
	fmt.Printf("caret at byte %d after Ctrl+Left in the line with invalid UTF-8\n", driver.caret)
	return nil
}

func (driver *driver) Update() error {
	defer func() {
		driver.closeErr = driver.session.Close()
		driver.closed = true
	}()

	scale := ebiten.Monitor().DeviceScaleFactor()
	screen := ebiten.NewImage(int(windowWidth*scale), int(windowHeight*scale))
	if err := driver.session.SetOutsideScreen(screen); err != nil {
		return err
	}
	if err := driver.script(); err != nil {
		return err
	}
	driver.finished = true
	return ebiten.Termination
}

func (driver *driver) Draw(screen *ebiten.Image) {
}

func (driver *driver) Layout(outsideWidth int, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

func guestBuild(directory string) (string, error) {
	binary := filepath.Join(directory, "guest")
	build := exec.Command("go", "build", "-tags", "ebitenginevmguest", "-o", binary, "./guest")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		return "", fmt.Errorf("building the guest failed: %w", err)
	}
	return binary, nil
}

func guestStart(directory string) (guestProcess, error) {
	listener, err := net.Listen("unix", filepath.Join(directory, "g.sock"))
	if err != nil {
		return guestProcess{}, err
	}
	defer func() { _ = listener.Close() }()

	endpoint, err := vmhost.EndpointURLFromAddr(listener.Addr())
	if err != nil {
		return guestProcess{}, err
	}
	binary, err := guestBuild(directory)
	if err != nil {
		return guestProcess{}, err
	}
	command := exec.Command(binary)
	command.Env = append(os.Environ(), "EBITENGINE_VM_ENDPOINT="+endpoint)
	command.Stderr = os.Stderr
	output, err := command.StdoutPipe()
	if err != nil {
		return guestProcess{}, err
	}
	if err := command.Start(); err != nil {
		return guestProcess{}, err
	}
	if err := listener.(*net.UnixListener).SetDeadline(time.Now().Add(acceptTimeout)); err != nil {
		_ = command.Process.Kill()
		return guestProcess{}, err
	}
	connection, err := listener.Accept()
	if err != nil {
		_ = command.Process.Kill()
		return guestProcess{}, fmt.Errorf("accepting the guest failed: %w", err)
	}
	return guestProcess{command: command, connection: connection, output: bufio.NewReader(output)}, nil
}

func guestWait(command *exec.Cmd) error {
	done := make(chan error, 1)
	go func() {
		done <- command.Wait()
	}()
	select {
	case err := <-done:
		return err
	case <-time.After(guestExitTimeout):
		_ = command.Process.Kill()
		<-done
		return errors.New("the guest did not exit after its session closed")
	}
}

func run() error {
	directory, err := os.MkdirTemp("", "vg")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(directory) }()

	guest, err := guestStart(directory)
	if err != nil {
		return err
	}
	session, err := vmhost.NewGuestSession(guest.connection, &vmhost.NewGuestSessionOptions{
		IdleTimeout: guestIdleTimeout,
	})
	if err != nil {
		_ = guest.command.Process.Kill()
		return err
	}
	driver := &driver{session: session, guest: guest}

	ebiten.SetWindowVisible(false)
	runErr := ebiten.RunGame(driver)
	if !driver.closed {
		_ = guest.command.Process.Kill()
	}
	waitErr := guestWait(guest.command)
	if runErr != nil {
		return fmt.Errorf("the host run failed: %w", runErr)
	}
	if !driver.finished {
		return fmt.Errorf("the run did not finish: %w", session.Err())
	}
	if driver.closeErr != nil {
		return fmt.Errorf("closing the session failed: %w", driver.closeErr)
	}
	if waitErr != nil {
		return fmt.Errorf("the guest exited with an error: %w", waitErr)
	}
	return nil
}

func main() {
	time.AfterFunc(runTimeout, func() {
		fmt.Println("harness: the run did not finish within", runTimeout)
		os.Exit(2)
	})
	err := run()
	if errors.Is(err, errHang) {
		seconds := int(hangTimeout / time.Second)
		fmt.Printf("hang: Ctrl+Left in a line with invalid UTF-8 did not return within %d seconds\n", seconds)
		os.Exit(1)
	}
	if err != nil {
		fmt.Println("harness:", err)
		os.Exit(2)
	}
}
```

`guest/main.go`, the app under test:

```go
package main

import (
	"fmt"
	"image"
	"os"
	"time"

	"github.com/guigui-gui/guigui"
	"github.com/guigui-gui/guigui/basicwidget"
)

const (
	windowWidth  = 640
	windowHeight = 480
	lifetimeMax  = 60 * time.Second

	value = "cafe latte\ncaf\xe9 latte"
)

type root struct {
	guigui.DefaultWidget

	text basicwidget.Text
}

func (root *root) Build(context *guigui.Context, adder *guigui.ChildAdder) error {
	context.SetPreferredKeyBindingMode(guigui.KeyBindingModeControlDefault)
	adder.AddWidget(&root.text)
	root.text.SetSelectable(true)
	root.text.SetMultiline(true)
	root.text.SetValue(value)
	return nil
}

func (root *root) Layout(
	context *guigui.Context, widgetBounds *guigui.WidgetBounds, layouter *guigui.ChildLayouter,
) {
	layouter.LayoutWidget(&root.text, widgetBounds.Bounds())
}

func (root *root) Tick(context *guigui.Context, widgetBounds *guigui.WidgetBounds) error {
	start, end := root.text.Selection()
	_, err := fmt.Println(start, end)
	return err
}

func main() {
	time.AfterFunc(lifetimeMax, func() {
		os.Exit(2)
	})
	var root root
	err := guigui.Run(&root, &guigui.RunOptions{
		Title:      "repro guest",
		WindowSize: image.Pt(windowWidth, windowHeight),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

Output:

```text
caret at byte 21 after a click in the text
caret at byte 0 after Ctrl+Home
caret at byte 5 after Ctrl+Right
caret at byte 0 after Ctrl+Left
caret at byte 21 after Ctrl+End
hang: Ctrl+Left in a line with invalid UTF-8 did not return within 5 seconds
exit status 1
```

With the second line of `value` changed to `cafe latte` in the guest,
and nothing else changed, the last step returns and the program exits
with status 0. Its last line is then:

```text
caret at byte 16 after Ctrl+Left in the line with invalid UTF-8
```

## Why it happens

The loop of `prevWordStart` (`textinput.go:74`):

```go
for position > 0 {
	prev := t.prevPositionOnGraphemes(position)
	if s, e := t.findWordBoundaries(prev); e > s {
		return s
	}
	position = prev
}
return 0
```

With the caret in a line that is not valid UTF-8:

1. `prevPositionOnGraphemes` (`textinput.go:48`) hands the logical line
   that holds `position-1` to `textutil.PrevPositionOnGraphemes`. That
   function returns the position it was given when the line is not
   valid UTF-8 (`basicwidget/internal/textutil/grapheme.go:9`). So
   `prev == position`.
2. `findWordBoundaries` (`textinput.go:23`) hands the logical line that
   holds `prev` to `textutil.FindWordBoundaries`. That function returns
   `(idx, idx)` when the line is not valid UTF-8
   (`basicwidget/internal/textutil/textutil.go:819`). So `e > s` is
   false.
3. `position = prev` (`textinput.go:79`) changes nothing, and
   `position > 0` still holds. The next pass is the same as this one.

The key handlers reach the loop through `navigateBackward`
(`textinput.go:245`), from `textinput.go:626`, `textinput.go:661` and
`textinput.go:696`.

A variant of the host that sends SIGQUIT to the guest, instead of
killing it, shows where the guest is. This is the top of goroutine 1,
with the paths shortened and the `gp`, `mp`, `fp`, `sp` and `pc`
fields removed:

```text
goroutine 1 [running, locked to thread]:
unicode/utf8.ValidString({0x2014d2346064?, 0x2?})
	unicode/utf8/utf8.go:544
textutil.FindWordBoundaries({0x2014d2346064, 0xa}, 0xa)
	basicwidget/internal/textutil/textutil.go:819
textwidget.(*Text).findWordBoundaries(0x2014d2abfb78?, 0x15)
	basicwidget/internal/textwidget/textinput.go:25
textwidget.(*Text).prevWordStart(0x2014d2abfb78, 0x2014d2a5af78?)
	basicwidget/internal/textwidget/textinput.go:76
textwidget.(*Text).handleButtonInput.func11(0x807620?)
	basicwidget/internal/textwidget/textinput.go:661
textwidget.(*Text).navigateBackward(0x2014d2abfb78, 0x0, 0x7f744970c108?)
	basicwidget/internal/textwidget/textinput.go:245
textwidget.(*Text).handleButtonInput(0x2014d2abfb78, 0x11f30b0, 0x2014d2abfd08)
	basicwidget/internal/textwidget/textinput.go:660
textwidget.(*Text).HandleButtonInput(0x2014d2abfb78, 0x11f30b0, 0x2014d2abfd08)
	basicwidget/internal/textwidget/textinput.go:403
guigui.(*app).doHandleInputWidget(0x11f30a0, 0x1, {0x10e98b0, 0x2014d2abfb78}, 0x0, 0x0)
	app.go:857
```

`0x15` is 21, the caret. `0xa` is 10, the length of the second line and
the caret's offset in it.

The loop keeps nothing it allocates. The resident memory of the hung
guest was 34 MB after 5 seconds. The app does not run out of memory. It
spins until it is killed.

## Why it is a bug

The strongest objection is that a Go string should be valid UTF-8, so
the caller broke a precondition. Four answers:

- No such precondition is written. `SetValue` has no documentation.
  `ReadValueFrom` is documented as taking "the bytes read from r"
  (`basicwidget/text.go:363`). Bytes from a file, a socket or the
  clipboard are not under the app's control, and one Latin-1 byte in
  them is common.
- The code treats invalid UTF-8 as a case to survive. Both `textutil`
  functions in the loop test for it on purpose, each with a comment
  that says why (`grapheme.go:9`, `textutil.go:819`).
  `TestAutoWrapInvalidUTF8` (`basicwidget/internal/textutil/textutil_test.go:98`)
  requires that wrapping such text "must not panic".
  `TestSetSelectionSnapsToRuneBoundaries`
  (`basicwidget/internal/textwidget/selection_test.go:172`) uses this
  very value, `caf\xe9 latte`, in an editable text.
- The forward functions have the check that the backward one lacks. So
  the missing check is an omission, not a decision.
- Even if invalid UTF-8 were to be refused, an endless loop is not a
  refusal. One key press freezes the whole app, with no message, far
  from the place where the bytes came in.
