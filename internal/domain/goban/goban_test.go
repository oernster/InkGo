package goban

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func drawn(t *testing.T, text string) Board {
	t.Helper()
	b, err := Drawn(text)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func names(points []Point) string {
	out := make([]string, len(points))
	for i, p := range points {
		out[i] = p.Name()
	}
	return strings.Join(out, " ")
}

// point is a place by its name, which the test has to have right.
func point(t *testing.T, name string) Point {
	t.Helper()
	p, err := ReadPoint(name)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// FR-011.
func TestSizes(t *testing.T) {
	t.Parallel()
	for i, points := range []int{81, 169, 361} {
		if s := Sizes[i]; s.Points() != points || !s.Offered() || len(New(s).Points()) != points {
			t.Errorf("%s has %d points", s.Name(), s.Points())
		}
	}
	if Size(5).Offered() || Sizes[2].Name() != "19 x 19" {
		t.Error("the sizes are others")
	}
}

// Every point of the largest board is found again by its name, H-4.
func TestNamesOfPoints(t *testing.T) {
	t.Parallel()
	met := map[string]bool{}
	for _, p := range New(Largest).Points() {
		name := p.Name()
		for _, as := range []string{name, strings.ToLower(name)} {
			if got, err := ReadPoint(as); err != nil || got != p {
				t.Errorf("%s is read as %v, %v", as, got, err)
			}
		}
		if met[name] = true; strings.Contains(name, "I") {
			t.Errorf("there is a point %s", name)
		}
	}
	if len(met) != Largest.Points() || (Point{7, 0}).Name() != "H1" || (Point{8, 18}).Name() != "J19" {
		t.Errorf("%d names", len(met))
	}
	for _, name := range []string{"", "A", "5", "I5", "i5", "U1", "A0", "A20", "A05", "A+5", "Z99", "A1 ", "pass", "\xc3\xa95", "!1", "A" + strings.Repeat("1", 1000)} {
		if p, err := ReadPoint(name); !errors.Is(err, ErrPoint) {
			t.Errorf("%.20q is read as %v", name, p)
		}
	}
}

// FR-013 and FR-102, H-1 and H-2.
func TestHandicapsAndStars(t *testing.T) {
	t.Parallel()
	for size, want := range map[Size]map[int]string{
		9: {2: "C3 G7", 3: "C3 G7 C7", 4: "C3 G7 C7 G3", 5: "C3 G7 C7 G3 E5", 6: "C3 G7 C7 G3 C5 G5", 7: "C3 G7 C7 G3 C5 G5 E5",
			8: "C3 G7 C7 G3 C5 G5 E3 E7", 9: "C3 G7 C7 G3 C5 G5 E3 E7 E5"},
		13: {4: "D4 K10 D10 K4", 9: "D4 K10 D10 K4 D7 K7 G4 G10 G7"},
		19: {2: "D4 Q16", 3: "D4 Q16 D16", 4: "D4 Q16 D16 Q4", 5: "D4 Q16 D16 Q4 K10", 6: "D4 Q16 D16 Q4 D10 Q10", 7: "D4 Q16 D16 Q4 D10 Q10 K10",
			8: "D4 Q16 D16 Q4 D10 Q10 K4 K16", 9: "D4 Q16 D16 Q4 D10 Q10 K4 K16 K10"},
	} {
		for stones, points := range want {
			if got := names(size.Handicap(stones)); got != points {
				t.Errorf("%d on %s are %s, want %s", stones, size.Name(), got, points)
			}
		}
	}
	for _, none := range [][]Point{Size(9).Handicap(0), Size(9).Handicap(1), Size(9).Handicap(10), Size(5).Handicap(2)} {
		if none != nil {
			t.Errorf("a handicap of %s", names(none))
		}
	}
	if len(Largest.Stars()) != 9 || names(Size(13).Stars()) != "D4 K10 D10 K4 G7" || names(Size(9).Stars()) != "C3 G7 C7 G3 E5" {
		t.Error("the dots are others")
	}
}

func TestDrawings(t *testing.T) {
	t.Parallel()
	b := drawn(t, `
		. . X
		O . .
		. X O`)
	if b.At(point(t, "C3")) != Black || b.At(point(t, "A2")) != White || b.At(point(t, "B2")) != None || b.Size() != 3 {
		t.Errorf("read as\n%s", b)
	}
	if b.String() != "..X\nO..\n.XO" || drawn(t, b.String()) != b {
		t.Errorf("drawn as\n%s", b)
	}
	if b.Count(Black) != 2 || b.Count(White) != 2 || b.Count(None) != 5 {
		t.Error("counted otherwise")
	}
	for _, bad := range []string{"", ". .", ". .\n.", ". Y\n. .", strings.Repeat(".", 400), strings.Repeat(".\n", 20)} {
		if _, err := Drawn(bad); !errors.Is(err, ErrDrawn) {
			t.Errorf("%.20q is a drawing", bad)
		}
	}
}

func TestSides(t *testing.T) {
	t.Parallel()
	if Black.Other() != White || White.Other() != Black || Black.Name() != "Black" || White.Name() != "White" || None.Name() != "nobody" {
		t.Error("the colours are others")
	}
}

func TestStringsAndTheirLiberties(t *testing.T) {
	t.Parallel()
	b := drawn(t, `
		. X . .
		X X O .
		O . . .
		. . . O`)
	for from, want := range map[string]string{"B3": "A3 B3 B4 / A4 B2 C4", "A2": "A2 / A1 B2", "D1": "D1 / C1 D2"} {
		stones, free := b.Joined(point(t, from))
		order := func(p, q Point) int { return strings.Compare(p.Name(), q.Name()) }
		slices.SortFunc(stones, order)
		slices.SortFunc(free, order)
		if got := names(stones) + " / " + names(free); got != want {
			t.Errorf("from %s: %s, want %s", from, got, want)
		}
	}
	if inside, edge := b.Reach(point(t, "A4"), None); len(inside) != 1 || len(edge) != 2 {
		t.Errorf("A4 reaches %s with %s round it", names(inside), names(edge))
	}
}

// Tromp's counts of the colourings on which every string has a liberty: 1, 57 and 12,675 of 3, 81 and 19,683.
func TestEveryColouringOfASmallBoard(t *testing.T) {
	t.Parallel()
	for s, want := range map[Size]int{1: 1, 2: 57, 3: 12675} {
		legal := 0
		var fill func(b Board, points []Point)
		fill = func(b Board, points []Point) {
			if len(points) > 0 {
				for _, c := range []Side{None, Black, White} {
					fill(b.With(c, points[0]), points[1:])
				}
				return
			}
			for _, p := range b.Points() {
				if b.At(p) == None {
					continue
				}
				if _, free := b.Joined(p); len(free) == 0 {
					return
				}
			}
			legal++
		}
		fill(New(s), New(s).Points())
		if legal != want {
			t.Errorf("%s: %d, want %d", s.Name(), legal, want)
		}
	}
}

// Capture comes before self-capture; two strings go with one stone (P-6).
func TestWhatComesOff(t *testing.T) {
	t.Parallel()
	b := drawn(t, `
		X . .
		O X .
		. O X`)
	next, off := b.Put(Black, Point{})
	if len(off.Theirs) != 2 || off.Own != nil || next != drawn(t, "X . .\n. X .\nX . X") {
		t.Errorf("took %v:\n%s", off, next)
	}
	b = drawn(t, `
		O . .
		X O .
		. O .`)
	next, off = b.Put(Black, Point{})
	if off.Theirs != nil || len(off.Own) != 2 || next != b.With(None, point(t, "A2")) {
		t.Errorf("took %v:\n%s", off, next)
	}
	if b.At(Point{}) != None {
		t.Error("the board itself has changed")
	}
	// one string at two sides of the stone is taken once
	b = drawn(t, `
		O O X
		O . X
		X X .`)
	if _, off = b.Put(Black, Point{1, 1}); len(off.Theirs) != 3 {
		t.Errorf("took %s", names(off.Theirs))
	}
}
