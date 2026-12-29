package application

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"remarkablepro-common/application/gamedesk"

	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// Strengths are what the computer plays at, from the weakest, with what is said under some of them (FR-085).
var Strengths = []string{"weakest", "", "", "strongest"}

// strength is what one is called; first of them all is 1.
func strength(level int) string { return fmt.Sprintf("strength %d", level+1) }

// Question is what an engine program is asked about: a game with every move of it, the strength it is to play at
// and how long it may take. Clean asks for a move that takes dead stones off the board rather than one that passes.
// Allows is what the rules say of a stone on a point: a program that picks among several moves leaves out the others.
type Question struct {
	Setup  game.Setup
	Moves  []game.Move
	Turn   goban.Side
	Level  int
	Within time.Duration
	Clean  bool
	Allows func(goban.Point) bool
}

// Reply is a move of an engine program: a point, a pass, else that it gives up.
type Reply struct {
	Resigns, Passes bool
	At              goban.Point
}

// Engine is a program that plays Go. It is started when it is first asked and never decides what is legal. One
// goroutine at a time uses it. An answer is waited for until halted says so.
type Engine interface {
	Move(q Question, halted func() bool) (Reply, error)
	// Dead are the stones the program takes for dead. ErrNoView says that it cannot tell.
	Dead(q Question, halted func() bool) ([]goban.Point, error)
	// Close ends the program, if it runs. It is started afresh when it is asked again.
	Close()
}

// ErrNoView is the answer of a program that gives no view of dead stones.
var ErrNoView = errors.New("the engine program gives no view of dead stones")

// Job is what the computer is to do: in which game, after how much of it, for which time of asking. Two that are
// equal ask for the same.
type Job struct {
	Game, Try, Level int
	// Dead asks which stones are dead, else it is a move that is asked for.
	Dead   bool
	Within time.Duration
	setup  game.Setup
	texts  string // one a line
}

// Answer is what came of one: Resigns, else what the computer does.
type Answer struct {
	Resigns bool
	Does    game.Action
}

// Time the computer has for a move, by its clock: a share of what is left, which leaves it time for the rest of the
// game. Without a clock it has Patience.
const (
	shareOfAll = 10
	Patience   = 60 * time.Second // NFR-ENGINE-002
)

// Job is what the computer has to do now; false for nothing.
func (t *Desk) Job() (Job, bool) {
	if !t.opponent || t.Sit == nil {
		return Job{}, false
	}
	g := t.Sit.Game()
	machine := gamedesk.Machine(g)
	if machine == gamedesk.None || t.Failed {
		return Job{}, false
	}
	of := t.game()
	j := Job{Game: g.ID, Try: t.Tries, Level: g.Seats[machine].Level, Dead: of.Counting(), Within: Patience, setup: of.Setup, texts: strings.Join(of.Texts(), "\n")}
	if j.Dead {
		going := t.S.Page == gamedesk.Play && t.Ask == gamedesk.Nothing && !g.Paused && !g.Over()
		return j, going && t.proposed() == 0
	}
	if g.Clock.Timed() {
		j.Within = min(Patience, g.Left[machine]/shareOfAll)
	}
	return j, t.Thinks()
}

// Took does what an answer says. One to a job that is no longer the one to do is dropped; one that failed is said,
// with the computer still to move.
func (t *Desk) Took(j Job, a Answer, err error) {
	if now, ok := t.Job(); !ok || now != j {
		return
	}
	t.Says = ""
	switch {
	case err != nil:
		t.Faulted(err)
		return
	case a.Resigns:
		t.Saves(func() error { return t.Sit.Resign(gamedesk.Machine(t.Sit.Game())) })
	case t.does(a.Does) && a.Does.Kind == game.Mark:
		t.does(game.By(goban.Sides[gamedesk.Machine(t.Sit.Game())], game.Agree))
	}
	t.Keep()
}

// stuck reports whether the computer has to do something and cannot: there is no engine program or it failed.
func (t *Desk) stuck() bool {
	if t.Failed {
		return true
	}
	g := t.Sit.Game()
	machine := gamedesk.Machine(g)
	return !t.opponent && machine != gamedesk.None && (t.game().Counting() && t.proposed() == 0 || !t.game().Counting() && t.Sit.Turn() == machine)
}

// Thinker has an engine program do what the computer has to do. The rules decide what it may (FR-081).
type Thinker struct{ engine Engine }

// NewThinker is one that asks a program.
func NewThinker(by Engine) *Thinker { return &Thinker{by} }

// errIllegal says that a program asked for what the rules do not allow.
var errIllegal = errors.New("the engine program answered with a move that is not legal")

// Think answers a job. A program that fails or answers what is not legal is started afresh once with the whole game
// (FR-083). It is then to move at its quickest: one that took too long would take too long again.
func (t *Thinker) Think(j Job, halted func() bool) (a Answer, err error) {
	var texts []string
	if j.texts != "" {
		texts = strings.Split(j.texts, "\n")
	}
	g, err := game.Replay(j.setup, texts)
	if err != nil {
		return a, err
	}
	const tries = 2
	for range tries {
		if a, err = t.asks(g, j, halted); err == nil || halted() {
			return a, err
		}
		t.engine.Close()
		if !j.Dead {
			j.Within = 0
		}
	}
	return a, err
}

// asks has the program answer once.
func (t *Thinker) asks(g game.Game, j Job, halted func() bool) (Answer, error) {
	q := Question{
		Setup: g.Setup, Moves: g.Moves(), Turn: g.Turn(), Level: j.Level, Within: j.Within,
		Clean: slices.Contains(g.Texts(), game.GoOn.Text()),
		Allows: func(p goban.Point) bool {
			_, err := g.Look(p)
			return err == nil
		},
	}
	var a Answer
	if j.Dead {
		dead, err := t.engine.Dead(q, halted)
		if errors.Is(err, ErrNoView) {
			return Answer{Does: game.GoOn}, nil // the stones are taken on the board instead (FR-090)
		}
		if err != nil {
			return a, err
		}
		a.Does = game.Marked(dead...)
	} else {
		r, err := t.engine.Move(q, halted)
		switch {
		case err != nil:
			return a, err
		case r.Resigns:
			return Answer{Resigns: true}, nil
		case r.Passes:
			a.Does = game.By(goban.None, game.Pass)
		default:
			a.Does = game.At(goban.None, r.At)
		}
	}
	if _, err := g.Play(a.Does); err != nil {
		return a, errors.Join(errIllegal, err)
	}
	return a, nil
}
