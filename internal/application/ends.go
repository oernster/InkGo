package application

import (
	"fmt"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"

	"inkgo/internal/domain/area"
	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// Sums are a score set out in full: Rows are a name with what Black and White have, the last of them all of it
// together. Nobody is how many empty points count for neither. Note is a line under them.
type Sums struct {
	Rows   [][3]string
	Nobody string
	Note   string
	// More offers to mark what goes with the stone marked last.
	More bool
}

func sums(s area.Score) *Sums {
	of := func(n [2]int) (string, string) { return fmt.Sprint(n[goban.Black]), fmt.Sprint(n[goban.White]) }
	row := func(name, black, white string) [3]string { return [3]string{name, black, white} }
	b, w := of(s.Stones)
	x, y := of(s.Empty)
	return &Sums{Nobody: fmt.Sprint(s.Neutral), Rows: [][3]string{
		row("Stones", b, w), row("Empty points", x, y), row("Komi", "0", s.Komi.String()),
		row("Together", s.Total(goban.Black).String(), s.Total(goban.White).String()),
	}}
}

// short is what a side has in one line, for the plate of a page upright.
func short(s area.Score, side goban.Side) string {
	komi := ""
	if side == goban.White {
		komi = " + " + s.Komi.String()
	}
	return fmt.Sprintf("%d stones + %d empty%s = %s", s.Stones[side], s.Empty[side], komi, s.Total(side))
}

// verdict is who is ahead, at the head of a sentence.
func verdict(s area.Score) string {
	if side, _ := s.Lead(); side == goban.None {
		return "A tie"
	}
	return s.Text()
}

// counting fills in the score as it is being agreed (FR-052 to FR-060).
func (t *Desk) counting(v *Table) {
	g, of := t.Sit.Game(), t.game()
	v.Counting, v.Last, v.Tools = true, nil, []gamedesk.Act{gamedesk.GoHome}
	v.informs(of.Setup.Size.Name() + ", counting")
	if v.Live = t.Counted(); !v.Live {
		v.Said, v.Key = "The computer looks for dead stones.", ""
		return
	}
	s := of.Score()
	v.Score, v.Dead = &s, of.Dead()
	v.Sums = sums(s)
	asked := t.asked()
	v.tags(seat(asked), "to agree")
	v.took(of)
	for i := range v.Plates {
		v.Plates[i].More = short(s, goban.Sides[i])
	}
	v.Key, v.Narrow.Key = "Squares: empty points of that colour. Red cross: dead, comes off. Tap a stone to change it.", squares+" Red cross: dead, tap to change."
	open := ""
	if s.Neutral > 0 {
		open = gamedesk.Many(s.Neutral, "open point") + ": worth filling, unless in a seki."
	}
	v.Beside = "Not agreed? Play on and take it, at no cost. For nobody: " + v.Sums.Nobody + ". Stones taken: not counted."
	if open != "" {
		v.Beside = "Not agreed? Play on and take it, at no cost. " + open
	}
	v.Sums.Note = "Not agreed? Play on: it costs no points."
	if open != "" {
		v.Sums.Note = open
	}
	_, v.Sums.More = t.alongside()

	who := t.Spoken(g, seat(asked))
	v.Said = fmt.Sprintf("%s. Agree, %s?", verdict(s), who)
	switch {
	case t.changed():
		v.says(verdict(s)+". The computer agrees with its own marking alone.", verdict(s)+". The computer disagrees.")
		v.button("Undo change", UndoMarks, true)
	case t.proposed() > 0:
		v.says(fmt.Sprintf("The computer marked %s as dead: %s.", t.proposal(), s.Text()), v.Said)
		v.button("Agree", AgreeScore, true)
	default:
		v.button(who+" agrees", AgreeScore, true)
	}
	v.button("Play on", PlayOn, false)
}

// over fills in an ended game.
func (t *Desk) over(v *Table) {
	g, of := t.Sit.Game(), t.game()
	v.informs(about(g))
	v.Said, v.Live, v.Key = t.result(g), false, ""
	v.tags(winner(g), "won")
	v.Tools = []gamedesk.Act{gamedesk.GoHome, gamedesk.Rematch, gamedesk.GoGames, gamedesk.Notes}
	after := "The game is kept under Games."
	if g.Counts() {
		after = "Both ratings changed."
	}
	if !of.Over() {
		if v.Last != nil {
			v.Key = ringed + " "
		}
		v.Key += after
		return
	}
	s := of.Score()
	v.Board, v.Score, v.Last, v.Sums = s.Board, &s, nil, sums(s)
	for i := range v.Plates {
		v.Plates[i].More = short(s, goban.Sides[i])
	}
	v.Key = fmt.Sprintf("Squares: empty points of that colour. For nobody: %d. %s", s.Neutral, after)
	if v.Narrow.Key = squares + " Kept under Games."; g.Counts() {
		v.Narrow.Key = squares + " " + after
	}
}

// replay fills in an ended game played through.
func (t *Desk) replay(v *Table) {
	g, of := t.Sit.Game(), t.game()
	steps, step := len(of.Moves()), t.S.Step
	if step == steps {
		t.over(v)
	} else {
		was, _ := game.Replay(of.Setup, of.Texts()[:of.Keep(step)])
		v.informs(about(g))
		v.Shown = Shown{Board: was.Board(), Last: last(was)}
		v.Said = "Before the first move."
		if step > 0 {
			v.Said = fmt.Sprintf("After move %d of %d: %s.", step, steps, of.Moves()[step-1].Text())
		}
		v.Live, v.Key = false, brief(g)+" in the end."
		if v.Last != nil {
			v.Key += " " + ringed
		}
		v.tags(gamedesk.None, "")
		v.took(was)
	}
	v.Steps, v.Step = steps, step
	v.Tools = []gamedesk.Act{gamedesk.GoHome, gamedesk.GoGames, gamedesk.Notes, gamedesk.Rematch}
}

// result is how a game ended, in a sentence.
func (t *Desk) result(g Game) string {
	at := winner(g)
	switch {
	case g.End.Reason == played.Agreed:
		return "Left unfinished by agreement: nobody wins."
	case at == gamedesk.None:
		return "A tie: both have the same score."
	}
	wins, loses := t.Spoken(g, at), t.Spoken(g, 1-at)
	switch g.End.Reason {
	case played.Resigned:
		return fmt.Sprintf("%s wins: %s resigned.", wins, loses)
	case played.TimeUp:
		return fmt.Sprintf("%s wins: %s ran out of time.", wins, loses)
	}
	return fmt.Sprintf("%s wins: %s.", wins, g.End.How)
}

// brief is how a game ended in a word or two.
func brief(g Game) string {
	at := winner(g)
	switch {
	case g.End.Reason == played.Agreed:
		return "Abandoned"
	case at == gamedesk.None:
		return "A tie"
	case g.End.Reason == played.Ruled:
		return g.End.How
	}
	return goban.Sides[at].Name() + " won"
}
