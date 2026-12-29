package application_test

import (
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	kit "remarkablepro-common/application/gamedesk/sample"

	. "inkgo/internal/application"
	"inkgo/internal/application/sample"
	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// against is a game of Player 1 with the computer in a seat, played so far.
func against(seat int, moves string, of ...kit.Tap) *sample.Kit {
	k := sample.Against()
	k.Chooses(append([]kit.Tap{tap(gamedesk.SeatMachine, seat)}, of...)...)
	k.Plays(moves)
	return k
}

// FR-080, FR-082, FR-085 and FR-086.
func TestTheComputerMoves(t *testing.T) {
	t.Parallel()
	k := against(1, "E5", tap(gamedesk.SeatLevel, len(Strengths)+2), tap(SetSize, 0))
	v := k.Table()
	if v.Said != "The computer is thinking." || v.Live || v.Plates[1].Under != "strength 3" || !tools(k, gamedesk.GoHome, gamedesk.TakeBack, gamedesk.Resign) {
		t.Errorf("while it thinks: %+v", v)
	}
	k.Taps("A1") // not a person's turn (FR-028)
	k.Engine.Says = []string{"C3"}
	if err := k.Thinks(); err != nil {
		t.Fatal(err)
	}
	has(t, k, "E5, C3")
	q := k.Engine.Asked[0]
	if point := func(name string) goban.Point { p, _ := goban.ReadPoint(name); return p }; !q.Allows(point("D4")) || q.Allows(point("E5")) {
		t.Error("it is told that another stone may go on E5, else none on D4")
	}
	if q.Setup != game.First || len(q.Moves) != 1 || q.Turn != goban.White || q.Level != 2 || q.Within != Patience || q.Clean {
		t.Errorf("it was asked %+v", q)
	}
	if _, thinks := k.Job(); thinks {
		t.Error("it thinks in a person's turn")
	}
	acts, _ := k.Extras()
	for _, a := range acts {
		if a == LeaveOff {
			t.Error("the computer is asked to leave a game")
		}
	}
	if !k.Opponent() {
		t.Error("there is no opponent")
	}
}

// FR-081 and FR-083.
func TestAnswersThatAreNoMoves(t *testing.T) {
	t.Parallel()
	for name, answers := range map[string][]string{
		"an occupied point": {"E5", "E5"},
		"no point":          {"Z99", "Z99"},
		"nothing":           nil,
	} {
		k := against(1, "E5")
		k.Engine.Says = answers
		if err := k.Thinks(); err == nil || len(k.Last().Moves) != 1 {
			t.Errorf("%s is played: %v", name, err)
		}
		v := k.Table()
		if v.Said != "The computer gave no answer." || labels(k) != "Try again/Play on as two people" || k.Engine.Closed == 0 || !tools(k, gamedesk.GoHome, gamedesk.Resign) {
			t.Errorf("%s: %+v", name, v)
		}
		if _, thinks := k.Job(); thinks {
			t.Error("it is asked again unasked")
		}
		if of := k.Engine.Asked; len(of) != 2 || of[0].Within != Patience || of[1].Within != 0 {
			t.Errorf("%s: the second time it is not to hurry", name)
		}
		k.Do(gamedesk.TryAgain, 0)
		k.Engine.Says = []string{"E5", "D4"} // started afresh it answers well
		if err := k.Thinks(); err != nil {
			t.Error(err)
		}
		has(t, k, "E5, D4")
	}
}

// FR-083: a guest takes over from the computer.
func TestPlayingOnAsTwo(t *testing.T) {
	t.Parallel()
	k := against(1, "E5")
	_ = k.Thinks()
	k.Games.Err = errDisk
	k.Do(AsTwo, 0)
	if k.Note() != gamedesk.NotMade {
		t.Error("what is not saved goes unsaid")
	}
	k.Games.Err = nil
	k.Do(AsTwo, 0)
	k.Taps("D4")
	has(t, k, "E5, D4")
	k.Do(AsTwo, 0) // already
	if k.Table().Plates[1].Name.Typed != "Guest" || len(k.Desk.Book.Games(nil)) != 1 {
		t.Errorf("%+v", k.Table().Plates[1])
	}
}

// FR-084.
func TestNoEngineNoComputer(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.GoNew, 0)
	for _, s := range k.Setup().Seats {
		if len(s.Who) != 3 || len(s.Acts) != 3 || on(s.Who) == "" {
			t.Errorf("there may sit %+v", s.Who)
		}
	}
	if k.Opponent() {
		t.Error("there is an opponent")
	}
	// a game that was begun with one
	k = against(1, "E5")
	k.Engine = nil
	k.Restart()
	if _, thinks := k.Job(); thinks || k.Table().Said != "There is no computer to play against here." || labels(k) != "Play on as two people" {
		t.Errorf("without it: %+v", k.Table())
	}
	k.Do(gamedesk.GoNew, 0)
	if on(k.Setup().Seats[1].Who) != "Player 2" {
		t.Error("the computer still has a seat")
	}
	k = against(0, "")
	k.Plays("pass pass")
	k.Engine = nil
	k.Restart()
	if labels(k) != "Play on as two people" {
		t.Errorf("while counting: %+v", k.Table())
	}
}

