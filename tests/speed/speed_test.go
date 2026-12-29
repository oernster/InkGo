// Package speed times the pages, a stone and the rules; it holds no checks.
package speed

import (
	"fmt"
	"image"
	"math/rand/v2"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
	"inkgo/internal/ui/look"
	"inkgo/internal/ui/paint"
	"inkgo/internal/ui/shot"
)

var (
	size  = image.Pt(screens.ShortSide, screens.LongSide)
	panel = make([]byte, qtfb.Bytes(size))
	turns = map[surface.Layout]qtfb.Turn{surface.Portrait: qtfb.TurnNone, surface.Landscape: qtfb.TurnLeft}
)

func painters(b *testing.B) paint.Painters {
	b.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	art, err := look.New(fonts)
	if err != nil {
		b.Fatal(err)
	}
	return paint.New(fonts, art, screens.About{})
}

// NFR-SPEED-001 and NFR-SPEED-002: from a tap to the frame handed to AppLoad. "first" has nothing kept from a page
// before.
func BenchmarkPages(b *testing.B) {
	kept := painters(b)
	for _, s := range shot.All() {
		for l, turn := range turns {
			for name, fresh := range map[string]bool{"first": true, "again": false} {
				b.Run(fmt.Sprintf("%s/%s/%s", name, s.Name, l), func(b *testing.B) {
					for b.Loop() {
						by := kept
						if fresh {
							b.StopTimer()
							by = painters(b)
							b.StartTimer()
						}
						if err := qtfb.Pack(panel, s.Draw(by.For(l)).Frame, size, turn); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		}
	}
}

// long is how many stones were played before a point is looked at in the benchmarks of the rules.
const long = 400

// played is a game by chance on the largest board.
func played(b *testing.B) game.Game {
	b.Helper()
	g, err := game.New(game.Setup{Size: goban.Largest, Komi: game.EvenKomi})
	if err != nil {
		b.Fatal(err)
	}
	by := rand.New(rand.NewPCG(1, 2))
	for len(g.Moves()) < long {
		of := g.Legal()
		if g, err = g.Play(of[by.IntN(len(of))]); err != nil {
			b.Fatal(err)
		}
		if g.Counting() {
			g, _ = g.Play(game.GoOn)
		}
	}
	return g
}

// NFR-RULES-001: which points are open after a long game. Then the whole game read again, as when it is opened.
func BenchmarkRules(b *testing.B) {
	g := played(b)
	b.Run("legal", func(b *testing.B) {
		for b.Loop() {
			g.Legal()
		}
	})
	b.Run("replay", func(b *testing.B) {
		for b.Loop() {
			if _, err := game.Replay(g.Setup, g.Texts()); err != nil {
				b.Fatal(err)
			}
		}
	})
}
