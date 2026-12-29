// Package application is what InkGo does, apart from any screen: the games being played and kept, the players, the
// computer's part and what is remembered between runs. A page asks for a view and answers a tap with Do.
package application

import (
	"errors"
	"slices"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"

	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// What the app is called and says of itself.
const (
	Name  = "InkGo"
	Motto = "Black and white. A quiet conversation."
)

// ruled is the version of RULES.md a game is played by. The app has no other rules.
const ruled = 1

// Set is what a game of Go asks before it begins, kept with it.
type Set struct {
	game.Setup
	Rules int
}

// Game is a game as it is kept. Its first seat has Black and its second White.
type Game = played.Game[Set]

// Setup is what is chosen on the page of a new game. A seat keeps its player while someone else sits there. Lot has
// chance say who has which colour.
type Setup struct {
	Seats [2]played.Seat
	Lot   bool
	Set   game.Setup
	Clock gameclock.Setting
	Rated bool
}

// Look is what the board and the stones look like, by its number in what is remembered.
type Look int

const (
	Wood Look = iota
	Plain
	HighContrast
	Looks // the number of them
)

// State is what is remembered between runs beside the games and the players.
type State struct {
	gamedesk.State
	Setup Setup
	// Bare is a board without letters and numbers.
	Bare bool
	// Otherwise are the boards on which a stone is placed in the other way than the one first offered.
	Otherwise []goban.Size
}

// firstSetup is what a new install offers.
func firstSetup() Setup {
	return Setup{Seats: [2]played.Seat{{Player: 1}, {Player: 2}}, Set: game.First}
}

// sound puts right what was read from a file and this app could not have written.
func (t *Desk) sound() {
	t.s.Otherwise = slices.DeleteFunc(t.s.Otherwise, func(s goban.Size) bool { return !s.Offered() })
	s := &t.s.Setup
	if s.Set.Check() != nil || !soundClock(s.Clock) || !t.SoundSeats(s.Seats[:], len(s.Seats)) {
		*s = firstSetup()
	}
	for i := range s.Seats {
		if s.Seats[i].Who == played.Machine && !t.opponent {
			s.Seats[i].Who = played.Named
		}
	}
	s.settles()
}

// ratable reports whether a game as chosen may be a rated one: two people with a name each, no handicap and the
// usual komi.
func (s *Setup) ratable() bool {
	one, two := s.Seats[0], s.Seats[1]
	return one.Who == played.Named && two.Who == played.Named && one.Player != two.Player && s.Set.Even()
}

// settles makes a game casual that may not be a rated one.
func (s *Setup) settles() { s.Rated = s.Rated && s.ratable() }

// twoTaps reports whether a stone is looked at before it is placed: on the largest board, whose points are small,
// unless the players chose otherwise.
func (t *Desk) twoTaps(on goban.Size) bool {
	return (on == goban.Largest) != slices.Contains(t.s.Otherwise, on)
}

// What a game that was kept is refused for.
var (
	errSet   = errors.New("not a game of Go this app has")
	errTexts = errors.New("its moves are not written as this app does")
	errEnded = errors.New("it did not end as its moves did")
)

// Check refuses a game that the rules could not have come to.
func Check(g Game) error {
	machines := 0
	for _, s := range g.Seats {
		if s.Who == played.Machine {
			machines++
		}
		if s.Level < 0 || s.Level >= len(Strengths) {
			return errSet
		}
	}
	if len(g.Seats) != len(goban.Sides) || machines > 1 || g.Starter != 0 || g.Teams != 0 || g.Set.Rules != ruled || g.Rated && !g.Set.Even() {
		return errSet
	}
	texts := g.Texts()
	of, err := game.Replay(g.Set.Setup, texts)
	if err != nil {
		return err
	}
	if !slices.Equal(of.Texts(), texts) {
		return errTexts
	}
	if want := ended(of); want != nil {
		if g.End == nil || *g.End != *want {
			return errEnded
		}
		return nil
	}
	if g.End != nil && !otherwise(*g.End) {
		return errEnded
	}
	return nil
}

// left is how a game ends that both players leave unfinished: nobody won and no rating changes.
var left = played.End{Winner: played.Nobody, Reason: played.Agreed, Void: true}

// otherwise reports whether a game may end so while its score has decided nothing.
func otherwise(e played.End) bool {
	switch e.Reason {
	case played.Resigned, played.TimeUp:
		return e.Winner != played.Nobody && !e.Void
	case played.Agreed:
		return e == left
	}
	return false
}

// ended is how the score ends a game; nil while it goes on.
func ended(of game.Game) *played.End {
	if !of.Over() {
		return nil
	}
	s := of.Score()
	winner, _ := s.Lead()
	if winner == goban.None {
		return &played.End{Winner: played.Nobody, How: s.Text()}
	}
	return &played.End{Winner: seat(winner), How: s.Text()}
}

// seat is where a colour sits.
func seat(s goban.Side) int { return int(s) }

// referee plays the games that are kept through by the rules. It remembers the last one, since the turn, the clocks
// and the page all ask about the same: a move more is then one move to play.
type referee struct {
	setup game.Setup
	of    game.Game
	known bool
}

// has reports how many of a game's texts are those remembered, all of them or none.
func (r *referee) has(g Game) (played int, ok bool) {
	before := r.of.Texts()
	if !r.known || r.setup != g.Set.Setup || len(before) > len(g.Moves) {
		return 0, false
	}
	for i, text := range before {
		if g.Moves[i].Text != text {
			return 0, false
		}
	}
	return len(before), true
}

// game is a sound game as the rules have it.
func (r *referee) game(g Game) game.Game {
	from, ok := r.has(g)
	if !ok {
		r.setup, r.known, from = g.Set.Setup, true, len(g.Moves)
		r.of, _ = game.Replay(r.setup, g.Texts())
	}
	for _, m := range g.Moves[from:] {
		a, _ := game.Read(m.Text)
		r.of, _ = r.of.Play(a)
	}
	return r.of
}
