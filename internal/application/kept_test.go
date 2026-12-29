package application_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"

	. "inkgo/internal/application"
	"inkgo/internal/application/sample"
	"inkgo/internal/domain/area"
	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// FR-006 to FR-008.
func TestWhatIsKept(t *testing.T) {
	t.Parallel()
	k := begun(middle(7))
	n := k.Write()
	_ = n.Saving()()
	if len(k.Books.Of) != 1 {
		t.Error("the notes are not kept")
	}
	n.Take(notebook.Tools{Tool: notebook.Rubs})
	if k.State.State.Tools == nil {
		t.Error("the tools in hand are not remembered")
	}
	k.State.Err = errDisk
	k.Restart()
	if k.Page() != gamedesk.Front || k.Note() == "" {
		t.Error("nothing says that the state could not be read")
	}
	k.State.Err = nil
	k.State.State = State{State: gamedesk.State{Page: gamedesk.Replay, Game: 44, Look: 9, List: -4}, Otherwise: []goban.Size{5, 9}, Setup: Setup{Rated: true}}
	k.Restart()
	if v := k.Setup(); k.Page() != gamedesk.Front || k.Look() != Wood || on(v.Sizes) != "9 x 9" || on(v.Taps) != "Two taps" || on(v.Kinds) != "Casual" {
		t.Error("a state of nonsense is taken as it is")
	}
	good := k.State.State.Setup
	for i, bad := range []func(*Setup){
		func(s *Setup) { s.Clock = gameclock.Setting{Kind: gameclock.Move, Base: time.Minute} },
		func(s *Setup) { s.Clock = gameclock.Setting{Kind: gameclock.Total, Base: 7} },
		func(s *Setup) {
			s.Clock = gameclock.Setting{Kind: gameclock.Total, Base: time.Minute, Extra: time.Second}
		},
		func(s *Setup) {
			s.Clock = gameclock.Setting{Kind: gameclock.Periods, Base: time.Minute, Extra: 30 * time.Second, Count: 77}
		},
		func(s *Setup) { s.Seats[0].Level = 9 },
		func(s *Setup) { s.Set.Handicap = 1 },
	} {
		k.State.State.Setup = good
		k.State.State.Setup.Lot = true
		bad(&k.State.State.Setup)
		if k.Restart(); on(k.Setup().Colours) != "As set above" {
			t.Errorf("setup %d is taken as it is", i)
		}
	}
}

// FR-003 and FR-006: killed after each of its moves a game opens with that move made.
func TestKilledAfterEveryMove(t *testing.T) {
	t.Parallel()
	k := begun("")
	for i, move := range strings.Fields(whole) {
		k.Plays(move)
		k.Restart()
		if len(k.Last().Moves) != i+1 || k.Page() != gamedesk.Play {
			t.Fatalf("after move %d it opens at page %v with %d", i+1, k.Page(), len(k.Last().Moves))
		}
	}
}

func kept(words string, end *played.End) Game {
	g := Game{Start: played.Start[Set]{Set: Set{Setup: game.First, Rules: 1}, Seats: []played.Seat{{Player: 1}, {Player: 2}}}, End: end}
	if words != "" {
		for _, text := range strings.Split(words, ",") {
			g.Moves = append(g.Moves, played.Move{Text: text})
		}
	}
	return g
}

