// Package goban is the board of Go: its points with their names, the stones on them and what comes off when one
// is put down. It knows nothing of turns, of earlier boards or of who wins.
package goban

import (
	"errors"
	"fmt"
	"strconv"
)

// Size is how many lines a board has each way.
type Size int

// Sizes are the boards there are, the smallest first. Largest is the last of them.
var Sizes = []Size{9, 13, Largest}

const Largest Size = 19

// Name is what a size is called.
func (s Size) Name() string { return fmt.Sprintf("%d x %d", s, s) }

// Points is how many there are.
func (s Size) Points() int { return int(s * s) }

// Offered reports whether there is a board of that size.
func (s Size) Offered() bool {
	for _, o := range Sizes {
		if s == o {
			return true
		}
	}
	return false
}

// Point is a crossing of two lines, column and row counted from 0 at the left foot.
type Point struct{ Column, Row int }

// letters name the columns from the left. I is left out, since it is easily taken for J.
const letters = "ABCDEFGHJKLMNOPQRST"

// Letter is the name of a column, counted from 0.
func Letter(column int) string { return letters[column : column+1] }

// Name is a point as people and engine programs write it, such as Q16.
func (p Point) Name() string { return Letter(p.Column) + strconv.Itoa(p.Row+1) }

// ErrPoint says that a text names no point.
var ErrPoint = errors.New("there is no such point")

// ReadPoint is the point of a name on the largest board, in capitals or not. Whether a smaller board has it is
// for Has to say.
func ReadPoint(name string) (Point, error) {
	if len(name) == 2 || len(name) == 3 {
		for column := range len(letters) {
			// the two ways to write a letter are one bit apart
			if name[0]&^('a'-'A') != letters[column] {
				continue
			}
			for row := range int(Largest) {
				if name[1:] == strconv.Itoa(row+1) {
					return Point{column, row}, nil
				}
			}
		}
	}
	return Point{}, fmt.Errorf("%w: %.10q", ErrPoint, name)
}

// handicap is where the stones of a handicap stand, in the order they are put down; the last is the middle. The
// outer ones are on the third line of the smallest board and on the fourth of the others (RULES.md, H-1 and H-2).
var handicap = map[Size][]Point{
	9:       around(2, 4, 6),
	13:      around(3, 6, 9),
	Largest: around(3, 9, 15),
}

// Handicaps are the fewest and the most stones of a handicap.
const (
	FewestHandicap = 2
	MostHandicap   = 9
)

// corners is how many stones the corners take; from there on an odd number has one in the middle.
const corners = 4

// around are the nine points of three lines each way: the corners, the sides left and right, those below and
// above, the middle.
func around(low, middle, high int) []Point {
	return []Point{
		{low, low}, {high, high}, {low, high}, {high, low},
		{low, middle}, {high, middle}, {middle, low}, {middle, high},
		{middle, middle},
	}
}

// Handicap are the points of a handicap in the order its stones are put down; none where there is no such one.
func (s Size) Handicap(stones int) []Point {
	all := handicap[s]
	if stones < FewestHandicap || stones > len(all) {
		return nil
	}
	middle := all[MostHandicap-1]
	if stones > corners && stones%2 == 1 {
		return append(append([]Point(nil), all[:stones-1]...), middle)
	}
	return append([]Point(nil), all[:stones]...)
}

// Stars are the points drawn as dots: every handicap point of the largest board, the corners and the middle of
// the others.
func (s Size) Stars() []Point {
	if s == Largest {
		return s.Handicap(MostHandicap)
	}
	return s.Handicap(corners + 1)
}
