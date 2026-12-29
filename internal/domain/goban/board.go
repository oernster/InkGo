package goban

import (
	"errors"
	"slices"
	"strings"
)

// Side is a colour. None is neither: an empty point, nobody.
type Side int

const (
	Black Side = iota
	White
	None Side = -1
)

// Sides are the two colours.
var Sides = []Side{Black, White}

// Other is the other colour.
func (s Side) Other() Side { return Black + White - s }

// Name is what a colour is called.
func (s Side) Name() string { return [...]string{"nobody", "Black", "White"}[s-None] }

// marks draw a point: empty, black, white. They are the letters of RULES.md, section 6.
const marks = ".XO"

// Board is a size with the colour of every point. It is never changed: a stone put down answers another board.
// Two boards are equal by == where every point of them is the same.
type Board struct {
	size  Size
	marks string // a letter of marks for each point, row after row from the foot
}

// New is an empty board.
func New(s Size) Board { return Board{s, strings.Repeat(marks[:1], s.Points())} }

// ErrDrawn says that a text is no drawing of a board.
var ErrDrawn = errors.New("that is no drawing of a board")

// Drawn is the board of a drawing: the top row first, X for black, O for white, a dot for empty. Blanks may
// stand anywhere.
func Drawn(text string) (Board, error) {
	rows := strings.Fields(strings.ReplaceAll(text, " ", ""))
	if len(rows) == 0 || len(rows) > int(Largest) {
		return Board{}, ErrDrawn
	}
	var all strings.Builder
	for _, row := range slices.Backward(rows) {
		if len(row) != len(rows) || strings.Trim(row, marks) != "" {
			return Board{}, ErrDrawn
		}
		all.WriteString(row)
	}
	return Board{Size(len(rows)), all.String()}, nil
}

// String is the board's drawing.
func (b Board) String() string {
	rows := make([]string, b.size)
	for r := range rows {
		from := (int(b.size) - 1 - r) * int(b.size)
		rows[r] = b.marks[from : from+int(b.size)]
	}
	return strings.Join(rows, "\n")
}

// Size is the board's.
func (b Board) Size() Size { return b.size }

// Points are all of them, row after row from the foot.
func (b Board) Points() []Point {
	out := make([]Point, len(b.marks))
	for i := range out {
		out[i] = b.point(i)
	}
	return out
}

func (b Board) point(i int) Point { return Point{i % int(b.size), i / int(b.size)} }
func (b Board) index(p Point) int { return p.Row*int(b.size) + p.Column }

// Has reports whether a point is on the board.
func (b Board) Has(p Point) bool {
	return p.Column >= 0 && p.Column < int(b.size) && p.Row >= 0 && p.Row < int(b.size)
}

// At is the colour of a point on the board.
func (b Board) At(p Point) Side { return Side(strings.IndexByte(marks, b.marks[b.index(p)])) + None }

// Count is how many points have a colour.
func (b Board) Count(s Side) int { return strings.Count(b.marks, marks[s-None:][:1]) }

// With is the board with points given a colour.
func (b Board) With(s Side, points ...Point) Board {
	all := []byte(b.marks)
	for _, p := range points {
		all[b.index(p)] = marks[s-None]
	}
	return Board{b.size, string(all)}
}

// Beside are the points next to one along the lines.
func (b Board) Beside(p Point) []Point {
	out := make([]Point, 0, 4)
	for _, q := range [...]Point{{p.Column - 1, p.Row}, {p.Column + 1, p.Row}, {p.Column, p.Row - 1}, {p.Column, p.Row + 1}} {
		if b.Has(q) {
			out = append(out, q)
		}
	}
	return out
}

// Reach are the points that can be come to from one by going along the lines over the colours named, itself the
// first, with the points at the edge of them, which have another colour.
func (b Board) Reach(from Point, over ...Side) (inside, edge []Point) {
	met := make([]bool, len(b.marks))
	met[b.index(from)] = true
	inside = []Point{from}
	for i := 0; i < len(inside); i++ {
		for _, q := range b.Beside(inside[i]) {
			if met[b.index(q)] {
				continue
			}
			met[b.index(q)] = true
			if slices.Contains(over, b.At(q)) {
				inside = append(inside, q)
			} else {
				edge = append(edge, q)
			}
		}
	}
	return inside, edge
}

// Joined is the string of a stone, those of its colour joined to it side by side, with its liberties.
func (b Board) Joined(p Point) (stones, liberties []Point) {
	stones, edge := b.Reach(p, b.At(p))
	for _, q := range edge {
		if b.At(q) == None {
			liberties = append(liberties, q)
		}
	}
	return stones, liberties
}

// Taken are the stones that a move takes off: those of the other colour; where there are none, the mover's
// own string. Never both (RULES.md, R-8).
type Taken struct{ Theirs, Own []Point }

// Put is the board after a stone on an empty point, with what came off: first every string of the other colour
// with no liberty left, then the mover's own if it has none (R-7).
func (b Board) Put(s Side, p Point) (Board, Taken) {
	next := b.With(s, p)
	var off Taken
	for _, q := range next.Beside(p) {
		if next.At(q) != s.Other() || slices.Contains(off.Theirs, q) {
			continue
		}
		if stones, free := next.Joined(q); len(free) == 0 {
			off.Theirs = append(off.Theirs, stones...)
		}
	}
	if len(off.Theirs) == 0 {
		if stones, free := next.Joined(p); len(free) == 0 {
			off.Own = stones
		}
	}
	return next.With(None, off.Theirs...).With(None, off.Own...), off
}