// FR-007: a game that the rules could not have come to is refused, each for a reason of its own.
func TestGamesTheRulesDoNotKnow(t *testing.T) {
	t.Parallel()
	agreed := "pass,pass,Black agrees,White agrees"
	loses, late := &played.End{Winner: 1, Reason: played.Resigned}, &played.End{Winner: 0, Reason: played.TimeUp}
	white := &played.End{Winner: 1, How: "White by 7.5"}
	for _, good := range []Game{
		kept("", nil), kept("E5,pass,D4", nil), kept("E5", loses), kept("E5", late), kept("E5", &played.End{Winner: played.Nobody, Reason: played.Agreed, Void: true}),
		kept(agreed, white), kept("pass,pass,play on,pass,pass", white), kept("pass,pass,dead", nil),
	} {
		if err := Check(good); err != nil {
			t.Errorf("%v is refused: %v", good.Texts(), err)
		}
	}
	odd := func(of func(*Game)) Game {
		g := kept("", nil)
		of(&g)
		return g
	}
	for i, bad := range []Game{
		kept("E5,E5", nil), kept("e5", nil), kept("I5", nil), kept("E5,,D4", nil), kept("pass,pass,dead C2", nil),
		kept("E5,pass,pass,dead E5 E5", nil), kept(agreed, nil), kept(agreed, loses), kept(agreed, &played.End{Winner: 1, How: "White by 7"}), kept(agreed+",E5", white),
		kept("E5", white), kept("E5", &played.End{Winner: played.Nobody}), kept("E5", &played.End{Winner: 1, Reason: played.Agreed}),
		kept("E5", &played.End{Winner: played.Nobody, Reason: played.Resigned}),
		odd(func(g *Game) { g.Seats[0].Level = 4 }), odd(func(g *Game) { g.Seats[0].Level = -1 }), odd(func(g *Game) { g.Set.Size = 5 }),
		odd(func(g *Game) { g.Seats = g.Seats[:1] }), odd(func(g *Game) { g.Starter = 1 }), odd(func(g *Game) { g.Set.Rules = 2 }),
		odd(func(g *Game) { g.Set.Komi, g.Rated = 7*area.Point, true }),
		odd(func(g *Game) { g.Seats[0].Who, g.Seats[1].Who = played.Machine, played.Machine }),
	} {
		if Check(bad) == nil {
			t.Errorf("game %d is taken: %+v", i, bad)
		}
	}
}

// FR-106: every figure of the lessons is worked out by the rules.
func TestLessons(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.GoHow, 0)
	lesson := func(i int) LessonView {
		t.Helper()
		k.Do(gamedesk.Turn, i)
		v, at, of := k.Lesson()
		if at != i || of != 12 || v.Title == "" || v.Says == "" || v.Under == "" {
			t.Fatalf("lesson %d of %d is %d: %+v", i, of, at, v)
		}
		return v
	}
	for i := range 12 {
		lesson(i)
	}
	rings := func(v LessonView, from string) int {
		p, _ := goban.ReadPoint(from)
		_, free := v.Board.Joined(p)
		return len(free)
	}
	if v := lesson(1); len(v.Free) != 9 || !is(v.Under, fmt.Sprintf("share %d.", rings(v, "C3")), fmt.Sprintf("E5 has %d,", rings(v, "E5"))) {
		t.Errorf("liberties: %+v", v)
	}
	takes := func(v LessonView, side goban.Side) goban.Taken {
		_, off := v.Board.Put(side, v.Free[0])
		return off
	}
	if off := takes(lesson(2), goban.Black); names(off.Theirs) != "D5 E5" && names(off.Theirs) != "E5 D5" {
		t.Errorf("E4 takes %s", names(off.Theirs))
	}
	if v := lesson(3); name(v.Closed) != "E5" || name(v.Last) != "F5" {
		t.Errorf("closed is %s", name(v.Closed))
	}
	if off := takes(lesson(4), goban.Black); len(off.Own) != 2 {
		t.Errorf("A2 takes off %s", names(off.Own))
	}
	v := lesson(7)
	s := *v.Score
	if want := fmt.Sprintf("Black: %d stones and %d empty points, %s. White: %d and %d, %d.", s.Stones[0], s.Empty[0], s.Total(0), s.Stones[1], s.Empty[1], s.Stones[1]+s.Empty[1]); !is(v.Under, want) {
		t.Errorf("the count is %s", want)
	}
	_, lead := s.Lead()
	if want := fmt.Sprintf("%d + %s = %s. Black has %s and wins by %s.", s.Stones[1]+s.Empty[1], s.Komi, s.Total(1), s.Total(0), lead); !is(lesson(8).Under, want) {
		t.Errorf("with komi it is %s", want)
	}
	if v := lesson(9); v.Board.Count(goban.Black) != 4 || v.Board.Size() != 13 {
		t.Error("the handicap is another")
	}
	if v := lesson(10); v.Score.Neutral != 2 || !v.Neutral {
		t.Errorf("shared are %d", v.Score.Neutral)
	}
}

// The boards on the front page: one of each size, from a game the rules allow to its end.
func TestPictured(t *testing.T) {
	t.Parallel()
	for i, s := range Pictured() {
		if size := s.Board.Size(); size != goban.Sizes[i] || s.Board.Count(goban.White) == 0 || s.Last != nil {
			t.Errorf("board %d is of %d with last %v", i, size, s.Last)
		}
	}
}
