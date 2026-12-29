// Package game is a game of Go by the rules of RULES.md, R-1 to R-21: turns, repetition, passes, agreeing on the
// dead stones and the end. The board itself is package goban, the counting package area.
//
// How the app uses it:
//
//   - New opens a game from a Setup; First is the one offered first.
//   - Turn says whose move it is, Look what a stone on a point would take off or why it is refused, Legal every
//     move there is.
//   - Play answers the game after an Action. A game is never changed, so the one before can be kept and a branch
//     be tried from any of them.
//   - After two passes Counting is true. Toggle and Beside make the marking a tap asks for, Marked that of an
//     engine program; Score counts the board by the marking there is. The game ends when both sides have agreed
//     on it. PlayOn ends the counting instead.
//   - Over says that the score has decided. A game given up, left or lost on time is over for the app, not for the
//     rules, which know nothing of clocks either.
//   - Texts are all that was done, in words. Replay plays them again, from a file as well: it refuses what the
//     rules do not allow. To take back, replay the first Keep of them.
package game

import (
	"errors"
	"fmt"
	"slices"

	"inkgo/internal/domain/area"
	"inkgo/internal/domain/goban"
)

// Why an action is refused. A stone can also be refused by goban.ErrPoint and by Repeat.
var (
	ErrOver        = errors.New("the game is over")
	ErrTurn        = errors.New("it is the other player's turn")
	ErrOccupied    = errors.New("a stone is there already")
	ErrSingle      = errors.New("a single stone cannot take itself off")
	ErrHandicap    = errors.New("the handicap is still being put down")
	ErrCounting    = errors.New("the score is being agreed")
	ErrNotCounting = errors.New("the score is not being agreed")
	ErrNoStone     = errors.New("no stone is there")
)

// Repeat refuses a stone that would bring back an earlier board: the one after so many moves. 0 is the start; less
// than that are the boards on which a handicap was not all down yet. BoardAfter shows it.
type Repeat struct{ After int }

func (r Repeat) Error() string {
	const as = "the board would be as it was "
	switch {
	case r.After > 0:
		return fmt.Sprintf(as+"after move %d", r.After)
	case r.After < 0:
		return as + "before all stones of the handicap were down"
	}
	return as + "at the start"
}

// Move is a stone or a pass as it was played.
type Move struct {
	Action
	Off goban.Taken
	// text is which of the texts it is.
	text int
}

// passes in a row: with so many the score is agreed; with so many the game ends as the board stands.
const (
	toCount = 2
	toEnd   = 4
)

// Game is a game as its actions have left it. It is never changed: an action answers another.
type Game struct {
	Setup Setup
	moves []Move
	// boards are the empty one, one for each handicap stone put down for Black and one for each move. lead is how
	// many come before the one that the first move was played on.
	boards   []goban.Board
	lead     int
	texts    []string
	turn     goban.Side
	taken    [2]int
	inARow   int // passes
	counting bool
	dead     []goban.Point // one for each string
	agreed   [2]bool
	over     bool
}

// New is a game before its first move, the stones of a handicap put down where they are not free.
func New(s Setup) (Game, error) {
	if err := s.fits(); err != nil {
		return Game{}, err
	}
	g := Game{Setup: s, boards: []goban.Board{goban.New(s.Size)}}
	if s.Handicap > 0 && !s.Free {
		for _, p := range s.Size.Handicap(s.Handicap) {
			g.boards = append(g.boards, g.Board().With(goban.Black, p))
		}
		g.lead, g.turn = s.Handicap, goban.White
	}
	return g, nil
}

// Replay is a game played through from its texts, as far as the rules allow them; the error names the first they
// do not. The setup has to be one that is offered.
func Replay(s Setup, texts []string) (Game, error) {
	if err := s.Check(); err != nil {
		return Game{}, err
	}
	g, err := New(s)
	for i, text := range texts {
		var a Action
		if a, err = Read(text); err == nil {
			err = g.does(a)
		}
		if err != nil {
			return g, fmt.Errorf("action %d, %.40q: %w", i+1, text, err)
		}
	}
	return g, err
}

