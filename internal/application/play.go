package application

import (
	"errors"
	"slices"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/sitting"
	"remarkablepro-common/domain/played"

	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// plays answers a tap on a game's page that is this game's own; false for one that every app answers alike.
func (t *Desk) plays(a gamedesk.Act, at int) bool {
	switch a {
	case Point, Near:
		t.points(at, a == Point)
	case Place:
		if t.seen != nil {
			t.puts(*t.seen)
		}
	case NotThere:
		t.seen, t.part = nil, nil
	case Closer:
		t.closer()
	case SeeEarlier:
	case PassTurn:
		if t.Live() && t.game().Placing() == 0 {
			t.Ask = askPass // the clock goes on: whether to pass is part of the turn
		}
	case WithBeside, AgreeScore, PlayOn, UndoMarks:
		t.counts(a)
	case AsTwo:
		t.asTwo()
	case LeaveOff:
		t.Asks(askLeave)
	case gamedesk.TryMove, gamedesk.LeaveTrying: // the clocks stand while moves are tried (FR-076)
		t.seen, t.part = nil, nil
		t.Sit.Stands(a == gamedesk.TryMove)
		return false
	case gamedesk.TakeBack:
		t.takesBack()

	case gamedesk.PlayTried:
		t.playsTried()
	case gamedesk.Rematch:
		t.again()
	case gamedesk.Yes:
		return t.agrees()
	default:
		return false
	}
	return true
}

// agrees does what was asked about, where the question is this game's own.
func (t *Desk) agrees() bool {
	switch t.Ask {
	case gamedesk.AskBack:
		t.Saves(func() error { return t.Sit.Back(t.back()) })
	case askPass:
		t.Asks(gamedesk.Nothing)
		t.does(game.By(goban.None, game.Pass))
	case askLeave:
		t.Saves(func() error { return t.Sit.Ends(left) })
	default:
		return false
	}
	return true
}

// tries reports whether a branch is open.
func (t *Desk) tries() bool { return t.S.Page == gamedesk.Trying }

// here is the game that a tap plays in: the branch, else the game itself.
func (t *Desk) here() game.Game {
	g := t.game()
	if t.tries() {
		for _, p := range t.tried {
			g, _ = g.Play(game.At(goban.None, p))
		}
	}
	return g
}

// points answers a tap on the board: exact is one that can only mean its point. A stone is looked at first unless it
// is to be placed at once; one that would take off its own is always looked at (FR-024).
func (t *Desk) points(at int, exact bool) {
	g := t.here()
	all := g.Board().Points()
	if at < 0 || at >= len(all) {
		return
	}
	p := all[at]
	if t.Counted() {
		t.marks(p)
		return
	}
	if !t.tries() && !t.Live() || g.Counting() {
		return
	}
	off, err := g.Look(p)
	switch {
	case err != nil:
		t.refused = &refusal{p, err}
	case t.seen != nil && *t.seen == p, exact && t.atOnce() && len(off.Own) == 0:
		t.puts(p)
	default:
		t.seen = &p
	}
}

// atOnce reports whether a tap close to a point places a stone there. While one is looked at a tap moves it.
func (t *Desk) atOnce() bool { return !t.twoTaps(t.Sit.Game().Set.Size) && t.seen == nil }

// puts puts a stone down, in the branch or in the game itself.
func (t *Desk) puts(p goban.Point) {
	if t.tries() {
		t.tried, t.seen, t.part = append(t.tried, p), nil, nil
		return
	}
	t.does(game.At(goban.None, p))
}

// does is an action in the game itself, saved before it shows.
func (t *Desk) does(a game.Action) bool {
	after, err := t.game().Play(a)
	if err == nil {
		texts := after.Texts()
		err = t.Sit.Play(texts[len(texts)-1], ended(after))
	}
	if err != nil && !(errors.Is(err, sitting.ErrTime) && t.Sit.Game().Over()) {
		t.Says = gamedesk.NotMade
		return false
	}
	t.Shows()
	return true
}

// Across is how many points each way are shown larger. No board has fewer.
const Across = 9

// closer shows the points round the stone that is looked at larger, else the whole board again.
func (t *Desk) closer() {
	if t.part != nil || t.seen == nil {
		t.part = nil
		return
	}
	size := int(t.here().Board().Size())
	from := func(v int) int { return min(max(v-Across/2, 0), size-Across) }
	t.part = &goban.Point{Column: from(t.seen.Column), Row: from(t.seen.Row)}
}

// playsTried plays the first of the stones tried in the game itself. The game cannot have gone on meanwhile:
// whatever moves or ends it shows it, which lets go of the branch.
func (t *Desk) playsTried() {
	if len(t.tried) == 0 {
		return
	}
	first := t.tried[0]
	t.Sit.Stands(false)
	t.Shows()
	t.does(game.At(goban.None, first))
}

// takesBack takes a move back: at once from a branch and from a game against the computer, else once the other
// player agrees. Asked for again it goes a move further (FR-074).
func (t *Desk) takesBack() {
	switch g := t.Sit.Game(); {
	case t.tries():
		t.tried, t.seen, t.part = t.tried[:max(0, len(t.tried)-1)], nil, nil
	case !t.canTakeBack():
	case gamedesk.Machine(g) != gamedesk.None:
		t.goes = t.toOwnTurn()
		t.Saves(func() error { return t.Sit.Back(t.back()) })
	default:
		t.goes++
		t.Asks(gamedesk.AskBack)
	}
}

// back is how many texts are left once so many moves as are asked for have gone.
func (t *Desk) back() int { return t.game().Keep(len(t.game().Moves()) - t.goes) }

// toOwnTurn is how many moves go until a person playing the computer has their last turn again; 0 where they had
// none.
func (t *Desk) toOwnTurn() int {
	moves, machine := t.game().Moves(), gamedesk.Machine(t.Sit.Game())
	for i, m := range slices.Backward(moves) {
		if seat(m.By) != machine {
			return len(moves) - i
		}
	}
	return 0
}

// canTakeBack reports whether there is a move to take back, one more than is asked for already.
func (t *Desk) canTakeBack() bool {
	g, of := t.Sit.Game(), t.game()
	if g.Over() || g.Rated || of.Counting() {
		return false
	}
	if gamedesk.Machine(g) != gamedesk.None {
		return t.toOwnTurn() > 0
	}
	return len(of.Moves()) > t.goes
}

// again starts the same game with the colours changed over.
func (t *Desk) again() {
	next := Game{Start: t.Sit.Game().Start}
	next.Seats = []played.Seat{next.Seats[1], next.Seats[0]}
	t.Begins(next)
}

// asTwo has a game against the computer go on between two people, a guest in its seat (FR-083).
func (t *Desk) asTwo() {
	g := t.Sit.Game()
	at := gamedesk.Machine(g)
	if at == gamedesk.None {
		return
	}
	g.Seats = slices.Clone(g.Seats)
	g.Seats[at] = played.Seat{Who: played.Guest}
	kept, err := t.Book.Save(g)
	if err != nil {
		t.Says = gamedesk.NotMade
		return
	}
	t.Opens(kept)
}

// Extras are the acts of a game in the corner menu, with their labels: a game between two people can be left
// unfinished as well (FR-063).
func (t *Desk) Extras() (acts []gamedesk.Act, labels []string) {
	acts, labels = t.Desk.Extras()
	if acts != nil && gamedesk.Machine(t.Sit.Game()) == gamedesk.None {
		acts, labels = append(acts, LeaveOff), append(labels, "Leave it unfinished for good")
	}
	return acts, labels
}
