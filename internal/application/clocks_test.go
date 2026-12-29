package application_test

import (
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/gameclock"

	. "inkgo/internal/application"
	"inkgo/internal/application/sample"
)

// Which clock is which in their row.
const (
	fixed = iota + 1
	japanese
	canadian
	added
)

// FR-066.
func TestChoosingAClock(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(SetClock, fixed)
	if v := k.Setup().Clock; v.Base.Value != "20 min" || v.Count.Value != "" || v.Extra.Value != "" || on(v.Kinds) != "Fixed" {
		t.Errorf("a fixed time is %+v", v)
	}
	k.Do(SetClock, japanese)
	k.Do(SetCount, 0)
	k.Do(SetExtra, 0)
	k.Do(SetBase, 1)
	if v := k.Setup().Clock; v.Base.Value != "15 min" || v.Count != (gamedesk.Dial{Value: "4", Down: true, Up: true}) || v.Extra.Value != "20 s" || v.About == "" {
		t.Errorf("periods are %+v", v)
	}
	for range 9 {
		k.Do(SetCount, 1)
	}
	if v := k.Setup().Clock; v.Count != (gamedesk.Dial{Value: "10", Down: true}) {
		t.Errorf("the most periods: %+v", v.Count)
	}
	k.Restart()
	if v := k.Setup().Clock; v.Count.Value != "10" || v.Extra.Value != "20 s" {
		t.Errorf("kept as %+v", v)
	}
	k.Do(SetClock, canadian)
	if v := k.Setup().Clock; v.Count.Value != "10" || v.Extra.Value != "5 min" {
		t.Errorf("by stones: %+v", v)
	}
	k.Do(SetClock, added)
	k.Do(gamedesk.Start, 0)
	if g := k.Last(); g.Clock != (gameclock.Setting{Kind: gameclock.Increment, Base: 10 * time.Minute, Extra: 5 * time.Second}) {
		t.Errorf("the game has %+v", g.Clock)
	}
}

// FR-067 to FR-069 as a page shows them.
func TestWhatAClockShows(t *testing.T) {
	t.Parallel()
	k := begun("", tap(SetClock, japanese))
	if v := k.Table(); v.Key != "Overtime: 5 periods of 30 s; one used up is lost. Clocks lag by up to 10 s." || v.Said != "Player 1's clock is running." || v.Plates[0].Under != "took 0" ||
		!tools(k, gamedesk.GoHome, PassTurn, gamedesk.TryMove, gamedesk.Pause, gamedesk.Resign) || v.Info != "9 x 9, casual, komi 7.5, move 1" {
		t.Errorf("in the main time: %+v", v)
	}
	k.Clock.Pass(10*time.Minute + 75*time.Second)
	if p := k.Table().Plates[0]; p.Under != "3 periods" || p.Clock != "0:15" {
		t.Errorf("within the periods: %+v", p)
	}
	k = begun("", tap(SetClock, canadian))
	k.Clock.Pass(11 * time.Minute)
	if p := k.Table().Plates[0]; p.Under != "10 stones to play" || !is(k.Table().Key, "Overtime: 10 stones in 5 min each time.") {
		t.Errorf("within the first stretch: %+v", p)
	}
	k.Plays("E5 D4")
	if p := k.Table().Plates[0]; p.Under != "9 stones to play" {
		t.Errorf("after one stone: %+v", p)
	}
	k = begun("E5", tap(SetClock, added))
	if v := k.Table(); v.Plates[0].Clock != "10:05" || !is(v.Key, "Each move adds 5 s.", "Ring:") {
		t.Errorf("with time added: %+v", v)
	}
	if k = begun("", tap(SetClock, fixed)); k.Table().Key != "Clocks lag by up to 10 s." {
		t.Error(k.Table().Key)
	}
}

// FR-071, FR-072 and FR-079.
func TestPausedAndOver(t *testing.T) {
	t.Parallel()
	k := begun("E5", tap(SetClock, fixed))
	k.Clock.Pass(20 * time.Second)
	k.Do(gamedesk.Pause, 0)
	k.Clock.Pass(time.Hour)
	k.Taps("D4")
	if v := k.Table(); !v.Covered || v.Plates[1].Clock != "19:40" || v.Said != "The clocks are stopped. The board is covered." || len(k.Last().Moves) != 1 {
		t.Errorf("paused: %+v", v)
	}
	k.Do(gamedesk.Resume, 0)
	k.Restart()
	if v := k.Table(); !v.Covered || v.Beside != "The clocks stand as they were last saved." || v.Plates[1].Clock != "19:40" {
		t.Errorf("killed: %+v", v)
	}
	k.Do(gamedesk.Resume, 0)
	k.Passes(time.Minute)
	k.Do(gamedesk.Resign, 0)
	if k.Clocked() != 0 {
		t.Error("a clock runs while a question waits")
	}
	k.Do(gamedesk.No, 0)
	k.Passes(4 * time.Minute)
	k.Do(gamedesk.SetTurning, 0)
	k.Passes(4 * time.Minute)
	k.Do(gamedesk.SetTurning, 0)
	k.Passes(4 * time.Minute)
	k.Do(gamedesk.SetTurning, 0)
	k.Passes(4 * time.Minute)
	k.Do(gamedesk.SetTurning, 0)
	k.Passes(4 * time.Minute)
	says(t, k, "Player 1 wins: Player 2 ran out of time.")
}

// FR-076: no clock runs while moves are tried, whatever screen comes over the page. A pass is part of the turn.
func TestClocksWhileTryingAndAsking(t *testing.T) {
	t.Parallel()
	k := begun("E5", tap(SetClock, fixed))
	k.Do(gamedesk.TryMove, 0)
	k.Stands(true)
	k.Stands(false)
	if k.Clocked() != 0 {
		t.Error("a clock runs while a move is tried")
	}
	k.Clock.Pass(time.Hour)
	k.Do(gamedesk.LeaveTrying, 0)
	if k.Clocked() == 0 || k.Table().Plates[1].Clock != "20:00" {
		t.Errorf("then it shows %s", k.Table().Plates[1].Clock)
	}
	k.Do(gamedesk.TryMove, 0)
	k.Plays("D4")
	if k.Do(gamedesk.PlayTried, 0); k.Clocked() == 0 {
		t.Error("no clock runs after a tried move was kept")
	}
	k.Do(PassTurn, 0)
	if k.Clocked() == 0 {
		t.Error("the clock stands while a pass is thought over")
	}
	if k.Stands(true); k.Clocked() != 0 {
		t.Error("the clock runs under the menu")
	}
	if k.Stands(false); k.Clocked() == 0 {
		t.Error("the clock did not go on")
	}
	k.Do(gamedesk.GoHome, 0)
	k.Stands(true)
}