// Board is how the stones stand. No marking changes it.
func (g Game) Board() goban.Board { return g.boards[len(g.boards)-1] }

// BoardAfter is how they stood after so many moves, as Repeat counts them.
func (g Game) BoardAfter(moves int) goban.Board { return g.boards[moves+g.lead] }

// Turn is the side to move, else the one that would be.
func (g Game) Turn() goban.Side { return g.turn }

// Moves are the stones and passes so far; a handicap put down for Black is none. They are not to be changed.
func (g Game) Moves() []Move { return g.moves }

// Texts are all actions so far as they are kept. They are not to be changed.
func (g Game) Texts() []string { return g.texts }

// Keep is how many of the texts lead to the turn in which the move after so many was played, else all of them.
func (g Game) Keep(moves int) int {
	if moves < len(g.moves) {
		return g.moves[moves].text
	}
	return len(g.texts)
}

// Taken is how many stones a side has taken off, those that the other took off itself among them. They count for
// nothing.
func (g Game) Taken(by goban.Side) int { return g.taken[by] }

// Passes is how many the last moves in a row were. One more after three ends the game as the board stands.
func (g Game) Passes() int { return g.inARow }

// Placing is how many stones of a free handicap Black has still to put down.
func (g Game) Placing() int {
	if !g.Setup.Free {
		return 0
	}
	return max(0, g.Setup.Handicap-len(g.moves))
}

// Last is where the last stone was put; false where the last move was a pass or there is none.
func (g Game) Last() (goban.Point, bool) {
	if len(g.moves) == 0 || g.inARow > 0 {
		return goban.Point{}, false
	}
	return g.moves[len(g.moves)-1].At, true
}

// playing is why no stone and no pass can be played now; nil where one can.
func (g Game) playing() error {
	switch {
	case g.over:
		return ErrOver
	case g.counting:
		return ErrCounting
	}
	return nil
}

// put is the board after a stone of the side to move, with what comes off.
func (g Game) put(p goban.Point) (goban.Board, goban.Taken, error) {
	b := g.Board()
	if err := g.playing(); err != nil {
		return b, goban.Taken{}, err
	}
	if !b.Has(p) {
		return b, goban.Taken{}, goban.ErrPoint
	}
	if b.At(p) != goban.None {
		return b, goban.Taken{}, ErrOccupied
	}
	next, off := b.Put(g.turn, p)
	if len(off.Own) == 1 {
		return b, goban.Taken{}, ErrSingle
	}
	// boards are compared whole, every point of them
	if i := slices.Index(g.boards, next); i >= 0 {
		return b, goban.Taken{}, Repeat{i - g.lead}
	}
	return next, off, nil
}

// Look is what a stone of the side to move would take off, else why it is refused. Nothing is played.
func (g Game) Look(p goban.Point) (goban.Taken, error) {
	_, off, err := g.put(p)
	return off, err
}

// Closed is the point of a single stone just taken that cannot be won back yet, since the board would be as it was
// before; false where there is none.
func (g Game) Closed() (goban.Point, bool) {
	if len(g.moves) == 0 || len(g.moves[len(g.moves)-1].Off.Theirs) != 1 {
		return goban.Point{}, false
	}
	p := g.moves[len(g.moves)-1].Off.Theirs[0]
	_, err := g.Look(p)
	return p, errors.As(err, new(Repeat))
}

// Legal are the stones the side to move can put down, then its pass; none while the score is agreed or once the
// game is over.
func (g Game) Legal() (out []Action) {
	if g.playing() != nil {
		return nil
	}
	for _, p := range g.Board().Points() {
		if _, err := g.Look(p); err == nil {
			out = append(out, At(g.turn, p))
		}
	}
	if g.Placing() == 0 {
		out = append(out, By(g.turn, Pass))
	}
	return out
}

// Score is the board counted, the stones marked as dead taken off.
func (g Game) Score() area.Score { return area.Count(g.Board(), g.Dead(), g.Setup.Komi) }
