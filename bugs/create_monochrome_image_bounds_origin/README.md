# CreateMonochromeImage returns a blank or shifted image when the source bounds do not start at (0, 0)

- **Shows as:** wrong result, `icon (4,4)-(8,8): got 0 opaque pixels, want 16`
- **Where:** `basicwidget/resourceimage.go:68`, in `CreateMonochromeImage`
- **Found at:** upstream `00a8a2c3be0a` (2026-11-17)
- **Needs:** nothing, no window and no input

## What happens

`basicwidget.CreateMonochromeImage` reads the source image at
coordinates that start at (0, 0), whatever the source's bounds are.
For a source whose `Bounds().Min` is not (0, 0), such as an icon cut
out of an atlas with `SubImage`, it reads pixels outside the source or
at the wrong offset. The result has the right bounds and the wrong
content. For an `*image.RGBA` source it is fully transparent when the
source's bounds do not overlap the rectangle from (0, 0) to
(width, height), and shifted and clipped when they overlap part of it.
There is no error and no panic.

## What should happen

The result should hold the source's pixels, recoloured, at the same
coordinates as in the source. Two icons cut from the same atlas with
the same content should give the same result, wherever they sit in the
atlas.

## Reproduction

```sh
cd bugs/create_monochrome_image_bounds_origin/repro
go run .
```

```go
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
```

Output:

```text
icon (0,0)-(4,4): 16 opaque pixels
icon (4,4)-(8,8): got 0 opaque pixels, want 16
exit status 1
```

The atlas is 8 by 8 pixels, all opaque white. The program cuts two
icons of 4 by 4 pixels from it and converts each one. The icon at the
atlas origin comes out right, with 16 opaque pixels. The icon at
(4, 4) comes out with none, although every pixel of its source is
opaque. The two calls differ only in where the icon's bounds start.

The same blank result appeared in a separate run with a source made by
`image.NewRGBA(image.Rect(4, 4, 8, 8))`, so `SubImage` is not needed.
In another separate run, with an icon cut at `image.Rect(2, 2, 6, 6)`
from an atlas whose pixels all have different alpha values, the result
was shifted and clipped: its pixels (4, 4), (5, 4), (4, 5) and (5, 5)
held the source's pixels (2, 2), (3, 2), (2, 3) and (3, 3), and its
other twelve pixels were transparent.

## Why it happens

`CreateMonochromeImage` takes the source's bounds
(`basicwidget/resourceimage.go:64`) and loops `j` from 0 to
`bounds.Dy()` and `i` from 0 to `bounds.Dx()`
(`basicwidget/resourceimage.go:66` and `:67`). So `i` and `j` are
offsets inside the bounds. It then reads the source with those offsets
as if they were image coordinates (`basicwidget/resourceimage.go:68`):

```go
_, _, _, a := img.At(i, j).RGBA()
```

The read should be at `bounds.Min.X+i` and `bounds.Min.Y+j`. For the
icon at (4, 4) to (8, 8), every read is at a point from (0, 0) to
(3, 3), which is outside the icon. `At` on an `*image.RGBA` returns the
zero colour for a point outside its `Rect`, so `a` is 0 and line 69
skips every pixel.

The write side is right. The pixel buffer is indexed by the offsets
(`basicwidget/resourceimage.go:73` to `:76`) and the result is built
with `Rect: bounds` (`basicwidget/resourceimage.go:83`), so the result
keeps the source's origin. Only the read ignores it.

## Why it is a bug

The strongest objection is that the function is meant for decoded icon
files, as in `resourceImages.Get` (`basicwidget/resourceimage.go:51`)
and the examples, and a decoded PNG always starts at (0, 0), so a
caller should not pass anything else.

The answer is that the function is exported, has no documentation, and
takes an `image.Image`. The standard library says of
`image.Image.Bounds`: "The bounds do not necessarily contain the point
(0, 0)." Cutting icons out of one atlas with `SubImage` is a common way
to load them, and it gives exactly such images. The function itself
keeps the source's bounds in its result, which only matters for a
source that does not start at (0, 0), so the origin was meant to be
carried through. And the failure is silent: the caller gets an image of
the right size with nothing in it, and finds out only when an icon is
missing on screen.
