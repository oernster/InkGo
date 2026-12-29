package game

import (
	"errors"
	"flag"
	"maps"
	"math/rand/v2"
	"testing"

	"inkgo/internal/domain/goban"
)

// long asks for far more games against the slow rules, by hand before a release.
var long = flag.Bool("long", false, "play 20 times as many games against the slow rules")

// slow is the rules a second time, as RULES.md words them and with nothing of the domain's own: a colouring and
// two questions about it. It shares only the names of points and sides.
type slow struct {
	n      int
	colour map[goban.Point]goban.Side // R-2: what is not in it is empty
	before []map[goban.Point]goban.Side
	turn   goban.Side
}

func opened(size goban.Size) *slow {
	empty := map[goban.Point]goban.Side{}
	return &slow{n: int(size), colour: empty, before: []map[goban.Point]goban.Side{empty}}
}

// reaches is R-3: a path of the point's own colour leads to a neighbour of that colour.
func (s slow) reaches(p goban.Point, to goban.Side, tried map[goban.Point]bool) bool {
	tried[p] = true
	for x := range s.n {
		for y := range s.n {
			q := goban.Point{Column: x, Row: y}
			if (x-p.Column)*(x-p.Column)+(y-p.Row)*(y-p.Row) != 1 {
				continue
			}
			if s.is(q) == to || s.is(q) == s.is(p) && !tried[q] && s.reaches(q, to, tried) {
				return true
			}
		}
	}
	return false
}

func (s slow) is(p goban.Point) goban.Side {
	if c, held := s.colour[p]; held {
		return c
	}
	return goban.None
}

// clear is R-4: every point of a colour that reaches no empty one is emptied. It answers how many.
func (s slow) clear(c goban.Side) int {
	var off []goban.Point
	for p, is := range s.colour {
		if is == c && !s.reaches(p, goban.None, map[goban.Point]bool{}) {
			off = append(off, p)
		}
	}
	for _, p := range off {
		delete(s.colour, p)
	}
	return len(off)
}

// play is R-6 and R-7. It answers what was taken of the other's and of one's own; the move the board was the
// same after, else -1; whether the point was free.
func (s *slow) play(p goban.Point) (theirs, own, same int, free bool) {
	if s.is(p) != goban.None {
		return 0, 0, -1, false
	}
	old := s.colour
	s.colour = maps.Clone(old)
	s.colour[p] = s.turn
	theirs, own = s.clear(s.turn.Other()), s.clear(s.turn)
	for i, b := range s.before {
		if maps.Equal(b, s.colour) {
			s.colour = old
			return theirs, own, i, true
		}
	}
	s.done()
	return theirs, own, -1, true
}

// done ends a turn. The board after a pass is kept too, so that moves keep their numbers.
func (s *slow) done() { s.before, s.turn = append(s.before, s.colour), s.turn.Other() }

// score is R-10: a colour and the empty points that reach that colour alone.
func (s slow) score() (out [2]int) {
	for x := range s.n {
		for y := range s.n {
			p := goban.Point{Column: x, Row: y}
			for _, c := range goban.Sides {
				if s.is(p) == c || s.is(p) == goban.None && s.reaches(p, c, map[goban.Point]bool{}) && !s.reaches(p, c.Other(), map[goban.Point]bool{}) {
					out[c]++
				}
			}
		}
	}
	return out
}

