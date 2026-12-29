// Package area counts a board: a side has its stones and the empty points that reach its stones alone, White
// has komi as well. Stones taken in play count for nothing (RULES.md, R-10, R-15, R-19 and R-21).
package area

import (
	"slices"
	"strconv"

	"inkgo/internal/domain/goban"
)

// Halves is a number of half points, so that nothing is ever rounded.
type Halves int

// Point is one whole point.
const Point Halves = 2

// String is the number in points, such as 7.5. No score is below 0.
func (h Halves) String() string {
	text := strconv.Itoa(int(h / Point))
	if h%Point != 0 {
		text += ".5"
	}
	return text
}

// Score is a board counted.
type Score struct {
	// Board is what was counted: the dead stones are off it.
	Board goban.Board
	// Stones and Empty are what each side has, Neutral the empty points that count for nobody.
	Stones, Empty [2]int
	Neutral       int
	Komi          Halves
	owners        map[goban.Point]goban.Side
}

// Count is a board's score once the dead stones are taken off.
func Count(b goban.Board, dead []goban.Point, komi Halves) Score {
	b = b.With(goban.None, dead...)
	s := Score{Board: b, Komi: komi, owners: make(map[goban.Point]goban.Side, b.Size().Points())}
	for _, p := range b.Points() {
		if side := b.At(p); side != goban.None {
			s.owners[p] = side
			s.Stones[side]++
		}
	}
	for _, p := range b.Points() {
		if _, known := s.owners[p]; known {
			continue
		}
		inside, edge := b.Reach(p, goban.None)
		owner := owned(b, edge)
		for _, q := range inside {
			s.owners[q] = owner
		}
		if owner == goban.None {
			s.Neutral += len(inside)
		} else {
			s.Empty[owner] += len(inside)
		}
	}
	return s
}

// owned is whose an empty area is: the one colour at its edge, nobody's where there are both or none.
func owned(b goban.Board, edge []goban.Point) goban.Side {
	if len(edge) == 0 {
		return goban.None
	}
	first := b.At(edge[0])
	if slices.ContainsFunc(edge, func(p goban.Point) bool { return b.At(p) != first }) {
		return goban.None
	}
	return first
}

// Owner is whose a point is, whether a stone of theirs stands there or not; None for a neutral one.
func (s Score) Owner(p goban.Point) goban.Side { return s.owners[p] }

// Total is all that a side has, komi with it.
func (s Score) Total(side goban.Side) Halves {
	total := Halves(s.Stones[side]+s.Empty[side]) * Point
	if side == goban.White {
		total += s.Komi
	}
	return total
}

// Lead is the side with more and by how much; None for a tie.
func (s Score) Lead() (goban.Side, Halves) {
	switch lead := s.Total(goban.Black) - s.Total(goban.White); {
	case lead > 0:
		return goban.Black, lead
	case lead < 0:
		return goban.White, -lead
	}
	return goban.None, 0
}

// Text is who is ahead and by how much, such as "Black by 13.5"; "a tie" for neither.
func (s Score) Text() string { return Verdict(s.Lead()) }

// Verdict is that of any score.
func Verdict(side goban.Side, by Halves) string {
	if side == goban.None {
		return "a tie"
	}
	return side.Name() + " by " + by.String()
}
