// Package fit lays out every page in both layouts and holds what a finger and an eye need of each.
package fit

import (
	"image"
	"math"
	"slices"
	"testing"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/deskkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"

	"inkgo"
	"inkgo/internal/application"
	"inkgo/internal/domain/goban"
	"inkgo/internal/ui/look"
	"inkgo/internal/ui/paint"
	"inkgo/internal/ui/shot"
)

// place is a place on a page that answers a tap.
type place = spots.Spot[gamedesk.Act]

func painters(t *testing.T) paint.Painters {
	t.Helper()
	about, err := screens.NewAbout(inkgo.Manifest, inkgo.Logo)
	if err != nil {
		t.Fatal(err)
	}
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	art, err := look.New(f)
	if err != nil {
		t.Fatal(err)
	}
	return paint.New(f, art, about)
}

// onBoard reports whether a place is a point of the board. Those of the largest board are closer together than a
// place to tap is wide elsewhere, which is why they answer in two taps; a test of their own holds them.
func onBoard(p place) bool { return p.Act == application.Point || p.Act == application.Near }

// beside is a painter whose pages have all their places but the points of the board.
type beside struct{ *paint.Painter }

func (b beside) Page(d *application.Desk) gameroom.Drawn {
	drawn := b.Painter.Page(d)
	drawn.Spots = slices.DeleteFunc(slices.Clone(drawn.Spots), onBoard)
	return drawn
}

// NFR-TAP-002 with the words cut short: every page as it is drawn.
func TestEveryPageFits(t *testing.T) {
	t.Parallel()
	deskkit.EveryPage(t, func() gameroom.Both[beside] {
		p := painters(t)
		return gameroom.Pair(func(l surface.Layout) beside { return beside{p.For(l)} })
	}, shot.All)
}

// FR-040 and FR-041: every point that shows answers a tap on it, no two at the same place, none under another place
// of the page. Close to it is where a stone may be played at once.
func TestEveryPointAnswers(t *testing.T) {
	t.Parallel()
	by := painters(t)
	boards := map[int]bool{}
	for _, s := range shot.All() {
		if p := s.Desk.Page(); s.Menu || p != gamedesk.Play && p != gamedesk.Trying {
			continue
		}
		v := s.Desk.Table()
		if !v.Live {
			continue
		}
		many := int(v.Board.Size())
		if v.Part != nil {
			many = application.Across
		}
		boards[many] = true
		for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
			points(t, s.Name+"-"+string(l), by.For(l).Page(s.Desk), v, many)
		}
	}
	if len(boards) != len(goban.Sizes) {
		t.Errorf("boards of %v were looked at", boards)
	}
}

// points holds those of one page.
func points(t *testing.T, name string, d gameroom.Drawn, v application.Table, many int) {
	t.Helper()
	var near, exact, others []place
	for _, p := range d.Spots {
		switch p.Act {
		case application.Near:
			near = append(near, p)
		case application.Point:
			exact = append(exact, p)
		default:
			others = append(others, p)
		}
	}
	if !v.Counting && len(near) != many*many || len(near) == 0 {
		t.Errorf("%s: %d points answer", name, len(near))
	}
	if v.Exact != (len(exact) > 0) {
		t.Errorf("%s: %d points can be played at once", name, len(exact))
	}
	for i, p := range near {
		if !p.Box.In(d.Frame.Rect) || many < largest && min(p.Box.Dx(), p.Box.Dy()) < gamepage.Target {
			t.Errorf("%s: point %d has %v", name, p.At, p.Box)
		}
		for _, o := range append(slices.Clone(near[i+1:]), others...) {
			if p.Box.Overlaps(o.Box) {
				t.Errorf("%s: point %d is under %v %d", name, p.At, o.Act, o.At)
			}
		}
		middle := deskkit.Middle(p.Box)
		got, _ := spots.Hit(d.Spots, middle, func(gamedesk.Act) bool { return false })
		if want := gamedesk.Act(application.Near); got.At != p.At || v.Exact == (got.Act == want) {
			t.Errorf("%s: a tap on point %d is %v of %d", name, p.At, got.Act, got.At)
		}
		corner, _ := spots.Hit(d.Spots, p.Box.Min.Add(image.Pt(1, 1)), func(gamedesk.Act) bool { return false })
		if corner.Act != application.Near || corner.At != p.At {
			t.Errorf("%s: a tap far from point %d is %v of %d", name, p.At, corner.Act, corner.At)
		}
	}
	for _, p := range exact {
		i := slices.IndexFunc(near, func(n place) bool { return n.At == p.At })
		if i < 0 || !p.Box.In(near[i].Box) || math.Abs(float64(p.Box.Dx())/float64(near[i].Box.Dx())-closeTo) > slack {
			t.Errorf("%s: point %d is played at %v", name, p.At, p.Box)
		}
	}
}

// FR-030 and FR-045: the points of the full board are where the drawings have them; a tap farther than half the way
// to a next point outside the outer lines is on none.
func TestWhereThePointsAre(t *testing.T) {
	t.Parallel()
	by := painters(t)
	for _, s := range shot.All() {
		if s.Name != "look-first" {
			continue
		}
		on := func(l surface.Layout, x, y int) string {
			p, ok := spots.Hit(by.For(l).Page(s.Desk).Spots, image.Pt(x, y), func(gamedesk.Act) bool { return false })
			if !ok || !onBoard(p) {
				return ""
			}
			return s.Desk.Table().Board.Points()[p.At].Name()
		}
		for want, at := range map[string]image.Point{"A1": {X: 90, Y: 1730}, "T19": {X: 1530, Y: 290}, "Q16": {X: 1290 + 39, Y: 530}, "R16": {X: 1290 + 41, Y: 530}} {
			if got := on(surface.Portrait, at.X, at.Y); got != want {
				t.Errorf("%v upright is %q, want %s", at, got, want)
			}
		}
		if got := on(surface.Landscape, 49, 1530); got != "" {
			t.Errorf("a tap beside the board is %s", got)
		}
		if got := on(surface.Landscape, 50, 1530); got != "A1" {
			t.Errorf("a tap at the edge of A1 is %q", got)
		}
		return
	}
	t.Error("no page has the full board")
}

const (
	largest = 19
	// closeTo is how much of a point's place plays at once, across; slack is what rounding makes of it.
	closeTo, slack = 0.75, 0.02
)
