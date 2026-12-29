package game

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"inkgo/internal/domain/area"
	"inkgo/internal/domain/goban"
)

// counting is the game of the drawings as both have passed, on P-8.
func counting(t *testing.T) Game { return played(t, begun(t, First), middle) }

// tapped is the game after a marking is made by a tap.
func tapped(t *testing.T, g Game, by func(goban.Point) (Action, error), name string) Game {
	t.Helper()
	a, err := by(point(t, name))
	if err != nil {
		t.Fatal(err)
	}
	return done(t, g, a.Text())
}

func total(g Game) string {
	s := g.Score()
	return s.Total(goban.Black).String() + " to " + s.Total(goban.White).String()
}

// FR-050 and FR-051.
func TestPasses(t *testing.T) {
	t.Parallel()
	g := played(t, begun(t, First), "E5 pass J9 pass")
	if _, stone := g.Last(); stone || g.Counting() || g.Passes() != 1 || g.Board() != g.BoardAfter(3) {
		t.Error("a pass with a stone before it opens the counting")
	}
	if p, stone := played(t, g, "D4").Last(); !stone || p.Name() != "D4" {
		t.Error("the last stone is another")
	}
	if _, stone := begun(t, First).Last(); stone {
		t.Error("an empty board has a last stone")
	}
	g = played(t, g, "pass")
	if !g.Counting() || g.Over() || g.Legal() != nil {
		t.Error("two passes do not open the counting")
	}
	refuses(t, g, "A1", ErrCounting)
	if _, err := g.Play(By(goban.None, Pass)); err != ErrCounting {
		t.Errorf("a third pass while counting: %v", err)
	}
	for _, a := range []Action{Marked(), GoOn, By(goban.Black, Agree)} {
		if _, err := begun(t, First).Play(a); err != ErrNotCounting {
			t.Errorf("%s in the middle of a game: %v", a.Text(), err)
		}
	}
}

// FR-052 and FR-054.
func TestMarking(t *testing.T) {
	t.Parallel()
	g := counting(t)
	if got := total(g); got != "30 to 38.5" {
		t.Errorf("as it stands: %s", got)
	}
	marked := tapped(t, g, g.Toggle, "C2")
	if got := total(marked); got != "51 to 37.5" || marked.Score().Text() != "Black by 13.5" || marked.Board() != g.Board() || len(marked.Dead()) != 1 {
		t.Errorf("with C2 dead: %s", got)
	}
	wall := tapped(t, marked, marked.Toggle, "H1")
	if last := wall.Texts()[len(wall.Texts())-1]; last != "dead H1 C2" || len(wall.Dead()) != 20 {
		t.Errorf("with the wall of H1 too: %q, %d stones", last, len(wall.Dead()))
	}
	back := tapped(t, wall, wall.Toggle, "A4")
	if !slices.Equal(back.Dead(), marked.Dead()) {
		t.Error("a second tap on a string does not unmark it")
	}
	if clear := tapped(t, back, back.Toggle, "C2"); total(clear) != total(g) || clear.Dead() != nil {
		t.Error("a second tap leaves another score")
	}
	for _, by := range []func(goban.Point) (Action, error){g.Toggle, g.Beside} {
		for _, name := range []string{"A1", "T19"} {
			if _, err := by(point(t, name)); err != ErrNoStone {
				t.Errorf("%s is marked: %v", name, err)
			}
		}
	}
	// a program names every stone, in any order
	if a, err := g.Play(Marked(point(t, "J1"), point(t, "C2"), point(t, "J2"))); err != nil || a.Texts()[len(a.Texts())-1] != "dead J1 C2" {
		t.Errorf("a marking of all stones: %v, %v", a.Texts(), err)
	}
}

// FR-053: three stones apart in one white area go together; the one beyond the wall does not.
func TestMarkWhatIsBeside(t *testing.T) {
	t.Parallel()
	g := stands(t,
		"X . . . O . . . .",
		". . . . O . . . .",
		". . X . O . X . .",
		". . . . O . . . .",
		"O O O O O . . . .",
		". . . . O . . . .",
		". . X . O . . . .",
		"X . . . O . . . .",
		". . . . O . . . .")
	g = played(t, g, "pass pass")
	if a, err := g.Beside(point(t, "C7")); err != nil || a.Text() != "dead C7 A9" {
		t.Errorf("beside C7: %s, %v", a.Text(), err)
	}
	g = tapped(t, g, g.Toggle, "G7")
	if a, err := g.Beside(point(t, "A2")); err != nil || a.Text() != "dead A2 C3 G7" {
		t.Errorf("beside A2: %s, %v", a.Text(), err)
	}
}

