package application

import (
	"strings"

	"remarkablepro-common/application/gamedesk"

	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// marks marks the string of a stone as dead, else no longer. A tap on an empty point does nothing.
func (t *Desk) marks(p goban.Point) {
	a, err := t.game().Toggle(p)
	if err != nil {
		return
	}
	if t.does(a) && t.isDead(p) {
		t.marked = &p
	}
}

func (t *Desk) isDead(p goban.Point) bool {
	for _, q := range t.game().Dead() {
		if q == p {
			return true
		}
	}
	return false
}

// alongside is the marking with what goes with the stone marked last; false where that adds nothing (FR-053).
func (t *Desk) alongside() (game.Action, bool) {
	if t.marked == nil {
		return game.Action{}, false
	}
	g := t.game()
	a, _ := g.Beside(*t.marked)
	after, _ := g.Play(a)
	return a, len(after.Dead()) > len(g.Dead())
}

// counts answers a tap on what can be done while the score is agreed.
func (t *Desk) counts(a gamedesk.Act) {
	if !t.Counted() {
		return
	}
	switch at := t.proposed(); a {
	case WithBeside:
		if a, more := t.alongside(); more {
			t.does(a)
		}
	case PlayOn:
		t.does(game.GoOn)
	case AgreeScore:
		if !t.changed() {
			t.does(game.By(t.asked(), game.Agree))
		}
	case UndoMarks:
		if at > 0 {
			t.Saves(func() error { return t.Sit.Back(at) })
		}
	}
}

// Counted reports whether the players see the score to agree on it. While the computer looks for dead stones they do
// not yet.
func (t *Desk) Counted() bool {
	return t.S.Page == gamedesk.Play && t.Ask == gamedesk.Nothing && !t.Sit.Game().Over() && !t.Sit.Game().Paused && t.game().Counting() &&
		(gamedesk.Machine(t.Sit.Game()) == gamedesk.None || t.proposed() > 0)
}

// proposed is how many texts there were once the computer had agreed with a marking of its own in the counting that
// goes on; 0 where it has not.
func (t *Desk) proposed() int {
	machine := gamedesk.Machine(t.Sit.Game())
	if machine == gamedesk.None {
		return 0
	}
	g := t.game()
	texts, agrees := g.Texts(), game.By(goban.Sides[machine], game.Agree).Text()
	for i := g.Keep(len(g.Moves()) - 1); i < len(texts); i++ {
		if texts[i] == agrees {
			return i + 1
		}
	}
	return 0
}

// changed reports whether a person changed the computer's marking, with which alone it agrees (FR-089).
func (t *Desk) changed() bool {
	at := t.proposed()
	return at > 0 && !t.game().Agreed(goban.Sides[gamedesk.Machine(t.Sit.Game())])
}

// asked is who is to agree with the score: the side to move, else the one that has not yet.
func (t *Desk) asked() goban.Side {
	g, machine := t.game(), gamedesk.Machine(t.Sit.Game())
	side := g.Turn()
	if g.Agreed(side) || seat(side) == machine {
		return side.Other()
	}
	return side
}

// proposal is what the computer marked, in words.
func (t *Desk) proposal() string {
	const most = 3 // names to read
	marked := strings.Fields(t.game().Texts()[t.proposed()-2])[1:]
	switch n := len(marked); {
	case n == 0:
		return "nothing"
	case n > most:
		return gamedesk.Many(n, "string")
	case n == 1:
		return marked[0]
	default:
		return strings.Join(marked[:n-1], ", ") + " and " + marked[n-1]
	}
}
