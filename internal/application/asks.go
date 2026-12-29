package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/gamedesk"

	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// question fills in what is asked with its answers.
func (t *Desk) question(v *Table) {
	g, of := t.Sit.Game(), t.game()
	if v.Last != nil {
		v.Key = ringed
	}
	switch t.Ask {
	case gamedesk.AskBack:
		t.asksBack(v)
	case askPass:
		v.Said = "Pass? " + t.Spoken(g, 1-t.Sit.Turn()) + " then moves."
		if of.Passes() == passesToEnd-1 {
			v.Said = "Pass? The game then ends: " + of.Score().Text() + "."
		} else if of.Passes() == 1 {
			v.Said = "Pass? The score is then counted."
		}
		v.answers("Yes, pass", "No, play on")
	case askLeave:
		v.Said = "Leave this game unfinished for good?"
		v.Beside = "Nobody then wins and no rating changes."
		v.answers("We both agree", "No, play on")
	default:
		key := v.Key
		t.Question(&v.Table)
		v.Key, v.Beside = strings.TrimSpace(v.Beside+" "+key), ""
	}
}

// asksBack fills in that a player asks to go back to a board. It is the one who made the first of the moves that go.
func (t *Desk) asksBack(v *Table) {
	g, of := t.Sit.Game(), t.game()
	moves := of.Moves()
	first := len(moves) - t.goes
	gone := moves[first:]
	was, _ := game.Replay(of.Setup, of.Texts()[:t.back()])
	v.Shown = Shown{Board: was.Board(), Last: last(was)}
	v.took(was)
	v.moves(g, first)
	if v.Key = ""; v.Last != nil {
		v.Key = ringed
	}
	asks, answers := t.Spoken(g, seat(gone[0].By)), seat(gone[0].By.Other())
	ask := asks + " asks to go back to this board"
	v.says(fmt.Sprintf("%s, before move %d. %s?", ask, first+1, t.Spoken(g, answers)), fmt.Sprintf("%s. %s?", ask, t.Spoken(g, answers)))
	switch len(gone) {
	case 1:
		v.Beside = fmt.Sprintf("Move %d, %s, would go.", first+1, gone[0].Text())
	case 2:
		v.Beside = fmt.Sprintf("Moves %d and %d, %s and %s, would go.", first+1, first+2, gone[0].Text(), gone[1].Text())
	default:
		v.Beside = fmt.Sprintf("Moves %d to %d would go.", first+1, len(moves))
	}
	v.answers("Agree", "Decline")
	v.tags(answers, "to answer")
	if t.canTakeBack() {
		v.Tools = append(v.Tools, gamedesk.TakeBack)
	}
}

// fault fills in that the computer cannot do what it has to.
func (t *Desk) fault(v *Table) {
	v.Tools = []gamedesk.Act{gamedesk.GoHome, gamedesk.Resign}
	v.Said, v.Live = "The computer gave no answer.", false
	v.Key = "The game is saved. A guest can take over from the computer."
	if t.opponent {
		v.button("Try again", gamedesk.TryAgain, true)
	} else {
		v.Said = "There is no computer to play against here."
	}
	v.button("Play on as two people", AsTwo, !t.opponent)
}

// trying fills in the branch.
func (t *Desk) trying(v *Table) {
	g, of := t.game(), t.here()
	v.informs("nothing here counts")
	v.Title, v.Said = "Trying", fmt.Sprintf("Trying: the game itself stays at move %d.", len(g.Moves())+1)
	v.Shown = Shown{Board: of.Board(), Turn: of.Turn(), Seen: t.seen, Part: t.part}
	// a stone tried and taken again has no number
	for i, p := range t.tried {
		if v.Tried = append(v.Tried, p); of.Board().At(p) == goban.None || slices.Contains(t.tried[i+1:], p) {
			v.Tried[i] = goban.Point{Column: gamedesk.None, Row: gamedesk.None}
		}
	}
	v.Live, v.Exact = true, t.atOnce()
	v.tags(seat(of.Turn()), "to move")
	v.Tools = []gamedesk.Act{gamedesk.GoHome}
	if len(t.tried) > 0 {
		v.Tools, v.Key = append(v.Tools, gamedesk.TakeBack), numbers
	}
	switch {
	case t.refused != nil:
		t.refuses(v)
		v.Buttons = nil
	case t.seen != nil:
		t.looking(v, of)
		return
	}
	if len(t.tried) > 0 {
		v.button("Play "+t.tried[0].Name()+" in the game", gamedesk.PlayTried, true)
	}
	v.button("Back to the game", gamedesk.LeaveTrying, len(t.tried) == 0)
}
