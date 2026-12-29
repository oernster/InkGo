package gtp

import (
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"inkgo/internal/application"
	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

func never() bool { return false }

// asked is what is asked after moves in a game.
func asked(t *testing.T, s game.Setup, level int, moves string) application.Question {
	t.Helper()
	g, err := game.Replay(s, strings.Fields(moves))
	if err != nil {
		t.Fatal(err)
	}
	return application.Question{
		Setup: s, Moves: g.Moves(), Turn: g.Turn(), Level: level, Within: application.Patience,
		Allows: func(p goban.Point) bool { _, err := g.Look(p); return err == nil },
	}
}

const strongest = 3

func has(t *testing.T, heard []string, want ...string) {
	t.Helper()
	if !slices.Equal(heard, want) {
		t.Errorf("it heard\n%s\nand not\n%s", strings.Join(heard, "\n"), strings.Join(want, "\n"))
	}
}

const started = ready + " --mode gtp --chinese-rules --positional-superko --allow-suicide --seed "

// FR-082: the rules at the start, then the whole game move by move, each time.
func TestTheWholeGameIsTold(t *testing.T) {
	t.Parallel()
	e, heard := standIn(t, "= G7", "= pass", "=2 RESIGN")
	r, err := e.Move(asked(t, game.First, strongest, "E5 C3 pass"), never)
	if err != nil || r.At.Name() != "G7" || r.Passes || r.Resigns {
		t.Errorf("%+v, %v", r, err)
	}
	lots := game.Setup{Size: goban.Largest, Handicap: 2, Komi: game.HandicapKomi}
	if r, err := e.Move(asked(t, lots, strongest, "D16"), never); err != nil || !r.Passes {
		t.Errorf("%+v, %v", r, err)
	}
	free := game.Setup{Size: goban.Sizes[1], Handicap: 2, Free: true}
	q := asked(t, free, strongest, "G7")
	q.Clean = true
	if _, err := e.Move(q, never); !errors.Is(err, ErrAnswer) {
		t.Errorf("a number before the answer is not the protocol's: %v", err)
	}
	has(t, heard(), started+"0 --level 10",
		"boardsize 9", "clear_board", "komi 7.5", "play black E5", "play white C3", "play black pass", "genmove white",
		"boardsize 19", "clear_board", "komi 0.5", "set_free_handicap D4 Q16", "play white D16", "genmove black",
		"boardsize 13", "clear_board", "komi 0", "play black G7", "kgs-genmove_cleanup black")
}

// FR-088.
func TestPassAndResign(t *testing.T) {
	t.Parallel()
	for said, want := range map[string]application.Reply{
		"= PASS": {Passes: true}, "=pass": {Passes: true}, "= resign": {Resigns: true}, "= Resign": {Resigns: true},
	} {
		for _, level := range []int{0, strongest} {
			e, _ := standIn(t, said)
			if r, err := e.Move(asked(t, game.First, level, ""), never); err != nil || r != want {
				t.Errorf("%q at %d: %+v, %v", said, level, r, err)
			}
		}
	}
}

// FR-085: the weaker strengths draw one of the best few by its worth, among those that are legal.
func TestOneOfTheBest(t *testing.T) {
	t.Parallel()
	const list = "= C3 3.00  E5 9.00  D4 1.00  G7 1.00 "
	e, heard := standIn(t, "= C3", list)
	r, err := e.Move(asked(t, game.First, 1, "E5"), never) // E5 is taken, which leaves C3 and D4
	if err != nil || r.At.Name() != "C3" {
		t.Errorf("%+v, %v", r, err)
	}
	if all := heard(); !slices.Equal(all[len(all)-2:], []string{"reg_genmove white", "top_moves_white"}) || all[0] != started+"0 --level 1" {
		t.Errorf("it heard %v", all)
	}
	any := func(goban.Point) bool { return true }
	best, err := weighed(list[2:], 2, any)
	if err != nil || len(best) != 2 {
		t.Fatalf("%v, %v", best, err)
	}
	for at, want := range map[float64]string{0: "C3", 0.24: "C3", 0.26: "E5", 0.99: "E5", 1: "A1"} {
		if got := drawn(best, "A1", at); got != want {
			t.Errorf("at %v it is %s, not %s", at, got, want)
		}
	}
	if got := drawn(nil, "A1", 0.5); got != "A1" {
		t.Errorf("with none it is %s", got)
	}
	if best, err := weighed("A1 0.00 B1 -2", 2, any); err != nil || len(best) != 0 {
		t.Errorf("worthless ones: %v, %v", best, err)
	}
	for _, bad := range []string{"C3", "C3 much", "Z9 1.00", "C3 1.00 D4"} {
		if _, err := weighed(bad, 2, any); !errors.Is(err, ErrAnswer) {
			t.Errorf("%q is read: %v", bad, err)
		}
	}
	for _, says := range [][]string{{"= C3", "= Z9 1"}, {"= C3", "? no"}, {"? no"}} {
		e, _ := standIn(t, says...)
		if r, err := e.Move(asked(t, game.First, 0, ""), never); err == nil {
			t.Errorf("%v gives %+v", says, r)
		}
	}
}

// Each strength there is has its way to play; an unknown one is refused before any program starts.
func TestTheStrengths(t *testing.T) {
	t.Parallel()
	if len(strengths) != len(application.Strengths) {
		t.Fatalf("%d are named and %d played", len(application.Strengths), len(strengths))
	}
	e := New(func(...string) (*exec.Cmd, error) { t.Error("started"); return nil, errors.New("no") }, func() uint64 { return 0 })
	for _, level := range []int{-1, len(strengths)} {
		if _, err := e.Move(application.Question{Level: level}, never); err == nil {
			t.Errorf("strength %d plays", level)
		}
	}
}

// FR-091: with little time left the strongest plays at the quickest level, in a program started for it.
func TestInAHurry(t *testing.T) {
	t.Parallel()
	e, heard := standIn(t, "= D4")
	q := asked(t, game.First, strongest, "")
	for _, within := range []time.Duration{hurried, time.Second} {
		q.Within = within
		if _, err := e.Move(q, never); err != nil {
			t.Fatal(err)
		}
	}
	rest := []string{"boardsize 9", "clear_board", "komi 7.5", "genmove black"}
	has(t, heard(), slices.Concat([]string{started + "0 --level 10"}, rest, []string{started + "1 --level 1"}, rest)...)
}

// FR-089 and FR-090.
func TestDeadStones(t *testing.T) {
	t.Parallel()
	e, heard := standIn(t, "= C2\nA9 B9", "=", "? unknown command", "= Z9")
	q := asked(t, game.First, 0, "E5")
	dead, err := e.Dead(q, never)
	if err != nil || len(dead) != 3 || dead[0].Name() != "C2" || dead[2].Name() != "B9" {
		t.Errorf("%v, %v", dead, err)
	}
	if dead, err := e.Dead(q, never); err != nil || len(dead) != 0 {
		t.Errorf("none: %v, %v", dead, err)
	}
	if _, err := e.Dead(q, never); !errors.Is(err, application.ErrNoView) || e.runs == nil {
		t.Errorf("no view: %v", err)
	}
	if _, err := e.Dead(q, never); !errors.Is(err, ErrAnswer) || e.runs != nil {
		t.Errorf("no point: %v", err)
	}
	if all := heard(); all[len(all)-1] != "final_status_list dead" {
		t.Errorf("it heard %v", all)
	}
}

// FR-083 and NFR-ENGINE-004: a program that fails is ended and one started afresh hears the whole game again.
func TestAProgramThatFails(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		says string
		want error
	}{
		"ends":                   {stops, ErrEnded},
		"writes without end":     {endless, ErrAnswer},
		"writes a line too long": {long, ErrAnswer},
		"speaks otherwise":       {"D4", ErrAnswer},
		"refuses":                {"? cannot", ErrRefuses},
		"names no point":         {"= Z99", ErrAnswer},
		"names nothing":          {"=", ErrAnswer},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e, heard := standIn(t, c.says)
			q := asked(t, game.First, strongest, "E5")
			for range 2 {
				if r, err := e.Move(q, never); !errors.Is(err, c.want) {
					t.Errorf("%+v, %v", r, err)
				}
				if e.runs != nil {
					t.Error("it still runs")
				}
			}
			runs := 0
			for _, words := range heard() {
				if strings.HasPrefix(words, ready) {
					runs++
				}
			}
			if runs != 2 {
				t.Errorf("it was started %d times", runs)
			}
		})
	}
	e := New(func(...string) (*exec.Cmd, error) { return exec.Command("no-such-program-here"), nil }, func() uint64 { return 0 })
	if _, err := e.Move(asked(t, game.First, 0, ""), never); err == nil {
		t.Error("a program that is not there answers")
	}
	missing := errors.New("nothing built in")
	e = New(func(...string) (*exec.Cmd, error) { return nil, missing }, func() uint64 { return 0 })
	if _, err := e.Dead(asked(t, game.First, 0, ""), never); !errors.Is(err, missing) {
		t.Errorf("without a program: %v", err)
	}
}

// NFR-ENGINE-002: one that says nothing is given up in time, at once where its answer is not wanted any more.
func TestAProgramThatSaysNothing(t *testing.T) {
	t.Parallel()
	e, _ := standIn(t, silent)
	begun := time.Now()
	wanted := func() bool { return time.Since(begun) > 3*look }
	if _, err := e.Move(asked(t, game.First, strongest, "E5"), wanted); !errors.Is(err, ErrHalted) || e.runs != nil {
		t.Errorf("no longer wanted: %v", err)
	}
	cmd, err := e.command()
	if err != nil {
		t.Fatal(err)
	}
	p, err := start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	defer p.kill()
	if _, err := p.ask(waits{time.Now().Add(2 * look), never}, "genmove black"); !errors.Is(err, ErrLate) {
		t.Errorf("too late: %v", err)
	}
}