// FR-056: only two agreements on one marking end the game.
func TestBothAgree(t *testing.T) {
	t.Parallel()
	g := done(t, counting(t), "dead C2", "Black agrees")
	if !g.Agreed(goban.Black) || g.Agreed(goban.White) || g.Over() {
		t.Error("one agreement is taken for two")
	}
	if again := done(t, g, "Black agrees"); again.Over() {
		t.Error("Black agrees twice and that ends it")
	}
	if same := done(t, g, "dead C2"); !same.Agreed(goban.Black) {
		t.Error("the same marking is taken for a new one")
	}
	changed := done(t, g, "dead", "White agrees")
	if changed.Agreed(goban.Black) || changed.Over() {
		t.Error("Black is held to a marking that was changed")
	}
	ends(t, done(t, changed, "Black agrees"), goban.White, 17, "White by 8.5")
	over := done(t, g, "White agrees")
	ends(t, over, goban.Black, 27, "Black by 13.5")
	if over.Board().Count(goban.White) != 16 || over.Score().Board.Count(goban.White) != 15 || len(over.Dead()) != 1 {
		t.Error("the marking is not kept with the end")
	}
	if _, err := counting(t).Play(By(goban.None, Agree)); err != ErrTurn {
		t.Errorf("nobody agrees: %v", err)
	}
}

// FR-057, FR-058 and R-18.
func TestNoAgreement(t *testing.T) {
	t.Parallel()
	g := done(t, counting(t), "dead C2", "Black agrees", "play on")
	if g.Turn() != goban.White || g.Counting() || g.Dead() != nil || g.Agreed(goban.Black) || g.Passes() != 2 || g.Board() != counting(t).Board() {
		t.Error("the game does not go on as it stood")
	}
	three := done(t, g, "pass")
	if three.Counting() || three.Over() || three.Passes() != 3 {
		t.Error("the third pass does something")
	}
	ends(t, done(t, three, "pass"), goban.White, 17, "White by 8.5")
	// a stone starts the passes afresh; what is dead can be taken
	g = played(t, g, "J9 C3 pass B2 pass D2 pass C1")
	if g.Taken(goban.Black) != 1 || g.Passes() != 0 {
		t.Errorf("Black took %d", g.Taken(goban.Black))
	}
	if g = played(t, g, "pass pass"); !g.Counting() || g.Score().Text() != "Black by 13.5" {
		t.Errorf("counted afresh: %s", g.Score().Text())
	}
}

// FR-061: nothing on the board and no komi.
func TestTie(t *testing.T) {
	t.Parallel()
	g := played(t, begun(t, Setup{Size: 9}), "pass pass")
	ends(t, done(t, g, "Black agrees", "White agrees"), goban.None, 0, "a tie")
}

// FR-064.
func TestFinishedIsFinished(t *testing.T) {
	t.Parallel()
	over := done(t, counting(t), "dead C2", "Black agrees", "White agrees")
	refuses(t, over, "A1", ErrOver)
	for _, a := range []Action{At(goban.None, point(t, "A1")), By(goban.None, Pass), Marked(), By(goban.Black, Agree), GoOn} {
		if after, err := over.Play(a); err != ErrOver || len(after.Texts()) != len(over.Texts()) {
			t.Errorf("%s after the end: %v", a.Text(), err)
		}
	}
	if over.Legal() != nil {
		t.Error("a stone can be put down after the end")
	}
}

