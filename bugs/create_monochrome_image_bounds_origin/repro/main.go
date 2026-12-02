package main

import (
	"fmt"
	"image"
	"os"

	"github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	atlas := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := range atlas.Pix {
		atlas.Pix[i] = 0xff
	}
	failed := false
	for _, bounds := range []image.Rectangle{image.Rect(0, 0, 4, 4), image.Rect(4, 4, 8, 8)} {
		got := opaquePixelCount(atlas.SubImage(bounds))
		want := bounds.Dx() * bounds.Dy()
		if got == want {
			fmt.Printf("icon %v: %d opaque pixels\n", bounds, got)
		} else {
			fmt.Printf("icon %v: got %d opaque pixels, want %d\n", bounds, got, want)
			failed = true
		}
	}
	if failed {
		os.Exit(1)
	}
}

func opaquePixelCount(icon image.Image) int {
	monochrome := basicwidget.CreateMonochromeImage(ebiten.ColorModeLight, icon)
	bounds := monochrome.Bounds()
	count := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, alpha := monochrome.At(x, y).RGBA()
			if alpha != 0 {
				count++
			}
		}
	}
	return count
}
