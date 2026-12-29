package application_test

import (
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"

	. "inkgo/internal/application"
	"inkgo/internal/application/sample"
	"inkgo/internal/domain/goban"
)

// P-9 as a game: the whole one with nobody on D7, which both then reach.
const open = "E5 E7 D6 F6 C7 D8 F4 F5 G4 G5 H4 H5 E6 G8 C8 D9 B8 F7 C6 J5 C9 C2 H3 J4 H2 J3 H1 J2 D4 J1 E4 pass C4 pass B4 pass A4 pass pass"

// sums are the lines of the score in full.
func sums(k *sample.Kit) string {
	var out []string
	for _, r := range k.Table().Sums.Rows {
		out = append(out, strings.Join(r[:], " "))
	}
	return strings.Join(out, ", ") + ", " + k.Table().Sums.Nobody
}

// FR-051, FR-052, FR-054 to FR-056, FR-059 and FR-092.
func TestTheScoreIsAgreed(t *testing.T) {
	t.Parallel()
	k := begun(whole)
	says(t, k, "White by 8.5. Agree, Player 2?")
	k.Taps("A1") // no stone is there
	k.Taps("C2")
	v := k.Table()
	if v.Said != "Black by 13.5. Agree, Player 2?" || names(v.Dead) != "C2" || v.Last != nil || !v.Live || !v.Counting || v.Info != "9 x 9, counting" || labels(k) != "Player 2 agrees/Play on" {
		t.Errorf("marked: %+v", v)
	}
	if got := sums(k); got != "Stones 19 15, Empty points 32 15, Komi 0 7.5, Together 51 37.5, 0" || v.Plates[1].More != "15 stones + 15 empty + 7.5 = 37.5" {
		t.Errorf("the sums are %s", got)
	}
	if !is(v.Beside, "Not agreed? Play on and take it, at no cost. For nobody: 0. Stones taken: not counted.") || !is(v.Sums.Note, "costs no points") || v.Score.Owner(v.Dead[0]) != goban.Black {
		t.Errorf("beside: %q, %v", v.Beside, v.Sums.Note)
	}
	k.Taps("C2")
	says(t, k, "White by 8.5")
	k.Taps("C2")
	k.Do(AgreeScore, 0)
	if v := k.Table(); v.Plates[0].Tag != "to agree" || v.Plates[1].Tag != "" || labels(k) != "Player 1 agrees/Play on" {
		t.Errorf("one agrees: %+v", v.Plates)
	}
	k.Taps("C2") // the first's word is taken back with it
	k.Taps("C2")
	if k.Table().Plates[1].Tag != "to agree" {
		t.Error("a word for another marking holds")
	}
	k.Do(AgreeScore, 0)
	k.Do(AgreeScore, 0)
	v = k.Table()
	if v.Said != "Player 1 wins: Black by 13.5." || v.Plates[0].Tag != "won" || at(t, k, "C2") != goban.None || v.Plates[0].Under != "took 0" || v.Plates[0].More == "" || v.Info != "9 x 9, casual, komi 7.5" {
		t.Errorf("over: %+v", v)
	}
	if e := k.Ends(); e != (played.End{Winner: 0, How: "Black by 13.5"}) || Check(k.Last()) != nil {
		t.Errorf("it ended as %+v", e)
	}
	if v.Key != "Squares: empty points of that colour. For nobody: 0. The game is kept under Games." || v.Narrow.Key != "Squares: whose point it is. Kept under Games." {
		t.Errorf("the key is %q, %q", v.Key, v.Narrow.Key)
	}
	k.Do(AgreeScore, 0)
	k.Do(UndoMarks, 0)
}

// FR-053.
func TestWhatGoesWithAStone(t *testing.T) {
	t.Parallel()
	k := begun("E1 A9 E2 A8 E3 C9 E4 J1 E5 pass E6 pass E7 pass E8 pass E9 pass pass")
	k.Do(WithBeside, 0) // nothing is marked yet
	if k.Table().Sums.More {
		t.Error("offered with nothing marked")
	}
	k.Taps("A9")
	if !k.Table().Sums.More {
		t.Error("not offered")
	}
	k.Do(WithBeside, 0)
	if got := names(k.Table().Dead); got != "A8 A9 C9" && got != "C9 A8 A9" && got != "A9 A8 C9" {
		t.Errorf("marked are %s", got)
	}
	if k.Table().Sums.More {
		t.Error("offered though it adds nothing")
	}
}

