// Package engine holds GNU Go itself against the rules of the app and measures the strengths. It needs a GNU Go for
// this computer, which the command packengine makes, so it runs only where INKGO_GNUGO names one:
//
//	INKGO_GNUGO=/path/to/gnugo go test -count=1 -v -timeout 0 ./tests/engine
package engine

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"inkgo/internal/application"
	"inkgo/internal/domain/area"
	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
	"inkgo/internal/infrastructure/gtp"
)

// named is the program to look at; a test is left out where there is none.
func named(t *testing.T) string {
	t.Helper()
	at := os.Getenv("INKGO_GNUGO")
	if at == "" {
		t.Skip("INKGO_GNUGO names no program")
	}
	return at
}

func never() bool { return false }

// opponent is the program as the app uses it.
func opponent(t *testing.T, at string) *gtp.Engine {
	t.Helper()
	e := gtp.New(func(more ...string) (*exec.Cmd, error) { return exec.Command(at, more...), nil }, rand.Uint64)
	t.Cleanup(e.Close)
	return e
}

// talk is the program asked word by word.
type talk struct {
	t   *testing.T
	in  io.Writer
	out *bufio.Scanner
}

func talks(t *testing.T, at string, s goban.Size) talk {
	t.Helper()
	cmd := exec.Command(at, "--mode", "gtp", "--chinese-rules", "--positional-superko", "--allow-suicide")
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = in.Close()
		_ = cmd.Wait()
	})
	w := talk{t, in, bufio.NewScanner(out)}
	w.must(fmt.Sprintf("boardsize %d", s))
	w.must("clear_board")
	return w
}

// asks answers what it says and whether it did as it was told.
func (w talk) asks(words string) (string, bool) {
	w.t.Helper()
	if _, err := fmt.Fprintln(w.in, words); err != nil {
		w.t.Fatal(err)
	}
	var said []string
	for w.out.Scan() {
		if w.out.Text() == "" {
			all := strings.Join(said, " ")
			return strings.TrimSpace(all[1:]), strings.HasPrefix(all, "=")
		}
		said = append(said, w.out.Text())
	}
	w.t.Fatalf("no answer to %q", words)
	return "", false
}

func (w talk) must(words string) string {
	w.t.Helper()
	said, ok := w.asks(words)
	if !ok {
		w.t.Fatalf("%q is answered %q", words, said)
	}
	return said
}

// FR-082 on the positions of RULES.md: each move with whether the program plays it.
func TestThePositionsOfTheRules(t *testing.T) {
	at := named(t)
	for name, c := range map[string]struct{ sets, plays string }{
		// a move is a colour with a point; one that is to be refused has a line through it
		"P-1": {"bA1 bB2 wB1 wC2 wD1", "bC1 -wB1 wJ9 bA9 wB1"},
		"P-2": {"", "bD1 wA2 bC2 wJ9 bB1 wB2 bA1 wC1 -bB1"},
		"P-3": {"bA9 bC9 wD9 bB8 wC8 bB2 wC2 bG2 wH2 bA1 wB1 wD1 bF1 wG1 wJ1", "bC1 wB9 bH1 wB1 bC9 -wG1"},
		"P-4": {"wA3 wB3 wB2 wB1", "bA1 wJ9 bA2 -bA1"},
		"P-5": {"wA2 wB1", "-bA1"},
		"P-6": {"bA3 bB2 bC1 wA2 wB1", "bA1"},
		"P-7": {"bA3 bB3 bC2 bC1 wB2 wB1", "bA1 wA2 bA1"},
		// GNU Go 3.8 plays this last move, which RULES.md does not allow: looser has why.
		"P-4 after a pass": {"wA3 wB3 wB2 wB1", "bA1 wpass bA2"},
	} {
		w := talks(t, at, 9)
		play := func(m string) (string, bool) {
			return w.asks("play " + map[byte]string{'b': "black", 'w': "white"}[m[0]] + " " + m[1:])
		}
		for _, m := range strings.Fields(c.sets) {
			if said, ok := play(m); !ok {
				t.Fatalf("%s, setting up %s: %s", name, m, said)
			}
		}
		for _, m := range strings.Fields(c.plays) {
			m, refused := strings.CutPrefix(m, "-")
			if said, ok := play(m); ok == refused {
				t.Errorf("%s, %s: %v, %q", name, m, ok, said)
			}
		}
	}
}

// remembers is how many moves GNU Go 3.8 has room for. When it makes room for more it loses count of the board it
// looks for among the earlier ones.
const remembers = 500

// looser reports whether GNU Go 3.8 takes a point for open that is closed. It looks for an earlier board as if one's
// own stones stayed when they are taken off, so it misses one that such a move brings back; in a game of more than
// 500 moves it can miss any. The app never plays such a move for it, since its own rules decide.
func looser(g game.Game, p goban.Point) bool {
	_, err := g.Look(p)
	if back := (game.Repeat{}); !errors.As(err, &back) {
		return false
	}
	after, _ := g.Board().Put(g.Turn(), p)
	return after.At(p) == goban.None || len(g.Moves()) > remembers
}

