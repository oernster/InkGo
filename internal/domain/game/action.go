package game

import (
	"errors"
	"fmt"
	"strings"

	"inkgo/internal/domain/goban"
)

// Kind is what someone does.
type Kind int

const (
	Stone  Kind = iota // puts a stone on a point
	Pass               // gives up the turn
	Mark               // says which stones are dead, in place of what was said before
	Agree              // agrees with the marking there is
	PlayOn             // does not agree: the game goes on
)

// Action is one thing done in a game. They are made by the functions below, since a side has to be said.
type Action struct {
	Kind Kind
	// By is who does it. None stands for whoever is to move, which is enough for a stone and a pass; who agrees has
	// to be named. The rest is nobody's in particular.
	By goban.Side
	// At is where a stone goes, Dead a point of each string that a marking calls dead.
	At   goban.Point
	Dead []goban.Point
}

// At is a stone put on a point.
func At(by goban.Side, p goban.Point) Action { return Action{Kind: Stone, By: by, At: p} }

// By is a pass or an agreement of a side.
func By(by goban.Side, k Kind) Action { return Action{Kind: k, By: by} }

// Marked is a marking: every string that holds one of the points is dead, no other is.
func Marked(points ...goban.Point) Action { return Action{Kind: Mark, By: goban.None, Dead: points} }

// GoOn is playing on.
var GoOn = Action{Kind: PlayOn, By: goban.None}

// ErrText says that a text is no action.
var ErrText = errors.New("that is no action of the game")

// the words of the actions; a colour's name goes before that of a side
const (
	passes  = "pass"
	dead    = "dead"
	playsOn = "play on"
	agrees  = " agrees"
)

// Text is an action as it is kept: "E5", "pass", "dead C2 H7" ("dead" alone where nothing is), "Black agrees",
// "play on". Who put a stone or passed follows from the game, so it is not said.
func (a Action) Text() string {
	switch a.Kind {
	case Stone:
		return a.At.Name()
	case Pass:
		return passes
	case Mark:
		words := []string{dead}
		for _, p := range a.Dead {
			words = append(words, p.Name())
		}
		return strings.Join(words, " ")
	case Agree:
		return a.By.Name() + agrees
	}
	return playsOn
}

// Read is the action of a text, written exactly as Text writes it. Whether the rules allow it is for Play to say.
func Read(text string) (Action, error) {
	a, err := read(text)
	if err != nil || a.Text() != text {
		return Action{}, fmt.Errorf("%w: %.40q", ErrText, text)
	}
	return a, nil
}

func read(text string) (Action, error) {
	switch text {
	case passes:
		return By(goban.None, Pass), nil
	case playsOn:
		return GoOn, nil
	}
	for _, s := range goban.Sides {
		if text == s.Name()+agrees {
			return By(s, Agree), nil
		}
	}
	if names, ok := strings.CutPrefix(text, dead); ok {
		a, all := Marked(), strings.Fields(names)
		if len(all) > goban.Largest.Points() {
			return a, ErrText
		}
		for _, name := range all {
			p, err := goban.ReadPoint(name)
			if err != nil {
				return Action{}, err
			}
			a.Dead = append(a.Dead, p)
		}
		return a, nil
	}
	p, err := goban.ReadPoint(text)
	return At(goban.None, p), err
}
