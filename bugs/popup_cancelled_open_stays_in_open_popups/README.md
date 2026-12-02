# A Popup opened and closed within one tick stays in openPopups, and its next SetOpen(true) no longer suppresses a tooltip

- **Shows as:** wrong result, a tooltip is drawn over a popup that opened during the hover
- **Where:** `basicwidget/popup.go:521`, in `(*popup).close`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** a display and input. The program injects the input itself, through Ebitengine's headless host.

## What happens

`Popup.SetOpen(true)` followed by `Popup.SetOpen(false)` before the
popup's next `Tick` leaves the popup in the package's set of open
popups, although `IsOpen` reports false. The entry stays until the
popup is next shown and hidden again.

The next real `SetOpen(true)` on that popup then skips the step that
records when a non-subordinate popup opened. A `TooltipArea` whose
hover began before that open is therefore not held back, and its
tooltip appears on top of the popup.

## What should happen

An open that is cancelled before it took effect should leave no trace.
The popup's next open should record its tick, and the tooltip should
stay hidden. That is what the same steps do when the cancelled open is
left out: the first hover in the program below shows no tooltip.

## Reproduction

```sh
cd bugs/popup_cancelled_open_stays_in_open_popups/repro
GUIGUI_COLOR_MODE=dark xvfb-run -a -s "-screen 0 1280x1024x24" go run .
```

On a machine with a display, `go run .` is enough.

The program at the module root is the host. It builds the app in
`./guest` with the tag `ebitenginevmguest`, runs it without a window,
moves the cursor, presses keys, and counts the pixels of the tooltip in
the rendered frame.

The app has a modeless `Popup` over the upper half of the window and a
`TooltipArea` over the lower half. The tooltip's content is a magenta
rectangle. The key O opens the popup, C closes it, and B calls
`SetOpen(true)` and then `SetOpen(false)` in one handler.

The host does the same steps twice: put the cursor on the tooltip area,
wait 10 ticks, press O, wait 60 ticks, count the tooltip's pixels, then
press C and move the cursor away. Between the two rounds it presses B
once.

`main.go`:

