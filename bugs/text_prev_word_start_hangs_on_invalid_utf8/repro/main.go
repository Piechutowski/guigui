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