// same holds that both makings of the rules say the same of every point: legal with so much taken or why not.
// It counts what it met.
func same(t *testing.T, g Game, s *slow, met map[string]int) {
	t.Helper()
	for _, p := range g.Board().Points() {
		off, err := g.Look(p)
		try := *s
		theirs, own, before, free := try.play(p)
		var back Repeat
		switch {
		case !free:
			met["occupied"]++
			if err != ErrOccupied {
				t.Fatalf("%q: %s: %v on a stone", g.Texts(), p.Name(), err)
			}
		case own == 1:
			met["single"]++
			if err != ErrSingle || before < 0 {
				t.Fatalf("%q: %s: %v for a single stone", g.Texts(), p.Name(), err)
			}
		case before >= 0:
			met["repeats"]++
			if theirs > 0 && s.turn == s.moverAfter(before) {
				met["repeats, the other to move"]++
			}
			if !errors.As(err, &back) || back.After != before {
				t.Fatalf("%q: %s: %v, want after move %d", g.Texts(), p.Name(), err, before)
			}
		default:
			met["legal"]++
			if err != nil || len(off.Theirs) != theirs || len(off.Own) != own {
				t.Fatalf("%q: %s: %v, %v, want %d and %d", g.Texts(), p.Name(), off, err, theirs, own)
			}
			if own > 0 {
				met["own strings"]++
			}
		}
	}
}

// moverAfter is who was to move after so many moves of a game with no handicap.
func (s slow) moverAfter(moves int) goban.Side { return goban.Sides[moves%2] }

func alike(t *testing.T, g Game, s *slow) {
	t.Helper()
	for _, p := range g.Board().Points() {
		if g.Board().At(p) != s.is(p) {
			t.Fatalf("%q: the boards differ at %s:\n%s", g.Texts(), p.Name(), g.Board())
		}
	}
	want, got := s.score(), g.Score()
	for _, c := range goban.Sides {
		if got.Stones[c]+got.Empty[c] != want[c] {
			t.Fatalf("%q: counted %v and %v, want %v", g.Texts(), got.Stones, got.Empty, want)
		}
	}
}

// Every way to play the first moves on the smallest boards, passes among them, is the same in both.
func TestBothRulesAgreeOnEveryOpening(t *testing.T) {
	t.Parallel()
	for size, deep := range map[goban.Size]int{1: 4, 2: 8, 3: 4} {
		met, nodes := map[string]int{}, 0
		var walk func(g Game, s slow, left int)
		walk = func(g Game, s slow, left int) {
			nodes++
			alike(t, g, &s)
			if g.Counting() {
				g, _ = g.Play(GoOn)
			}
			if g.Over() {
				return
			}
			same(t, g, &s, met)
			if left == 0 {
				return
			}
			for _, a := range g.Legal() {
				next, err := g.Play(a)
				if err != nil {
					t.Fatal(err)
				}
				after := s
				after.before = s.before[:len(s.before):len(s.before)]
				if a.Kind == Pass {
					after.done()
				} else {
					after.play(a.At)
				}
				walk(next, after, left-1)
			}
		}
		walk(begun(t, Setup{Size: size}), *opened(size), deep)
		t.Logf("%s, %d moves deep: %d positions in their order, %v", size.Name(), deep, nodes, met)
	}
}

// Chance games are the same in both, move by move and point by point.
func TestBothRulesAgreeOnChanceGames(t *testing.T) {
	t.Parallel()
	more := 1
	if *long {
		more = 20
	}
	for size, games := range map[goban.Size]int{2: 300, 3: 200, 4: 60, 5: 20, 9: 2} {
		t.Run(size.Name(), func(t *testing.T) {
			t.Parallel()
			r := rand.New(rand.NewPCG(uint64(size), 1))
			met, moves := map[string]int{}, 0
			for range games * more {
				g := begun(t, Setup{Size: size})
				s := opened(size)
				for range 6 * size.Points() {
					same(t, g, s, met)
					legal := g.Legal()
					a := legal[len(legal)-1] // the pass
					if len(legal) > 1 && r.IntN(20) > 0 {
						a = legal[r.IntN(len(legal)-1)]
					}
					g, _ = g.Play(a)
					if a.Kind == Pass {
						s.done()
					} else {
						s.play(a.At)
					}
					alike(t, g, s)
					if moves++; g.Counting() {
						g, _ = g.Play(GoOn)
					}
					if g.Over() {
						break
					}
				}
			}
			t.Logf("%d games, %d moves: %v", games*more, moves, met)
			if size > 2 && (met["own strings"] == 0 || met["single"] == 0 || met["repeats"] == 0) {
				t.Errorf("met only %v", met)
			}
		})
	}
}
