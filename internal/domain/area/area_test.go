package area

import (
	"testing"

	"inkgo/internal/domain/goban"
)

// the worked positions of RULES.md
const (
	p8 = `
		. . X O . . . . .
		. X X O . . O . .
		. . X O O O . . .
		. . X X X O . . .
		. . . . X O O O O
		X X X X X X X X O
		. . . . . . . X O
		. . O . . . . X O
		. . . . . . . X O`
	p10 = `
		. . X O . . . . .
		. . X O . . . . .
		. . X O . . . . .
		. . X O . . . . .
		. . X O . . . . .
		X X X O O . . . .
		X O O X O . . . .
		X O . X O . . . .
		X O . X O . . . .`
	// a wall in the fifth column with one of its stones given to White
	shared = `
		. . . . X O . . .
		. . . . X O . . .
		. . . . X O . . .
		. . . . X O . . .
		. . . . X O . . .
		. . . . X O . . .
		. . . . X O . . .
		. . . . X O . . .
		. . . X O O . . .`
)

func point(t *testing.T, name string) goban.Point {
	t.Helper()
	p, err := goban.ReadPoint(name)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// P-8 to P-11 (FR-054, FR-060 and FR-061).
func TestWorkedScores(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		drawing string
		without string // a point made empty first
		dead    string
		komi    Halves
		stones  [2]int
		empty   [2]int
		neutral int
		text    string
	}{
		"P-8 as it stands":       {p8, "", "", 15, [2]int{19, 16}, [2]int{11, 15}, 20, "White by 8.5"},
		"P-8 with C2 dead":       {p8, "", "C2", 15, [2]int{19, 15}, [2]int{32, 15}, 0, "Black by 13.5"},
		"P-9":                    {p8, "D7", "C2", 0, [2]int{19, 14}, [2]int{32, 15}, 1, "Black by 22"},
		"P-9 with a komi of 20":  {p8, "D7", "C2", 40, [2]int{19, 14}, [2]int{32, 15}, 1, "Black by 2"},
		"P-10":                   {p10, "", "", 0, [2]int{14, 14}, [2]int{10, 41}, 2, "White by 31"},
		"P-11, nothing":          {goban.New(9).String(), "", "", 0, [2]int{}, [2]int{}, 81, "a tie"},
		"P-11, one stone":        {goban.New(9).With(goban.Black, goban.Point{Column: 4, Row: 4}).String(), "", "", 0, [2]int{1, 0}, [2]int{80, 0}, 0, "Black by 81"},
		"44 to 37 with 7 is one": {shared, "", "", 14, [2]int{9, 10}, [2]int{35, 27}, 0, "a tie"},
	} {
		b, err := goban.Drawn(c.drawing)
		if err != nil {
			t.Fatal(err)
		}
		var dead []goban.Point
		if c.without != "" {
			b = b.With(goban.None, point(t, c.without))
		}
		if c.dead != "" {
			dead = append(dead, point(t, c.dead))
		}
		s := Count(b, dead, c.komi)
		if s.Stones != c.stones || s.Empty != c.empty || s.Neutral != c.neutral || s.Text() != c.text {
			t.Errorf("%s: %v stones, %v empty, %d neutral, %s", name, s.Stones, s.Empty, s.Neutral, s.Text())
		}
		if c.dead != "" && (s.Board.At(dead[0]) != goban.None || s.Owner(dead[0]) != goban.Black || b.At(dead[0]) != goban.White) {
			t.Errorf("%s: %s is not taken off in the count alone", name, c.dead)
		}
	}
}

// Who has each point (FR-055).
func TestOwners(t *testing.T) {
	t.Parallel()
	b, err := goban.Drawn(p10)
	if err != nil {
		t.Fatal(err)
	}
	s := Count(b, nil, 15)
	for name, want := range map[string]goban.Side{"A9": goban.Black, "C9": goban.Black, "J1": goban.White, "E4": goban.White, "C1": goban.None, "C2": goban.None} {
		if got := s.Owner(point(t, name)); got != want {
			t.Errorf("%s is %s's", name, got.Name())
		}
	}
	if s.Total(goban.Black).String() != "24" || s.Total(goban.White).String() != "62.5" || Halves(1).String() != "0.5" {
		t.Errorf("%s to %s", s.Total(goban.Black), s.Total(goban.White))
	}
}
