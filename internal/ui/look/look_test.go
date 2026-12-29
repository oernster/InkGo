package look

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"remarkablepro-common/ui/canvas"

	"inkgo/internal/application"
	"inkgo/internal/domain/goban"
)

func fonts(t *testing.T) *canvas.Fonts {
	t.Helper()
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// drawn is a board with a stone of each colour at its left foot, at the size it has on a game's page.
func drawn(a *Art, look application.Look, s goban.Size) (*image.RGBA, Placed) {
	c := canvas.NewWhite(a.fonts, Full, Full)
	at := Placed{Side: Full, Size: s}
	board := goban.New(s).With(goban.Black, goban.Point{}).With(goban.White, goban.Point{Column: 1})
	a.Board(c, at, look, true, application.Shown{Board: board})
	return c.Img, at
}

// grey is the middle one of the grey values about a place, as far as is asked.
func grey(img *image.RGBA, x, y, r float64) int {
	var all []int
	for j := int(y - r); j <= int(y+r); j++ {
		for i := int(x - r); i <= int(x+r); i++ {
			all = append(all, int(color.GrayModel.Convert(img.RGBAAt(i, j)).(color.Gray).Y))
		}
	}
	slices.Sort(all)
	return all[len(all)/2]
}

// FR-101 and NFR-COLOUR-002, on every board in every look: Black from White, each from the board. In the looks
// without a picture White is as white as the board, so the ring round it has to tell them apart.
func TestToldApartWithoutColour(t *testing.T) {
	t.Parallel()
	const apart = 50
	a, err := New(fonts(t))
	if err != nil {
		t.Fatal(err)
	}
	for l := range application.Looks {
		for _, s := range goban.Sizes {
			img, b := drawn(a, l, s)
			far := b.Pitch() / 5
			at := func(column, row float64) int {
				m := b.Middle(goban.Point{})
				return grey(img, m[0]+column*b.Pitch(), m[1]-row*b.Pitch(), far)
			}
			black, white, empty := at(0, 0), at(1, 0), at(2.5, 1.5)
			if white-black < apart || empty-black < apart {
				t.Errorf("look %d on %s: greys %d, %d and %d", l, s.Name(), black, white, empty)
			}
			if l == application.Wood {
				if white-empty < apart/2 {
					t.Errorf("look %d on %s: White is %d on %d", l, s.Name(), white, empty)
				}
				continue
			}
			m := b.Middle(goban.Point{Column: 1})
			if ring := grey(img, m[0], m[1]-b.grid().stone/2+2, 1); ring > apart {
				t.Errorf("look %d on %s: the ring round White is %d", l, s.Name(), ring)
			}
		}
	}
}

// FR-103: stones on points side by side leave room between them.
func TestStonesNeverTouch(t *testing.T) {
	t.Parallel()
	for size, g := range grids {
		if g.stone >= g.pitch {
			t.Errorf("a stone on %s is %v wide, its points %v apart", size.Name(), g.stone, g.pitch)
		}
		if last := g.first + g.pitch*float64(size-1) + g.first; last != Full {
			t.Errorf("a board of %s is %v wide", size.Name(), last)
		}
	}
}

// A picture that is missing or damaged leaves a look that needs none.
func TestAPictureThatIsMissing(t *testing.T) {
	t.Parallel()
	f := fonts(t)
	whole, err := New(f)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := drawn(whole, application.HighContrast, 9)
	good := fstest.MapFS{}
	files, err := fs.Glob(art, "art/*")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		data, err := art.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		good[name] = &fstest.MapFile{Data: data}
	}
	for name, harm := range map[string]func(fstest.MapFS){
		"white.png": func(m fstest.MapFS) { delete(m, "art/white.png") },
		"board.jpg": func(m fstest.MapFS) { m["art/board.jpg"] = &fstest.MapFile{Data: []byte("no picture")} },
	} {
		harmed := maps.Clone(good)
		harm(harmed)
		a, err := from(f, harmed)
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v does not name it", name, err)
		}
		if got, _ := drawn(a, application.Wood, 9); !slices.Equal(got.Pix, want.Pix) {
			t.Errorf("without %s the board is not the high contrast one", name)
		}
	}
}

// FR-105: SOURCES.md has every picture with its checksum.
func TestEveryPictureHasItsMaker(t *testing.T) {
	t.Parallel()
	told, err := os.ReadFile(filepath.Join("..", "..", "..", "SOURCES.md"))
	if err != nil {
		t.Fatal(err)
	}
	files, err := art.ReadDir("art")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		data, err := art.ReadFile("art/" + f.Name())
		if err != nil {
			t.Fatal(err)
		}
		if row := fmt.Sprintf("| `%s` | `%x` |", f.Name(), sha256.Sum256(data)); !strings.Contains(string(told), row) {
			t.Errorf("SOURCES.md lacks %s", row)
		}
	}
}

// FR-084: About says whether there is a computer to play against.
func TestCredits(t *testing.T) {
	t.Parallel()
	with, without := Credits(true), Credits(false)
	if len(with) != len(without) || with[2].Terms != "GPL-3.0-or-later" || without[2].Terms != "Not in this copy" {
		t.Errorf("%v and %v", with, without)
	}
}