// Every text is read as what it was and nothing else is one.
func TestTexts(t *testing.T) {
	t.Parallel()
	for _, text := range []string{"E5", "T19", "pass", "dead", "dead C2 H7", "Black agrees", "White agrees", "play on"} {
		if a, err := Read(text); err != nil || a.Text() != text {
			t.Errorf("%q is read as %q, %v", text, a.Text(), err)
		}
	}
	for _, text := range []string{"", "e5", "I5", "Z99", "Pass", "PASS", "pass ", "dead ", "dead  C2", "deadC2", "dead c2", "dead Z1", "nobody agrees", "black agrees", "agrees", "White resigns",
		"play on ", "\x00", "dead" + strings.Repeat(" A1", 362), strings.Repeat("A", 1<<20)} {
		if a, err := Read(text); !errors.Is(err, ErrText) || len(err.Error()) > 200 {
			t.Errorf("%.20q is read as %+v", text, a)
		}
	}
}

// FR-003, FR-006, FR-007 and FR-075: a game is what its texts say; any first part of them is a game too.
func TestReplayAndTakingBack(t *testing.T) {
	t.Parallel()
	whole := done(t, counting(t), "dead C2", "Black agrees", "play on", "A9", "C3", "pass", "B2", "pass", "pass", "dead", "White agrees", "Black agrees")
	texts := whole.Texts()
	at := begun(t, First)
	for i := range len(texts) + 1 {
		got, err := Replay(First, texts[:i])
		if err != nil || !reflect.DeepEqual(got, at) {
			t.Fatalf("after %d texts it is another game, %v", i, err)
		}
		if i < len(texts) {
			at = done(t, at, texts[i])
		}
	}
	second := len(strings.Fields(middle))
	for moves, want := range map[int]string{0: "", second - 1: "pass", second: "play on", second + 1: "A9", len(whole.Moves()): "Black agrees"} {
		last, keep := "", whole.Keep(moves)
		if keep > 0 {
			last = texts[keep-1]
		}
		if last != want {
			t.Errorf("after %d moves the texts end with %q, want %q", moves, last, want)
		}
	}
	// without the second pass there is no counting
	if g, err := Replay(First, texts[:whole.Keep(second-1)]); err != nil || g.Counting() || g.Passes() != 1 || g.Taken(goban.Black) != 0 {
		t.Errorf("the second pass taken back: %v", err)
	}
	for _, m := range whole.Moves() {
		if m.Text() != texts[m.text] {
			t.Errorf("%s is told as %s", m.Text(), texts[m.text])
		}
	}
	if _, err := Replay(First, append(slices.Clone(texts[:2]), "E5")); !errors.Is(err, ErrOccupied) || err.Error() != `action 3, "E5": a stone is there already` {
		t.Errorf("a game that breaks a rule: %v", err)
	}
	if g, err := Replay(First, []string{"E5", "nonsense"}); !errors.Is(err, ErrText) || len(g.Moves()) != 1 {
		t.Errorf("a game with nonsense: %v", err)
	}
}

// Two games from one share nothing (FR-076).
func TestAGameIsNeverChanged(t *testing.T) {
	t.Parallel()
	g := played(t, begun(t, First), "E5 E6 D5")
	one, two := done(t, g, "A1", "B1"), done(t, g, "pass", "pass", "dead E6")
	if g.Moves()[2].Text() != "D5" || len(g.Texts()) != 3 || one.Texts()[3] != "A1" || two.Texts()[3] != "pass" || one.Board() == two.Board() {
		t.Error("two branches touch each other")
	}
}

// Words from anywhere are refused or played, never more than that.
func TestForeignTexts(t *testing.T) {
	t.Parallel()
	words := []string{"E5", "A1", "J9", "K10", "T19", "pass", "pass", "pass", "dead", "dead E5", "dead T19", "dead A1 E5", "Black agrees", "White agrees", "play on", "", "\xff"}
	r := rand.New(rand.NewPCG(9, 9))
	for range 2000 {
		g := begun(t, Setup{Size: goban.Sizes[r.IntN(len(goban.Sizes))], Komi: area.Halves(r.IntN(int(MostKomi)))})
		for range 30 {
			if a, err := Read(words[r.IntN(len(words))]); err == nil {
				g, _ = g.Play(a)
			}
		}
		if again, err := Replay(g.Setup, g.Texts()); err != nil || !reflect.DeepEqual(again, g) {
			t.Fatalf("%q is played otherwise again: %v", g.Texts(), err)
		}
	}
}