```go
package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/vmhost"
)

const (
	screenWidth      = 640
	screenHeight     = 480
	ticksSettle      = 30
	ticksHoverBefore = 10
	ticksHoverAfter  = 60
	guestTimeout     = 10 * time.Second
)

type host struct {
	guest        *vmhost.GuestSession
	pixelsFirst  int
	pixelsSecond int
	scriptErr    error
	closeErr     error
}

func (host *host) Update() error {
	host.pixelsFirst, host.pixelsSecond, host.scriptErr = script(host.guest)
	host.closeErr = host.guest.Close()
	return ebiten.Termination
}

func (host *host) Draw(screen *ebiten.Image) {
}

func (host *host) Layout(outsideWidth int, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

func script(guest *vmhost.GuestSession) (int, int, error) {
	scale := ebiten.Monitor().DeviceScaleFactor()
	screen := ebiten.NewImage(int(screenWidth*scale), int(screenHeight*scale))
	if err := guest.SetOutsideScreen(screen); err != nil {
		return 0, 0, err
	}
	guest.AdvanceTicks(ticksSettle)

	pixelsFirst, err := hoverThenPopupOpen(guest, screen)
	if err != nil {
		return 0, 0, err
	}

	keyTap(guest, ebiten.KeyB)
	guest.AdvanceTicks(ticksSettle)

	pixelsSecond, err := hoverThenPopupOpen(guest, screen)
	if err != nil {
		return 0, 0, err
	}
	return pixelsFirst, pixelsSecond, nil
}

func hoverThenPopupOpen(guest *vmhost.GuestSession, screen *ebiten.Image) (int, error) {
	guest.MoveCursor(screenWidth/2, screenHeight*3/4)
	guest.AdvanceTicks(ticksHoverBefore)
	keyTap(guest, ebiten.KeyO)
	guest.AdvanceTicks(ticksHoverAfter)

	pixels, err := tooltipPixelCount(guest, screen)
	if err != nil {
		return 0, err
	}

	keyTap(guest, ebiten.KeyC)
	guest.MoveCursor(screenWidth/2, screenHeight/4)
	guest.AdvanceTicks(ticksSettle)
	return pixels, nil
}

func keyTap(guest *vmhost.GuestSession, key ebiten.Key) {
	guest.PressKey(key)
	guest.AdvanceTicks(1)
	guest.ReleaseKey(key)
	guest.AdvanceTicks(1)
}

func tooltipPixelCount(guest *vmhost.GuestSession, screen *ebiten.Image) (int, error) {
	guest.AdvanceFrame()
	if !guest.WaitFrame() {
		return 0, fmt.Errorf("the guest rendered no frame: %w", guest.Err())
	}
	if !guest.CompositeFrame() {
		return 0, errors.New("the guest frame was not composited")
	}
	bounds := screen.Bounds()
	pixels := make([]byte, 4*bounds.Dx()*bounds.Dy())
	screen.ReadPixels(pixels)

	count := 0
	for i := 0; i < len(pixels); i += 4 {
		if pixels[i] == 255 && pixels[i+1] == 0 && pixels[i+2] == 255 && pixels[i+3] == 255 {
			count++
		}
	}
	return count, nil
}

func guestStart(directory string) (*exec.Cmd, net.Conn, error) {
	binary := filepath.Join(directory, "guest")
	build := exec.Command("go", "build", "-tags", "ebitenginevmguest", "-o", binary, "./guest")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		return nil, nil, fmt.Errorf("building the guest failed: %w", err)
	}

	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: filepath.Join(directory, "socket"), Net: "unix"})
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = listener.Close() }()

	endpoint, err := vmhost.EndpointURLFromAddr(listener.Addr())
	if err != nil {
		return nil, nil, err
	}
	command := exec.Command(binary)
	command.Env = append(os.Environ(), "EBITENGINE_VM_ENDPOINT="+endpoint)
	command.Stderr = os.Stderr
	if err := command.Start(); err != nil {
		return nil, nil, err
	}
	if err := listener.SetDeadline(time.Now().Add(guestTimeout)); err != nil {
		_ = command.Process.Kill()
		return nil, nil, err
	}
	connection, err := listener.Accept()
	if err != nil {
		_ = command.Process.Kill()
		return nil, nil, fmt.Errorf("the guest did not connect: %w", err)
	}
	return command, connection, nil
}

func guestWait(command *exec.Cmd) error {
	timer := time.AfterFunc(guestTimeout, func() { _ = command.Process.Kill() })
	defer timer.Stop()
	return command.Wait()
}

func run() (int, int, error) {
	directory, err := os.MkdirTemp("", "repro")
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = os.RemoveAll(directory) }()

	command, connection, err := guestStart(directory)
	if err != nil {
		return 0, 0, err
	}
	guest, err := vmhost.NewGuestSession(connection, &vmhost.NewGuestSessionOptions{IdleTimeout: guestTimeout})
	if err != nil {
		_ = command.Process.Kill()
		return 0, 0, errors.Join(err, command.Wait())
	}

	host := &host{guest: guest}
	ebiten.SetWindowVisible(false)
	runErr := ebiten.RunGame(host)
	waitErr := guestWait(command)
	if err := errors.Join(runErr, host.scriptErr, host.closeErr, waitErr); err != nil {
		return 0, 0, err
	}
	return host.pixelsFirst, host.pixelsSecond, nil
}

func main() {
	pixelsFirst, pixelsSecond, err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "the reproduction could not run:", err)
		os.Exit(2)
	}
	fmt.Printf("first hover: %d tooltip pixels\n", pixelsFirst)
	fmt.Printf("second hover, after SetOpen(true) and SetOpen(false) in one tick: %d tooltip pixels\n", pixelsSecond)
	if pixelsFirst != 0 {
		fmt.Println("the tooltip was not suppressed in the first hover, so the two hovers cannot be compared")
		os.Exit(2)
	}
	if pixelsSecond != 0 {
		fmt.Println("got tooltip shown, want tooltip suppressed")
		os.Exit(1)
	}
}
```

`guest/main.go`:

