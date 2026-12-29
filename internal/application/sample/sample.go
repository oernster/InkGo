// Package sample is the app on stores in memory with a clock moved by hand and an engine program that says what it is
// told to, for its pictures and its tests.
package sample

import (
	"errors"
	"slices"
	"strings"
	"sync/atomic"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/gamedesk/sample"

	"inkgo/internal/application"
	"inkgo/internal/domain/goban"
)

// Engine stands in for an engine program: Says are its answers one after another, a point, "pass", "resign", "dead"
// with the stones it takes for dead or "none" for no view of them. Without one left it fails.
type Engine struct {
	Says   []string
	Asked  []application.Question
	Closed int
}

// ErrSilent says that it has no answer left.
var ErrSilent = errors.New("the stand-in has nothing to say")

func (e *Engine) next(q application.Question) (string, error) {
	e.Asked = append(e.Asked, q)
	if len(e.Says) == 0 {
		return "", ErrSilent
	}
	word := e.Says[0]
	e.Says = e.Says[1:]
	return word, nil
}

// Move, Dead and Close are what the app asks of a program.
func (e *Engine) Move(q application.Question, _ func() bool) (r application.Reply, err error) {
	word, err := e.next(q)
	switch {
	case err != nil:
	case word == "resign":
		r.Resigns = true
	case word == "pass":
		r.Passes = true
	default:
		r.At, err = goban.ReadPoint(word)
	}
	return r, err
}

func (e *Engine) Dead(q application.Question, _ func() bool) (of []goban.Point, err error) {
	word, err := e.next(q)
	if err == nil && word == "none" {
		err = application.ErrNoView
	}
	if err != nil {
		return nil, err
	}
	return points(word)
}

func (e *Engine) Close() { e.Closed++ }

func points(words string) (of []goban.Point, err error) {
	for _, w := range strings.Fields(words)[1:] {
		p, err := goban.ReadPoint(w)
		if err != nil {
			return nil, err
		}
		of = append(of, p)
	}
	return of, nil
}

// Kit is a desk with all it stands on.
type Kit struct {
	*application.Desk
	*sample.Kit[application.Set, application.State]
	Engine *Engine // nil for an app without one
}

// New is a kit of an app started for the first time, with no computer to play against. Against is one with one.
func New() *Kit { return begun(nil) }

func Against(says ...string) *Kit { return begun(&Engine{Says: says}) }

func begun(e *Engine) *Kit {
	k := &Kit{Kit: sample.New[application.Set, application.State](), Engine: e}
	k.Restart()
	return k
}

// Restart is the app killed and started again.
func (k *Kit) Restart() {
	k.Desk = application.Open(k.Deps(), k.State, k.Engine != nil)
	k.On = k.Desk
}

// Taps taps a point close to it and Nears one farther off.
func (k *Kit) Taps(name string)  { k.Do(application.Point, k.at(name)) }
func (k *Kit) Nears(name string) { k.Do(application.Near, k.at(name)) }

func (k *Kit) at(name string) int {
	return slices.IndexFunc(k.Table().Board.Points(), func(p goban.Point) bool { return p.Name() == name })
}

// Plays makes moves given as words, however many taps each takes. What is the computer's to say is taken from there
// too.
func (k *Kit) Plays(words string) {
	for _, w := range strings.Fields(words) {
		if _, thinks := k.Job(); thinks {
			k.Engine.Says = []string{w}
			_ = k.Thinks()
			continue
		}
		if w == "pass" {
			k.Do(application.PassTurn, 0)
			k.Do(gamedesk.Yes, 0)
			continue
		}
		if k.Taps(w); k.Table().Seen != nil {
			k.Do(application.Place, 0)
		}
	}
}

// Thinks has the computer do what it has to do.
func (k *Kit) Thinks() error {
	j, _ := k.Job()
	a, err := application.NewThinker(k.Engine).Think(j, new(atomic.Bool).Load)
	k.Took(j, a, err)
	return err
}