// FR-073 and FR-087.
func TestTakingBackAgainstTheComputer(t *testing.T) {
	t.Parallel()
	k := against(1, "E5 C3 F5")
	j, _ := k.Job()
	k.Do(gamedesk.TakeBack, 0)
	has(t, k, "E5, C3") // only the person's own while it thinks
	k.Took(j, Answer{Does: game.By(goban.None, game.Pass)}, nil)
	has(t, k, "E5, C3")
	k.Do(gamedesk.TakeBack, 0)
	if len(k.Last().Moves) != 0 || tools(k, gamedesk.GoHome, gamedesk.TakeBack) {
		t.Errorf("then %q", texts(k))
	}
	k = against(0, "E5")
	if !tools(k, gamedesk.GoHome, PassTurn, gamedesk.TryMove, gamedesk.Resign) {
		t.Errorf("with nothing of the person's: %v", k.Table().Tools)
	}
	k.Do(gamedesk.TakeBack, 0)
	has(t, k, "E5")
}

// FR-088.
func TestTheComputerPassesAndResigns(t *testing.T) {
	t.Parallel()
	k := against(1, "E5 pass")
	says(t, k, "White passed.")
	k.Plays("D5 resign")
	says(t, k, "Player 1 wins: Computer resigned.")
}

// FR-089 and FR-097.
func TestTheComputerMarksDeadStones(t *testing.T) {
	t.Parallel()
	k := against(0, whole)
	says(t, k, "The computer looks for dead stones.")
	if v := k.Table(); v.Live || len(v.Buttons) != 0 || v.Score != nil {
		t.Errorf("before it has: %+v", v)
	}
	k.Taps("C2")
	k.Do(PlayOn, 0)
	if j, thinks := k.Job(); !thinks || !j.Dead {
		t.Fatal("it is not asked")
	}
	k.Engine.Says = []string{"dead C2"}
	if err := k.Thinks(); err != nil {
		t.Fatal(err)
	}
	v := k.Table()
	if v.Said != "The computer marked C2 as dead: Black by 13.5." || v.Narrow.Said != "Black by 13.5. Agree, Player 2?" || labels(k) != "Agree/Play on" || v.Plates[1].Tag != "to agree" {
		t.Errorf("its proposal: %+v", v)
	}
	k.Taps("C2")
	if v := k.Table(); labels(k) != "Undo change/Play on" || !is(v.Said, "The computer agrees with its own marking alone.") || !is(v.Narrow.Said, "The computer disagrees.") {
		t.Errorf("changed: %+v", v)
	}
	k.Do(AgreeScore, 0) // not while it is changed
	if _, thinks := k.Job(); thinks {
		t.Error("it is asked again in the same counting")
	}
	k.Do(UndoMarks, 0)
	k.Do(AgreeScore, 0)
	says(t, k, "Computer wins: Black by 13.5.")
	k.Do(gamedesk.GoPlayers, 0)
	k.Do(gamedesk.OpenPlayer, 2)
	if v := k.Player(); len(v.Tables) != 2 || v.Tables[1].Rows[0].Name != "Strength 1" || v.Tables[1].Rows[0].Of[3] != 1 || v.Tables[0].Rows[0].Of[0] != 0 {
		t.Errorf("the player has %+v", v.Tables)
	}
}

func TestWhatTheComputerMarked(t *testing.T) {
	t.Parallel()
	for answer, want := range map[string]string{
		"dead": "marked nothing as", "dead C2 E5": "marked H1 and C2 as", "dead C2 J5 E5 G8": "marked 4 strings as",
	} {
		k := against(0, whole)
		k.Engine.Says = []string{answer}
		if err := k.Thinks(); err != nil {
			t.Error(err)
		}
		says(t, k, want)
	}
	k := against(0, whole)
	k.Engine.Says = []string{"dead A1", "dead Z1"} // no stone and no point
	if err := k.Thinks(); err == nil || labels(k) != "Try again/Play on as two people" {
		t.Errorf("%v with %s", err, labels(k))
	}
}

// FR-090.
func TestPlayingOnAgainstTheComputer(t *testing.T) {
	t.Parallel()
	k := against(0, whole)
	k.Engine.Says = []string{"dead C2"}
	_ = k.Thinks()
	k.Do(PlayOn, 0)
	k.Plays("pass")
	k.Engine.Says = []string{"C1"}
	_ = k.Thinks()
	if q := k.Engine.Asked[len(k.Engine.Asked)-1]; !q.Clean {
		t.Error("it is not asked to take what is dead")
	}
	k = against(0, whole)
	k.Engine.Says = []string{"none"}
	_ = k.Thinks()
	has(t, k, "play on")
}

// FR-091.
func TestTheComputersTime(t *testing.T) {
	t.Parallel()
	k := against(1, "E5", tap(SetClock, 1))
	if j, _ := k.Job(); j.Within != Patience {
		t.Errorf("it has %v", j.Within)
	}
	k = against(1, "E5", tap(SetClock, 1), tap(SetBase, 0), tap(SetBase, 0), tap(SetBase, 0))
	if j, _ := k.Job(); j.Within != 30*time.Second {
		t.Errorf("it has %v of 5 minutes", j.Within)
	}
	if k.Table().Plates[0].Clock != "5:00" {
		t.Error("the person's clock runs")
	}
}

// A search that was stopped is not begun anew; a game that cannot be is not asked about.
func TestThinkingThatIsStopped(t *testing.T) {
	t.Parallel()
	k := against(1, "E5")
	j, _ := k.Job()
	e := &sample.Engine{}
	if _, err := NewThinker(e).Think(j, func() bool { return true }); err == nil || len(e.Asked) != 1 {
		t.Errorf("asked %d times: %v", len(e.Asked), err)
	}
	k.Took(j, Answer{Resigns: true}, nil)
	says(t, k, "Computer resigned")
	if _, err := NewThinker(e).Think(Job{}, func() bool { return false }); err == nil || !strings.Contains(err.Error(), game.ErrSetup.Error()) {
		t.Errorf("no game at all: %v", err)
	}
}
