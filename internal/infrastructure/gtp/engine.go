package gtp

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"inkgo/internal/application"
	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// play is how a strength plays: at a level of GNU Go's own, by its own move or by one of its best so many.
type play struct{ level, best int }

// strengths are those of application.Strengths, the weakest first (FR-085). TESTING.md has how they were measured.
var strengths = []play{{level: 1, best: 10}, {level: 1, best: 3}, {level: 1, best: 2}, {level: 10}}

const (
	// least is what a program has for an answer however little time its clock has left: when that is up the game is
	// over and the program no longer asked.
	least = 10 * time.Second
	// hurried is the time for a move below which the quickest level plays: at the strongest one a move can take
	// nearly six seconds on the tablet.
	hurried = 6 * time.Second
)

var quick = play{level: 1}

// Engine is GNU Go as the app's opponent. It runs from the first question until Close.
type Engine struct {
	command func(more ...string) (*exec.Cmd, error)
	chance  func() uint64
	runs    *program
	level   int
}

var _ application.Engine = (*Engine)(nil)

// New is an engine that runs what command answers. chance has it play other games each time.
func New(command func(more ...string) (*exec.Cmd, error), chance func() uint64) *Engine {
	return &Engine{command: command, chance: chance}
}

// seeds are as many as GNU Go tells apart safely.
const seeds = 1 << 30

// options have GNU Go play by the rules of RULES.md: area counting, no board twice, one's own stones may be taken off.
func (e *Engine) options(level int) []string {
	return []string{
		"--mode", "gtp", "--chinese-rules", "--positional-superko", "--allow-suicide",
		"--seed", strconv.FormatUint(e.chance()%seeds, 10), "--level", strconv.Itoa(level),
	}
}

// Close ends the program, if it runs.
func (e *Engine) Close() {
	if e.runs != nil {
		e.runs.kill()
		e.runs = nil
	}
}

// asks has the program, started where it does not run at that level, answer in the game of a question. Whatever fails
// ends it, so that no answer to one question is ever taken for one to another.
func (e *Engine) asks(q application.Question, level int, halted func() bool, of func(ask func(string) (string, error)) error) (err error) {
	defer func() {
		if err != nil && !errors.Is(err, application.ErrNoView) {
			e.Close()
		}
	}()
	if e.runs != nil && e.level != level {
		e.Close()
	}
	if e.runs == nil {
		cmd, err := e.command(e.options(level)...)
		if err != nil {
			return err
		}
		if e.runs, err = start(cmd); err != nil {
			return err
		}
		e.level = level
	}
	w := waits{until: time.Now().Add(max(least, q.Within)), halted: halted}
	ask := func(words string) (string, error) { return e.runs.ask(w, words) }
	if err := lays(q, ask); err != nil {
		return err
	}
	return of(ask)
}

// lays plays the whole game through in the program, from an empty board, so that it knows every earlier board.
func lays(q application.Question, ask func(string) (string, error)) error {
	all := []string{"boardsize " + strconv.Itoa(int(q.Setup.Size)), "clear_board", "komi " + q.Setup.Komi.String()}
	if q.Setup.Handicap > 0 && !q.Setup.Free {
		all = append(all, "set_free_handicap"+names(q.Setup.Size.Handicap(q.Setup.Handicap)))
	}
	for _, m := range q.Moves {
		at := pass
		if m.Kind == game.Stone {
			at = m.At.Name()
		}
		all = append(all, "play "+colour(m.By)+" "+at)
	}
	for _, words := range all {
		if _, err := ask(words); err != nil {
			return err
		}
	}
	return nil
}

func names(of []goban.Point) string {
	var b strings.Builder
	for _, p := range of {
		b.WriteString(" " + p.Name())
	}
	return b.String()
}

func colour(s goban.Side) string { return strings.ToLower(s.Name()) }

// Words of an answer that are no point.
const pass, resign = "pass", "resign"

// Move is the program's move for the side to move.
func (e *Engine) Move(q application.Question, halted func() bool) (r application.Reply, err error) {
	if q.Level < 0 || q.Level >= len(strengths) {
		return r, fmt.Errorf("there is no strength %d", q.Level)
	}
	how := strengths[q.Level]
	if q.Within < hurried && how.best == 0 {
		how = quick
	}
	err = e.asks(q, how.level, halted, func(ask func(string) (string, error)) error {
		said, err := e.picks(q, how, ask)
		if err != nil {
			return err
		}
		switch word := strings.ToLower(said); word {
		case pass:
			r.Passes = true
		case resign:
			r.Resigns = true
		default:
			if r.At, err = goban.ReadPoint(said); err != nil {
				return errors.Join(ErrAnswer, err)
			}
		}
		return nil
	})
	return r, err
}

// picks is the move as the program names it.
func (e *Engine) picks(q application.Question, how play, ask func(string) (string, error)) (string, error) {
	side := colour(q.Turn)
	switch {
	case q.Clean:
		return ask("kgs-genmove_cleanup " + side)
	case how.best == 0:
		return ask("genmove " + side)
	}
	own, err := ask("reg_genmove " + side)
	if word := strings.ToLower(own); err != nil || word == pass || word == resign {
		return own, err
	}
	list, err := ask("top_moves_" + side)
	if err != nil {
		return "", err
	}
	best, err := weighed(list, how.best, q.Allows)
	if err != nil {
		return "", err
	}
	return drawn(best, own, float64(e.chance()%seeds)/seeds), nil
}

// weight is a move of the program's list with what it thinks it worth.
type weight struct {
	at    string
	worth float64
}

// weighed reads the program's list of its best moves: the first so many, without those the rules do not allow. The
// program lists moves that would bring back an earlier board.
func weighed(list string, many int, allows func(goban.Point) bool) (out []weight, err error) {
	words := strings.Fields(list)
	if len(words)%2 != 0 {
		return nil, fmt.Errorf("%w: its best moves", ErrAnswer)
	}
	for i := 0; i < min(len(words), 2*many); i += 2 {
		p, err := goban.ReadPoint(words[i])
		worth, bad := strconv.ParseFloat(words[i+1], 64)
		if err != nil || bad != nil {
			return nil, errors.Join(ErrAnswer, err, bad)
		}
		if worth > 0 && allows(p) {
			out = append(out, weight{p.Name(), worth})
		}
	}
	return out, nil
}

// drawn is one of the moves by chance, each as likely as its worth; own where there are none. at is from 0 up to 1.
func drawn(of []weight, own string, at float64) string {
	all := 0.0
	for _, w := range of {
		all += w.worth
	}
	at *= all
	for _, w := range of {
		if at -= w.worth; at < 0 {
			return w.at
		}
	}
	return own
}

// Dead are the stones the program takes for dead. Refusing to say counts as having no view.
func (e *Engine) Dead(q application.Question, halted func() bool) (dead []goban.Point, err error) {
	level := strengths[len(strengths)-1].level // how well it plays has nothing to do with how it counts
	err = e.asks(q, level, halted, func(ask func(string) (string, error)) error {
		list, err := ask("final_status_list dead")
		if errors.Is(err, ErrRefuses) {
			return application.ErrNoView
		}
		if err != nil {
			return err
		}
		for _, name := range strings.Fields(list) {
			p, err := goban.ReadPoint(name)
			if err != nil {
				return errors.Join(ErrAnswer, err)
			}
			dead = append(dead, p)
		}
		return nil
	})
	return dead, err
}