// FR-057 and FR-058.
func TestNotAgreed(t *testing.T) {
	t.Parallel()
	k := begun(whole)
	k.Taps("C2")
	k.Do(PlayOn, 0)
	v := k.Table()
	if v.Said != "White to move: play on, take what is dead." || v.Info != "9 x 9, casual, komi 7.5" || v.Narrow.Info != v.Info || v.Dead != nil ||
		v.Key != "Two more passes end the game as the board stands, nothing taken off: White by 8.5." || v.Narrow.Key != v.Key {
		t.Errorf("playing on: %+v", v)
	}
	k.Plays("pass")
	says(t, k, "White passed. Pass as well to end the game.")
	if !is(k.Table().Key, "One more pass ends the game as the board stands, nothing taken off: White by 8.5.") {
		t.Error(k.Table().Key)
	}
	k.Do(PassTurn, 0)
	says(t, k, "Pass? The game then ends: White by 8.5.")
	k.Do(gamedesk.Yes, 0)
	says(t, k, "Player 2 wins: White by 8.5.")
	if at(t, k, "C2") != goban.White {
		t.Error("a stone was taken off")
	}
}

// FR-060, FR-061 and FR-065.
func TestOpenPointsAndATie(t *testing.T) {
	t.Parallel()
	k := begun(open)
	k.Taps("C2")
	v := k.Table()
	if v.Sums.Nobody == "0" || !is(v.Beside, "Play on and take it, at no cost. ", "worth filling, unless in a seki.") || !is(v.Sums.Note, "worth filling, unless in a seki.") {
		t.Errorf("with a point open: %+v", v.Sums)
	}
	k = sample.New()
	for range 15 {
		k.Do(SetKomi, 0)
	}
	k.Do(gamedesk.Start, 0)
	k.Plays("pass pass")
	says(t, k, "A tie. Agree, Player 1?")
	k.Do(AgreeScore, 0)
	k.Do(AgreeScore, 0)
	says(t, k, "A tie: both have the same score.")
	if e := k.Ends(); e.Winner != played.Nobody || e.Void || e.How != "a tie" || Check(k.Last()) != nil {
		t.Errorf("it ended as %+v", e)
	}
	k.Do(gamedesk.GoGames, 0)
	if h := k.Desk.Games(8).Rows[0].How; len(h) != 1 || h[0].Typed != "A tie" {
		t.Errorf("listed as %+v", h)
	}
	if k.Shown(k.Last()).Board.Count(goban.None) != 81 {
		t.Error("drawn otherwise")
	}
}

// FR-066 with R-12: no clock runs while the score is agreed, however long a marking takes.
func TestNoClockRunsWhileCounting(t *testing.T) {
	t.Parallel()
	k := begun(whole, tap(SetClock, 4))
	was := []string{k.Table().Plates[0].Clock, k.Table().Plates[1].Clock}
	if k.Clocked() != 0 {
		t.Error("a clock runs")
	}
	k.Clock.Pass(time.Hour)
	k.Taps("C2")
	k.Do(AgreeScore, 0)
	if v := k.Table(); !v.Counting || v.Plates[0].Clock != was[0] || v.Plates[1].Clock != was[1] {
		t.Errorf("the clocks show %s and %s, not %v", v.Plates[0].Clock, v.Plates[1].Clock, was)
	}
	if k.Do(PlayOn, 0); k.Clocked() == 0 {
		t.Error("the clock does not go on")
	}
}

// FR-006: killed while the score is agreed.
func TestTheMarkingIsKept(t *testing.T) {
	t.Parallel()
	k := begun(whole)
	k.Taps("C2")
	k.Restart()
	if v := k.Table(); !v.Counting || names(v.Dead) != "C2" {
		t.Errorf("opened as %+v", v)
	}
}
