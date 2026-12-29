package application

import (
	"errors"
	"fmt"
	"strings"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"

	"inkgo/internal/domain/area"
	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// Shown is a board as it is to be drawn, with the marks on it.
type Shown struct {
	Board goban.Board
	// Last is ringed, Seen is where a stone of Turn is looked at and Closed a point that is closed for now.
	Last, Seen, Closed *goban.Point
	Turn               goban.Side
	// Part is the left foot of nine by nine points that are shown larger.
	Part *goban.Point
	// Tried are numbered in their order, Dead crossed out and Free ringed.
	Tried, Dead, Free []goban.Point
	// Score marks whose every empty point is; Neutral has only those marked that count for nobody.
	Score   *area.Score
	Neutral bool
}

// Words are what is said about a game: a line on it, what there is to do and the key of the marks.
type Words struct{ Info, Said, Key string }

// Table is a game's page: the game itself, moves being tried in it or an ended one played through. What the shared
// part says is for a page upright, Narrow is the same beside a board on its side. Exact is whether a tap may place
// a stone at once.
type Table struct {
	gamedesk.Table
	Shown
	Narrow Words
	Exact  bool
	Sums   *Sums // of a score set out in full
	// Counting is whether the score is being agreed.
	Counting bool
	komi     string // is said with the key where the line on the game has no room for it
}

// The keys of the marks.
const (
	ringed  = "Ring: the last stone played."
	guides  = "Blue lines: where the stone would go."
	shut    = "Square: closed until the board has changed."
	numbers = "Numbers: the stones tried, in order. Only the first can be kept."
	passing = "Passing gives up a turn. Two passes in a row stop the game for counting."
	squares = "Squares: whose point it is."
)

// Table is the game's page as it stands.
func (t *Desk) Table() Table {
	g, of := t.Sit.Game(), t.game()
	v := Table{Shown: Shown{Board: of.Board(), Last: last(of)}, komi: "Komi " + of.Setup.Komi.String() + "."}
	if n := of.Setup.Handicap; n > 0 {
		v.komi += fmt.Sprintf(" Handicap %d.", n)
	}
	v.Table = t.Desk.Table(func(Game, int) string { return "" })
	v.moves(g, len(of.Moves()))
	t.plates(&v, of)
	switch {
	case t.tries():
		t.trying(&v)
	case t.S.Page == gamedesk.Replay:
		t.replay(&v)
	case g.Over():
		t.over(&v)
	case g.Paused:
		t.Paused(&v.Table, "The board")
	case t.Ask != gamedesk.Nothing:
		t.question(&v)
	case t.stuck():
		t.fault(&v)
	case t.earlier:
		t.before(&v)
	case of.Counting():
		t.counting(&v)
	default:
		t.playing(&v)
	}
	if t.Says != "" {
		v.Said, v.Narrow.Said = t.Says, t.Says
	}
	v.fills()
	return v
}

// fills has both layouts say the same where nothing else was said and puts komi where it would be missed.
func (v *Table) fills() {
	for _, w := range []struct {
		wide *string
		same string
	}{{&v.Narrow.Info, v.Info}, {&v.Narrow.Said, v.Said}, {&v.Narrow.Key, v.Key}} {
		if *w.wide == "" {
			*w.wide = w.same
		}
	}
	if v.Covered {
		return
	}
	v.Narrow.Key = strings.TrimSpace(v.komi + " " + v.Narrow.Key)
	if len(v.Buttons) > 0 {
		v.Key = strings.TrimSpace(v.komi + " " + v.Key)
	}
}

// says sets what is said, in fewer words beside the board where there are any.
func (v *Table) says(words, fewer string) { v.Said, v.Narrow.Said = words, fewer }

// moves has the line on the game say which move comes after so many.
func (v *Table) moves(g Game, moves int) {
	move := fmt.Sprintf(", move %d", moves+1)
	v.Info, v.Narrow.Info = about(g)+move, g.Set.Size.Name()+" "+gamedesk.Counts(g)+move
}

// informs sets the line on the game, which then needs no komi beside the key.
func (v *Table) informs(line string) { v.Info, v.Narrow.Info, v.komi = line, line, "" }

// plates fills in what is under the names: the overtime, the rating, how strong the computer is, else how many
// stones were taken.
func (t *Desk) plates(v *Table, of game.Game) {
	g := t.Sit.Game()
	for i := range v.Plates {
		if p := &v.Plates[i]; g.Clock.Timed() && overtime(g, i, t.Sit.Left(i)) != "" {
			p.Under = overtime(g, i, t.Sit.Left(i))
		} else if p.Under == "" {
			p.Under = fmt.Sprintf("took %d", of.Taken(goban.Sides[i]))
		}
	}
}

// took puts under the names how many stones were taken by a point of the game.
func (v *Table) took(by game.Game) {
	for i := range v.Plates {
		v.Plates[i].Under = fmt.Sprintf("took %d", by.Taken(goban.Sides[i]))
	}
}

// tags has nobody marked as the one to move, else one seat with a word.
func (v *Table) tags(at int, word string) {
	for i := range v.Plates {
		v.Plates[i].Tag = ""
	}
	if at >= 0 {
		v.Plates[at].Tag = word
	}
}

// answers gives a question its two buttons and the way home; what was said in the key stays.
func (v *Table) answers(yes, no string) {
	key, beside := v.Key, v.Beside
	v.Answers(yes, no)
	v.Key, v.Beside = strings.TrimSpace(beside+" "+key), ""
}

// button adds one under what is said.
func (v *Table) button(label string, act gamedesk.Act, strong bool) {
	v.Buttons = append(v.Buttons, gamedesk.Button{Label: label, Act: act, Strong: strong})
}

// playing fills in a game that goes on.
func (t *Desk) playing(v *Table) {
	g, of := t.Sit.Game(), t.game()
	v.Key, v.Exact, v.Turn = "", t.atOnce(), of.Turn()
	if v.Last != nil {
		v.Key = ringed
	}
	if p, ok := of.Closed(); ok {
		v.Closed = &p
		v.Narrow.Key = shut + " " + v.Key
		v.Key = v.Narrow.Key
	}
	v.Tools = t.tools(v.Live)
	if g.Clock.Timed() {
		v.Key, v.komi = strings.TrimSpace(runs(g.Clock)+" "+v.Key), ""
		v.Narrow.Key = v.Key
	}
	mover, by := of.Turn().Name(), of.Turn().Other().Name()
	switch {
	case !v.Live:
		v.Said = "The computer is thinking."
	case t.refused != nil:
		t.refuses(v)
	case t.seen != nil:
		t.looking(v, of)
	case of.Placing() > 0:
		v.Said = fmt.Sprintf("Black puts down the handicap: stone %d of %d.", len(of.Moves())+1, of.Setup.Handicap)
	case of.Passes() == passesToEnd-1:
		v.Said = by + " passed. Pass as well to end the game."
		v.Key = "One more pass ends the game as the board stands, nothing taken off: " + of.Score().Text() + "."
	case of.Passes() == passesToEnd/2:
		v.informs(about(g))
		v.Said = mover + " to move: play on, take what is dead."
		v.Key = "Two more passes end the game as the board stands, nothing taken off: " + of.Score().Text() + "."
	case of.Passes() == 1:
		v.Said, v.Key = by+" passed. Pass as well to count the score.", passing
	case g.Clock.Timed():
		v.Said = t.Spoken(g, t.Sit.Turn()) + "'s clock is running."
	default:
		v.Said = "Tap a point to play there."
		if !v.Exact {
			v.Said = "Tap a point to see the stone there first."
		}
	}
	if of.Passes() > 0 {
		v.Narrow.Key = v.Key
	}
}

// passesToEnd is how many passes in a row end a game (R-13); half as many stop it for counting (R-9).
const passesToEnd = 4

// tools are what can be done in a game that goes on. While a stone is being looked at there is no need to try one
// as well.
func (t *Desk) tools(live bool) []gamedesk.Act {
	g := t.Sit.Game()
	of := []gamedesk.Act{gamedesk.GoHome}
	if live && t.game().Placing() == 0 {
		of = append(of, PassTurn)
	}
	if t.canTakeBack() {
		of = append(of, gamedesk.TakeBack)
	}
	if live && !g.Rated && t.seen == nil {
		of = append(of, gamedesk.TryMove)
	}
	if g.Clock.Timed() {
		of = append(of, gamedesk.Pause)
	}
	return append(of, gamedesk.Resign)
}

// looking fills in a stone that is looked at before it is placed.
func (t *Desk) looking(v *Table, of game.Game) {
	v.Seen, v.Part = t.seen, t.part
	v.Key = strings.TrimSpace(guides + " " + v.Key)
	v.Narrow.Key = v.Key
	name := t.seen.Name()
	off, _ := of.Look(*t.seen)
	if n := len(off.Own); n > 0 {
		v.Said = fmt.Sprintf("%s takes off %d of your own stones.", name, n)
		v.button("Play "+name, Place, false)
		v.button("Not there", NotThere, false)
		return
	}
	v.Said = fmt.Sprintf("%s at %s? Tap it again to play.", of.Turn().Name(), name)
	v.button("Play "+name, Place, true)
	switch size := int(of.Setup.Size); {
	case t.part != nil:
		c, r := t.part.Column, t.part.Row
		v.Said = fmt.Sprintf("Closer: %s to %s, %d to %d.", goban.Letter(c), goban.Letter(c+Across-1), r+1, r+Across)
		v.button("Whole board", Closer, false)
	case size > Across:
		v.button("Closer", Closer, false)
	default:
		v.button("Not there", NotThere, false)
	}
}

// refuses fills in why a stone was refused (FR-025).
func (t *Desk) refuses(v *Table) {
	at, back := t.refused.at.Name(), game.Repeat{}
	v.Seen, v.Part = t.seen, t.part
	switch why := t.refused.why; {
	case errors.Is(why, game.ErrOccupied):
		v.Said = "There is a stone on " + at + " already."
	case errors.As(why, &back):
		v.says(at+" is refused: "+why.Error()+".", "Not "+at+": "+strings.Replace(why.Error(), "as it was ", "as ", 1)+".")
		v.Closed = &t.refused.at
		v.Key = shut + " " + ringed
		v.Narrow.Key = "Square: closed for now. Ring: the last stone."
		v.button("See that board", SeeEarlier, false)
	default:
		v.Said = at + " is refused: " + why.Error() + "."
	}
}

// before fills in the board that a refused stone would have brought back (FR-026).
func (t *Desk) before(v *Table) {
	var back game.Repeat
	errors.As(t.refused.why, &back)
	v.informs("nothing is changed")
	of := t.game()
	was, _ := game.Replay(of.Setup, of.Texts()[:of.Keep(max(0, back.After))])
	v.Shown = Shown{Board: of.BoardAfter(back.After)}
	v.took(was)
	v.Said, v.Key = "This was the board "+strings.TrimPrefix(back.Error(), "the board would be as it was ")+".", "No move may bring back an earlier board."
	// a pass leaves the board as it was, so the move that first led to one put a stone down
	for _, m := range of.Moves()[max(0, back.After-1):max(0, back.After)] {
		v.Last, v.Key = &m.At, v.Key+" "+ringed
	}
	v.Title, v.Live, v.Tools = "Earlier", false, nil
	v.tags(gamedesk.None, "")
	v.button("Back to the game", NotThere, true)
}

// winner is the seat that won an ended game, gamedesk.None for nobody.
func winner(g Game) int {
	if g.End.Winner == played.Nobody {
		return gamedesk.None
	}
	return g.End.Winner
}