```go
package main

import (
	"fmt"
	"image"
	"image/color"
	"os"

	"github.com/guigui-gui/guigui"
	"github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type marker struct {
	guigui.DefaultWidget
}

func (marker *marker) Measure(context *guigui.Context, constraints guigui.Constraints) image.Point {
	return image.Pt(120, 40)
}

func (marker *marker) Draw(context *guigui.Context, widgetBounds *guigui.WidgetBounds, dst *ebiten.Image) {
	dst.Fill(color.RGBA{R: 255, G: 0, B: 255, A: 255})
}

type root struct {
	guigui.DefaultWidget

	tooltipArea basicwidget.TooltipArea
	marker      marker
	popup       basicwidget.Popup
}

func (root *root) Build(context *guigui.Context, adder *guigui.ChildAdder) error {
	adder.AddWidget(&root.tooltipArea)
	adder.AddWidget(&root.popup)

	root.tooltipArea.SetContent(&root.marker)
	root.popup.SetModal(false)
	return nil
}

func (root *root) Layout(
	context *guigui.Context, widgetBounds *guigui.WidgetBounds, layouter *guigui.ChildLayouter,
) {
	bounds := widgetBounds.Bounds()
	middle := (bounds.Min.Y + bounds.Max.Y) / 2
	layouter.LayoutWidget(&root.popup, image.Rect(bounds.Min.X, bounds.Min.Y, bounds.Max.X, middle))
	layouter.LayoutWidget(&root.tooltipArea, image.Rect(bounds.Min.X, middle, bounds.Max.X, bounds.Max.Y))
}

func (root *root) HandleButtonInput(
	context *guigui.Context, widgetBounds *guigui.WidgetBounds,
) guigui.HandleInputResult {
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyO):
		root.popup.SetOpen(true)
	case inpututil.IsKeyJustPressed(ebiten.KeyC):
		root.popup.SetOpen(false)
	case inpututil.IsKeyJustPressed(ebiten.KeyB):
		root.popup.SetOpen(true)
		root.popup.SetOpen(false)
	default:
		return guigui.HandleInputResult{}
	}
	return guigui.HandleInputByWidget(root)
}

func main() {
	var root root
	if err := guigui.Run(&root, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

Output:

```text
first hover: 0 tooltip pixels
second hover, after SetOpen(true) and SetOpen(false) in one tick: 4323 tooltip pixels
got tooltip shown, want tooltip suppressed
exit status 1
```

The result was the same in three runs. In the second hover the magenta
tooltip is drawn inside the popup's area, at the bottom edge of the
upper half. Without `GUIGUI_COLOR_MODE=dark` the second count was 4332
and the verdict was the same.

Three variations were run to check the cause, and are not part of the
program. Without the key B, the second hover shows 0 tooltip pixels.
With O and then C two ticks later in place of B, so that the popup's
`Tick` runs between the two calls, the hover and O that follow show 0
tooltip pixels. With no popup opened at all, a hover shows the tooltip
(4323 pixels), so the hover itself works.

## Why it happens

1. `SetOpen(true)` (`basicwidget/popup.go:455`) sets `toOpen` (line
   465). The popup is not in `openPopups` yet and is not subordinate,
   so `lastNonSubordinatePopupOpenTick` is set to the current tick
   (lines 472 to 474). Then the popup is put into `openPopups` (line
   484).
2. `SetOpen(false)`, called before the popup's `Tick`, clears `toOpen`
   and sets `toClose` (lines 465 and 466). It does not touch
   `openPopups`.
3. `Tick` (line 545) sees `toClose` and calls `close` (lines 555 and
   556).
4. `close` (line 516) returns early at lines 521 to 523, because the
   popup never began to show and `openingCount` is 0. `hiding` stays
   false.
5. The only `delete(openPopups, p)` is at line 594. It runs inside
   `if p.hiding`, when a hide animation reaches zero. A popup that
   never showed never hides, so the entry stays.
6. At the next real `SetOpen(true)`, the test at line 472 finds the
   stale entry, and line 473 is skipped.
   `lastNonSubordinatePopupOpenTick` keeps the tick of the cancelled
   open.
7. A `TooltipArea` records its trigger tick when the hover starts
   (`basicwidget/tooltiparea.go:154`). When its delay ends it calls
   `SetOpen(true)` on its own popup (`tooltiparea.go:93`). The guard at
   `popup.go:458` refuses only if `lastNonSubordinatePopupOpenTick` is
   later than the trigger tick. The stale value is older than the
   hover, so the tooltip opens.

A temporary accessor for `len(openPopups)` and
`lastNonSubordinatePopupOpenTick`, added to the package with a Go
build overlay and not part of the program, showed the same under the
script above. B ran at tick 134. From that tick on the set held 1 popup
while `IsOpen` was false, and `lastNonSubordinatePopupOpenTick` was
134. The next press of O came at tick 176, and after it the value was
still 134. At tick 196 the set held 2 popups, which is when the
tooltip's popup opened.

The library leaves such an entry on its own too. `TooltipArea.Build`
opens its popup one tick after the delay ended (`tooltiparea.go:91` to
94). If the cursor leaves on that tick, `TooltipArea.Tick` calls
`SetOpen(false)` (`tooltiparea.go:168` to 170) before the popup's own
`Tick`, because a parent ticks before its children: `tickWidgets`
(`app.go:892`) walks `widgetList`, which is in depth-first order
(`app.go:116`). With the same accessor, a hover of exactly 30 ticks
left 1 entry in `openPopups` with no popup open, and hovers of 28, 29,
31, 32 and 33 ticks left 0. That entry belongs to a subordinate popup,
and no visible effect of it was found through the public API.

## Why it is a bug

The strongest objection is that no app opens and closes a popup within
one tick, and that the effect is only one tooltip.

`SetOpen` is written for exactly this sequence. `requestedOpen`
(`popup.go:493`) looks at `toOpen` and `toClose` first, so that a
second call before `Tick` can cancel the first. Two handlers that run
in the same tick and disagree are enough, and `TooltipArea` does it by
itself when the cursor leaves at the wrong tick.

The comment on `openPopups` says it "holds every currently-open
popup". After the sequence, `IsOpen` reports false and the popup is
still in the set, so the set breaks its own description.

The comment at `popup.go:456` says a subordinate popup "must not cover
a non-subordinate popup that opened after its trigger began". The
program shows exactly that being covered. The same user steps give two
results, and the only difference is an earlier pair of calls that
should have cancelled out.

The visible effect needs a modeless popup, set with the public
`SetModal(false)`. With a modal popup, the key B followed by the hover
and O showed 0 tooltip pixels. By reading the code, that is because a
modal popup adds a background over the whole app (`popup.go:347`),
which ends the hover (`tooltiparea.go:64`) before the tooltip's delay
ends.
