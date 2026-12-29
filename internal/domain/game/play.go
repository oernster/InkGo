package game

import (
	"slices"

	"inkgo/internal/domain/goban"
)

// Over reports whether the game has ended by its score.
func (g Game) Over() bool { return g.over }

// Counting reports whether the players are agreeing on the dead stones.
func (g Game) Counting() bool { return g.counting }

// Agreed reports whether a side has agreed with the marking there is.
func (g Game) Agreed(s goban.Side) bool { return g.agreed[s] }

// Play is the game after an action, else why it is refused; the game is then as it was.
func (g Game) Play(a Action) (Game, error) {
	next := g
	// what is added to a game goes into lists of its own
	next.moves, next.boards, next.texts = slices.Clip(g.moves), slices.Clip(g.boards), slices.Clip(g.texts)
	if err := next.does(a); err != nil {
		return g, err
	}
	return next, nil
}

// does is an action in the game itself, which one that is refused leaves as it was.
func (g *Game) does(a Action) (err error) {
	switch {
	case g.over:
		return ErrOver
	case a.Kind == Stone || a.Kind == Pass:
		a, err = g.move(a)
	default:
		a, err = g.count(a)
	}
	if err == nil {
		g.texts = append(g.texts, a.Text())
	}
	return err
}

// move plays a stone or a pass.
func (g *Game) move(a Action) (Action, error) {
	if a.By != goban.None && a.By != g.turn {
		return a, ErrTurn
	}
	a.By = g.turn
	next, off := g.Board(), goban.Taken{}
	err := g.playing()
	switch {
	case a.Kind == Stone:
		next, off, err = g.put(a.At)
	case err == nil && g.Placing() > 0:
		err = ErrHandicap
	}
	if err != nil {
		return a, err
	}
	g.taken[a.By] += len(off.Theirs)
	g.taken[a.By.Other()] += len(off.Own)
	g.boards = append(g.boards, next)
	g.moves = append(g.moves, Move{a, off, len(g.texts)})
	if g.Placing() == 0 {
		g.turn = g.turn.Other()
	}
	if a.Kind == Stone {
		g.inARow = 0
		return a, nil
	}
	g.inARow++
	switch g.inARow {
	case toCount:
		g.counting = true
	case toEnd:
		g.over = true
	}
	return a, nil
}

// count does what can be done while the score is agreed.
func (g *Game) count(a Action) (Action, error) {
	if !g.counting {
		return a, ErrNotCounting
	}
	switch a.Kind {
	case Agree:
		if a.By == goban.None {
			return a, ErrTurn
		}
		g.agreed[a.By] = true
		if g.agreed[goban.Black] && g.agreed[goban.White] {
			g.counting, g.over = false, true
		}
		return a, nil
	case Mark:
		strings, err := g.strings(a.Dead)
		if err != nil {
			return a, err
		}
		a.Dead = strings
		if !slices.Equal(strings, g.dead) {
			g.dead, g.agreed = strings, [2]bool{}
		}
		return a, nil
	}
	// the passes still stand: two more end the game as it is
	g.counting, g.dead, g.agreed = false, nil, [2]bool{}
	return GoOn, nil
}

// inOrder is the order in which the points of a marking are written: row after row from the foot.
func inOrder(a, b goban.Point) int {
	if a.Row != b.Row {
		return a.Row - b.Row
	}
	return a.Column - b.Column
}

// strings are the strings that hold the points, each told by the first of its stones.
func (g Game) strings(points []goban.Point) (out []goban.Point, err error) {
	for _, p := range points {
		if !g.Board().Has(p) || g.Board().At(p) == goban.None {
			return nil, ErrNoStone
		}
		stones, _ := g.Board().Joined(p)
		out = append(out, slices.MinFunc(stones, inOrder))
	}
	slices.SortFunc(out, inOrder)
	return slices.Compact(out), nil
}

// Dead are all stones marked as dead, those of the final marking once the score has decided.
func (g Game) Dead() (out []goban.Point) {
	for _, p := range g.dead {
		stones, _ := g.Board().Joined(p)
		out = append(out, stones...)
	}
	return out
}

// Toggle is the marking after a tap on a stone: its string is marked as dead, else no longer.
func (g Game) Toggle(p goban.Point) (Action, error) {
	one, err := g.strings([]goban.Point{p})
	if err != nil {
		return Action{}, err
	}
	if i := slices.Index(g.dead, one[0]); i >= 0 {
		return Marked(slices.Delete(slices.Clone(g.dead), i, i+1)...), nil
	}
	return g.also(one), nil
}

// Beside is the marking with a stone's string and every other of its colour that can be reached from it without
// crossing a stone of the other colour.
func (g Game) Beside(p goban.Point) (Action, error) {
	one, err := g.strings([]goban.Point{p})
	if err != nil {
		return Action{}, err
	}
	side := g.Board().At(p)
	near, _ := g.Board().Reach(one[0], side, goban.None)
	return g.also(slices.DeleteFunc(near, func(q goban.Point) bool { return g.Board().At(q) != side })), nil
}

// also is the marking there is with more stones, all of them on the board.
func (g Game) also(points []goban.Point) Action {
	all, _ := g.strings(append(slices.Clone(g.dead), points...))
	return Marked(all...)
}
