// Package look is what the board and the stones look like. The wooden board with its two stones are pictures made by
// tools/looks.py; the plain and the colour ones are drawn here, in the hues the panel shows as they are.
package look

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // the board
	_ "image/png"  // the stones
	"io/fs"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"

	"inkgo/internal/application"
	"inkgo/internal/domain/goban"
)

//go:embed art
var art embed.FS

// The pictures the wood look needs, the stones by their side.
const ground = "board.jpg"

var stones = [2]string{"black.png", "white.png"}

type stoneKey struct {
	look application.Look
	side goban.Side
	px   int
}

type groundKey struct {
	look application.Look
	side int
}

type boardKey struct {
	groundKey
	size    goban.Size
	letters bool
}

// mostKept is how many boards are remembered. One of a page's whole width weighs ten megabytes.
const mostKept = 12

// Art draws boards and stones, keeping each it has made: one goroutine uses it.
type Art struct {
	fonts    *canvas.Fonts
	pictures map[string]image.Image
	grounds  map[groundKey]*image.RGBA
	boards   map[boardKey]*image.RGBA
	stones   map[stoneKey]*image.RGBA
	bare     bool // a picture is missing
}

// New reads the pictures of the wood look. Where one cannot be read the error names it and the colour look,
// which needs none, stands in for the wood one.
func New(f *canvas.Fonts) (*Art, error) { return from(f, art) }

func from(f *canvas.Fonts, files fs.FS) (*Art, error) {
	a := &Art{
		fonts: f, pictures: map[string]image.Image{}, grounds: map[groundKey]*image.RGBA{},
		boards: map[boardKey]*image.RGBA{}, stones: map[stoneKey]*image.RGBA{},
	}
	var bad error
	for _, name := range append(stones[:], ground) {
		data, err := fs.ReadFile(files, "art/"+name)
		if err == nil {
			a.pictures[name], _, err = image.Decode(bytes.NewReader(data))
		}
		if err != nil {
			bad = errors.Join(bad, fmt.Errorf("the picture %s: %w", name, err))
		}
	}
	a.bare = bad != nil
	return a, bad
}

// can is the look asked for, else the one that needs no picture.
func (a *Art) can(look application.Look) application.Look {
	if look == application.Wood && a.bare {
		return application.Colour
	}
	return look
}

// radius is that of a stone in the square its picture has, which leaves room for its shadow.
const radius = 0.435

// Stone draws a stone in the middle of r, as large as its picture goes there.
func (a *Art) Stone(c canvas.Canvas, r image.Rectangle, look application.Look, side goban.Side) {
	a.put(c, [2]float64{float64(r.Min.X+r.Max.X) / 2, float64(r.Min.Y+r.Max.Y) / 2}, a.stone(a.can(look), side, min(r.Dx(), r.Dy())))
}

// put draws a stone about a place.
func (a *Art) put(c canvas.Canvas, m [2]float64, img *image.RGBA) {
	half := float64(img.Rect.Dx()) / 2
	c.Picture(img, img.Rect.Add(image.Pt(int(math.Round(m[0]-half)), int(math.Round(m[1]-half)))))
}

// stone is a stone in a square of px.
func (a *Art) stone(look application.Look, side goban.Side, px int) *image.RGBA {
	k := stoneKey{look, side, max(1, px)}
	if img := a.stones[k]; img != nil {
		return img
	}
	var img *image.RGBA
	if look == application.Wood {
		img = image.NewRGBA(image.Rect(0, 0, k.px, k.px))
		canvas.Over(a.fonts, img).Picture(a.pictures[stones[side]], img.Rect)
	} else {
		const edge = 0.058 // of the square
		dark, pale := theme.Black, theme.White
		if look == application.Colour {
			dark, pale = theme.Blue, theme.Yellow
		}
		c, n := canvas.New(a.fonts, k.px, k.px), float64(k.px)
		c.Disc(n/2, n/2, radius*n, theme.Black)
		fill := dark
		if side == goban.White {
			fill = pale
		}
		c.Disc(n/2, n/2, (radius-edge)*n, fill)
		img = c.Img
	}
	a.stones[k] = img
	return img
}

// ground is a board without its lines, so many pixels a side.
func (a *Art) ground(look application.Look, side int) *image.RGBA {
	k := groundKey{look, side}
	if g := a.grounds[k]; g != nil {
		return g
	}
	var img *image.RGBA
	if look == application.Wood {
		img = canvas.Fit(a.pictures[ground], image.Pt(side, side))
	} else {
		const from, edge = 2, 5
		c := canvas.NewWhite(a.fonts, side, side)
		c.Fill(c.Img.Rect.Inset(from), theme.Black)
		c.Fill(c.Img.Rect.Inset(from+edge), theme.White)
		img = c.Img
	}
	if len(a.grounds) >= mostKept {
		clear(a.grounds)
	}
	a.grounds[k] = img
	return img
}

// lined is a whole board without a stone.
func (a *Art) lined(b Placed, look application.Look, letters bool) *image.RGBA {
	k := boardKey{groundKey{look, b.Side}, b.Size, letters}
	if img := a.boards[k]; img != nil {
		return img
	}
	c := canvas.NewWhite(a.fonts, b.Side, b.Side)
	b.At = image.Point{}
	a.lines(c, b, look, letters)
	if len(a.boards) >= mostKept {
		clear(a.boards)
	}
	a.boards[k] = c.Img
	return c.Img
}
