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