// same holds that the program has the same board and the same open points as the app's own rules, save for those
// that looser has.
func same(t *testing.T, w talk, g game.Game, name string) {
	t.Helper()
	var open []string
	for _, a := range g.Legal() {
		if a.Kind == game.Stone {
			open = append(open, a.At.Name())
		}
	}
	stones := map[goban.Side][]string{}
	for _, p := range g.Board().Points() {
		stones[g.Board().At(p)] = append(stones[g.Board().At(p)], p.Name())
	}
	for words, want := range map[string][]string{
		"list_stones black": stones[goban.Black], "list_stones white": stones[goban.White],
		"all_legal " + strings.ToLower(g.Turn().Name()): open,
	} {
		got := strings.Fields(w.must(words))
		if strings.HasPrefix(words, "all_legal") {
			got = slices.DeleteFunc(got, func(name string) bool {
				p, err := goban.ReadPoint(name)
				return err == nil && looser(g, p)
			})

		}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Fatalf("%s, after %d moves, %s: %v, want %v\n%s", name, len(g.Moves()), words, got, want, g.Board())
		}
	}
}

// begins is a game with no handicap.
func begins(t *testing.T, s goban.Size) game.Game {
	t.Helper()
	g, err := game.New(game.Setup{Size: s, Komi: game.EvenKomi})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// told has the program play what was played in the app's own game.
func told(w talk, m game.Move) {
	at := "pass"
	if m.Kind == game.Stone {
		at = m.At.Name()
	}
	w.must("play " + strings.ToLower(m.By.Name()) + " " + at)
}

// FR-082: games by chance on each board, which bring back boards and take off their own stones as no good game does.
// Before each move the program is asked for its board and for every open point.
func TestGamesByChance(t *testing.T) {
	at := named(t)
	for i, s := range goban.Sizes {
		t.Run(s.Name(), func(t *testing.T) {
			t.Parallel()
			const games, times = 20, 3
			by := rand.New(rand.NewPCG(uint64(i), games))
			moves := 0
			for n := range games {
				g, w := begins(t, s), talks(t, at, s)
				for !g.Over() && len(g.Moves()) < times*s.Points() {
					same(t, w, g, fmt.Sprintf("game %d", n+1))
					var err error
					of := g.Legal()
					if g, err = g.Play(of[by.IntN(len(of))]); err != nil {
						t.Fatal(err)
					}
					told(w, g.Moves()[len(g.Moves())-1])
					if g.Counting() {
						g, _ = g.Play(game.GoOn)
					}
				}
				moves += len(g.Moves())
			}
			t.Logf("%d games, %d moves", games, moves)
		})
	}
}

// P-8: the program finds the dead stone and once play goes on takes it rather than pass.
func TestTheDeadStone(t *testing.T) {
	e := opponent(t, named(t))
	const moves = "E5 E7 D6 F6 C7 D7 F4 F5 G4 G5 H4 H5 E6 G8 C8 D8 B8 F7 C6 D9 C9 C2 H3 J4 H2 J3 H1 J2 D4 J1 E4 J5 C4 pass B4 pass A4 pass pass"
	g := begins(t, 9)
	for _, m := range strings.Fields(moves) {
		a, err := game.Read(m)
		if err == nil {
			g, err = g.Play(a)
		}
		if err != nil {
			t.Fatal(m, err)
		}
	}
	strongest := len(application.Strengths) - 1
	dead, err := e.Dead(asked(g, strongest, false), never)
	if s := area.Count(g.Board(), dead, g.Setup.Komi); err != nil || len(dead) != 1 || dead[0].Name() != "C2" || s.Text() != "Black by 13.5" {
		t.Errorf("dead are %v, %s, %v", dead, s.Text(), err)
	}
	g, err = g.Play(game.GoOn)
	if err != nil {
		t.Fatal(err)
	}
	for range 12 { // the stone has four liberties: as many moves of Black and as many of White, with some to spare
		r, err := e.Move(asked(g, strongest, true), never)
		if err != nil {
			t.Fatal(err)
		}
		if g = played(t, g, r); g.Board().At(dead[0]) == goban.None {
			return
		}
		if g.Counting() {
			break
		}
	}
	t.Errorf("the dead stone stays:\n%s", g.Board())
}

func asked(g game.Game, level int, clean bool) application.Question {
	return application.Question{
		Setup: g.Setup, Moves: g.Moves(), Turn: g.Turn(), Level: level, Within: application.Patience, Clean: clean,
		Allows: func(p goban.Point) bool {
			_, err := g.Look(p)
			return err == nil
		},
	}
}

// played is a game after the program's answer. One the rules do not allow fails the test: the two disagree.
func played(t *testing.T, g game.Game, r application.Reply) game.Game {
	t.Helper()
	a := game.At(goban.None, r.At)
	if r.Passes {
		a = game.By(goban.None, game.Pass)
	}
	next, err := g.Play(a)
	if err != nil {
		t.Fatalf("after %v the program plays %s: %v\n%s", g.Texts(), a.Text(), err, g.Board())
	}
	return next
}
