package application

import (
	"fmt"

	"remarkablepro-common/application/gamebook"
	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"

	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// rated is the board whose ratings a list and a player's page show first.
const rated = goban.Size(9)

// on wants the games on boards of a size.
func on(s goban.Size) func(Game) bool { return func(g Game) bool { return g.Set.Size == s } }

// narrowings are the ways to narrow the list of games. Where there is no computer to play there is none to look for.
func narrowings(opponent bool) []gamedesk.Narrowing[Set] {
	void := func(g Game) bool { return g.Over() && g.End.Void }
	sizes := gamedesk.Narrowing[Set]{Under: "by board", Choices: []gamedesk.Wanted[Set]{{Button: "Every size"}}}
	for _, s := range goban.Sizes {
		sizes.Choices = append(sizes.Choices, gamedesk.Wanted[Set]{
			Button: s.Name(), After: " on " + s.Name(), Wants: func(g Game, _ int) bool { return g.Set.Size == s },
		})
	}
	results := gamedesk.ByResult[Set]()
	var of []gamedesk.Wanted[Set]
	for _, c := range results.Choices {
		if c.Button != "Draws" {
			of = append(of, c)
			continue
		}
		drawn := c.Wants
		c.Button, c.Before = "Ties", "tied "
		c.Wants = func(g Game, p int) bool { return drawn(g, p) && !void(g) }
		of = append(of, c, gamedesk.Wanted[Set]{Button: "Abandoned", Before: "abandoned ", Wants: func(g Game, _ int) bool { return void(g) }})
	}
	results.Choices = of
	kinds := gamedesk.ByKind[Set]()
	if !opponent {
		kinds.Choices = kinds.Choices[:len(kinds.Choices)-1]
	}
	return []gamedesk.Narrowing[Set]{{Under: "by player", Player: true}, sizes, results, kinds}
}

// mostBoards is how many boards of the list are remembered. There are far fewer rows on a page.
const mostBoards = 32

// Shown is how the board of a game in a list stands. Those once played through are remembered, since a page is drawn
// again at every tap.
func (t *Desk) Shown(g Game) Shown {
	if len(t.boards) > mostBoards {
		clear(t.boards)
	}
	r := t.boards[g.ID]
	if r == nil {
		r = &referee{}
		t.boards[g.ID] = r
	}
	of := r.game(g)
	if of.Over() {
		return Shown{Board: of.Score().Board}
	}
	return Shown{Board: of.Board(), Last: last(of)}
}

// kind is a game's size with what it counts for.
func kind(g Game) string { return g.Set.Size.Name() + ", " + gamedesk.Counts(g) }

// about is the same with its komi and its handicap.
func about(g Game) string {
	of := fmt.Sprintf("%s, komi %s", kind(g), g.Set.Komi)
	if n := g.Set.Handicap; n > 0 {
		of += ", " + gamedesk.Many(n, "stone")
	}
	return of
}

// About is a line on a game.
func (t *Desk) About(g Game) string {
	if g.Over() {
		return about(g)
	}
	return fmt.Sprintf("%s, move %d", kind(g), len(t.rules.game(g).Moves())+1)
}

// row says how a game ended the way players of Go do.
func (t *Desk) row(r *gamedesk.Row[Set]) {
	g := r.Game
	if !g.Over() {
		return
	}
	how := ""
	switch at := winner(g); {
	case g.End.Void:
		r.How = r.How[:0]
		how = "Abandoned by agreement"
	case at == gamedesk.None:
		r.How = r.How[:0]
		how = "A tie"
	case g.End.Reason == played.Resigned:
		how = " by resignation"
	case g.End.Reason == played.TimeUp:
		how = " on time"
	default:
		how = ", " + g.End.How
	}
	r.How = append(r.How, gamedesk.Said(how))
}

// counts are the games a player's figures are made from: one left unfinished by agreement is none (FR-063).
func counts(g Game) bool { return !g.Over() || !g.End.Void }

// someone says of a player in the list how many games there were, with the ratings on the larger boards.
func (t *Desk) someone(s *gamedesk.Someone) {
	s.All = t.Book.Tally(s.ID, func(g Game, _ int) bool { return counts(g) })
	if s.All.Games == 0 {
		s.Played = "no games yet"
		return
	}
	s.Played = fmt.Sprintf("%s, %d won.", gamedesk.Many(s.All.Games, "game"), s.All.Won)
	for _, size := range goban.Sizes[1:] {
		r := t.Book.Ratings(s.ID, on(size))
		s.Played += fmt.Sprintf(" %s: %d.", size.Name(), r[len(r)-1])
	}
}

// Front is the front page.
func (t *Desk) Front() gamedesk.FrontView[Set] {
	return t.Desk.Front(func(g Game) []string {
		of := t.rules.game(g)
		turn := fmt.Sprintf("Move %d, %s to move", len(of.Moves())+1, t.Spoken(g, seat(of.Turn())))
		if of.Counting() {
			turn = "The score is being counted"
		}
		return []string{turn, about(g)}
	})
}

// Player is the page of the player looked at.
func (t *Desk) Player() gamedesk.PlayerView {
	p := t.Looked()
	tally := func(wanted func(g Game, seat int) bool) gamebook.Tally {
		return t.Book.Tally(p.ID, func(g Game, seat int) bool { return counts(g) && wanted(g, seat) })
	}
	person := func(g Game) bool { return gamedesk.Machine(g) == gamedesk.None }
	heads := []string{"games", "won", "tied", "lost"}
	people := gamedesk.Figures{Title: "Against people", Heads: heads}
	for _, size := range goban.Sizes {
		if size != rated {
			people.Rows = append(people.Rows, gamedesk.Counted(size.Name(), tally(func(g Game, _ int) bool { return person(g) && g.Set.Size == size })))
			continue
		}
		for _, side := range goban.Sides {
			people.Rows = append(people.Rows, gamedesk.Counted(size.Name()+" as "+side.Name(),
				tally(func(g Game, at int) bool { return person(g) && g.Set.Size == size && at == seat(side) })))
		}
	}
	v := t.PlayerView(on(rated))
	v.Title, v.Tables = "Local rating on "+rated.Name(), []gamedesk.Figures{people}
	if t.opponent || tally(func(g Game, _ int) bool { return !person(g) }).Games > 0 {
		computer := gamedesk.Figures{Title: "Against the computer", Heads: heads}
		for level := range Strengths {
			computer.Rows = append(computer.Rows, gamedesk.Counted("Strength"+strength(level)[len("strength"):],
				tally(func(g Game, at int) bool { return !person(g) && g.Seats[1-at].Level == level })))
		}
		v.Tables = append(v.Tables, computer)
	}
	v.Says = fmt.Sprintf("From %s on this tablet, for this tablet only.", gamedesk.Many(v.Rated, "rated game"))
	for _, size := range goban.Sizes[1:] {
		r := t.Book.Ratings(p.ID, on(size))
		if n := len(r) - 1; n > 0 {
			v.Says += fmt.Sprintf(" %s: %d from %s.", size.Name(), r[n], gamedesk.Many(n, "game"))
		} else {
			v.Says += " " + size.Name() + ": no rated game yet."
		}
	}
	return v
}

// last is the last stone played, nil after a pass.
func last(of game.Game) *goban.Point {
	if p, ok := of.Last(); ok {
		return &p
	}
	return nil
}
