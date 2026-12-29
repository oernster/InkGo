package engine

import (
	"flag"
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"

	"inkgo/internal/application"
	"inkgo/internal/domain/area"
	"inkgo/internal/domain/goban"
	"inkgo/internal/infrastructure/gtp"
)

// Games of each strength against the one below it, by the place of the board among the sizes; none unless asked.
var (
	games = flag.Int("games", 0, "how many games of each strength against the one below")
	board = flag.Int("board", 0, "on which board: 0, 1 or 2")
)

// result is what came of one game.
type result struct {
	winner goban.Side // None for one that did not end
	moves  int
	slow   [2]time.Duration // the longest move of each side
	all    [2]time.Duration
	gaveUp bool
}

// contest plays one game to its end, each side at a strength of its own. The strongest names the dead stones, whoever
// played; the app's own rules count.
func contest(t *testing.T, at string, s goban.Size, levels [2]int) (out result) {
	sides := [2]*gtp.Engine{opponent(t, at), opponent(t, at)}
	defer sides[0].Close()
	defer sides[1].Close()
	const longest = 4 // times as many moves as there are points
	g := begins(t, s)
	for len(g.Moves()) < longest*s.Points() {
		turn := g.Turn()
		began := time.Now()
		r, err := sides[turn].Move(asked(g, levels[turn], false), never)
		if err != nil {
			t.Error(err)
			return out
		}
		took := time.Since(began)
		out.all[turn] += took
		out.slow[turn] = max(out.slow[turn], took)
		if r.Resigns {
			out.winner, out.gaveUp = turn.Other(), true
			return out
		}
		g = played(t, g, r)
		out.moves++
		if g.Counting() {
			dead, err := sides[0].Dead(asked(g, len(application.Strengths)-1, false), never)
			if err != nil {
				t.Error(err)
				return out
			}
			out.winner, _ = area.Count(g.Board(), dead, g.Setup.Komi).Lead()
			return out
		}
	}
	return out
}

// FR-085: each strength wins at least 60 of 100 games against the one below it, colours in turn, komi 7.5.
func TestStrengths(t *testing.T) {
	at := named(t)
	if *games == 0 {
		t.Skip("-games says how many")
	}
	s := goban.Sizes[*board]
	for level := 1; level < len(application.Strengths); level++ {
		t.Run(fmt.Sprintf("%d against %d", level+1, level), func(t *testing.T) {
			var (
				wait       sync.WaitGroup
				lock       sync.Mutex
				won, lost  int
				open, gave int
				slow, all  [2]time.Duration // of the weaker, then of the stronger
				moves      int
			)
			free := make(chan struct{}, max(1, runtime.NumCPU()-2))
			for n := range *games {
				wait.Go(func() {
					free <- struct{}{}
					defer func() { <-free }()
					black := n % 2 // whether the stronger has Black
					levels := [2]int{level - (1 - black), level - black}
					r := contest(t, at, s, levels)
					lock.Lock()
					defer lock.Unlock()
					for side, l := range levels {
						slow[l-level+1] = max(slow[l-level+1], r.slow[side])
						all[l-level+1] += r.all[side]
					}
					moves += r.moves
					switch {
					case r.winner == goban.None:
						open++
					case levels[r.winner] == level:
						won++
					default:
						lost++
					}
					if r.gaveUp {
						gave++
					}
				})
			}
			wait.Wait()
			t.Logf("%s: strength %d won %d, lost %d, %d did not end, %d ended by giving up; %d moves", s.Name(), level+1, won, lost, open, gave, moves)
			t.Logf("a move: strength %d at most %v, %v on average; strength %d at most %v, %v on average",
				level, slow[0], all[0]*2/time.Duration(moves), level+1, slow[1], all[1]*2/time.Duration(moves))
			const least = 0.6
			if float64(won) < least*float64(*games) {
				t.Errorf("strength %d won %d of %d", level+1, won, *games)
			}
		})
	}
}
