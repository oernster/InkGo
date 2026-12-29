package game

import (
	"strings"
	"testing"

	"inkgo/internal/domain/area"
	"inkgo/internal/domain/goban"
)

// the game of the approved drawings: it ends with two passes on P-8
const middle = "E5 E7 D6 F6 C7 D7 F4 F5 G4 G5 H4 H5 E6 G8 C8 D8 B8 F7 C6 D9 C9 C2 H3 J4 H2 J3 H1 J2 D4 J1 E4 J5 C4 pass B4 pass A4 pass pass"

func point(t *testing.T, name string) goban.Point {
	t.Helper()
	p, err := goban.ReadPoint(name)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// stands is a game on 9 x 9 that begins with a drawn position, Black to move. Rows left out at the top are empty.
func stands(t *testing.T, rows ...string) Game {
	t.Helper()
	all := strings.Repeat(". . . . . . . . .\n", int(First.Size)-len(rows)) + strings.Join(rows, "\n")
	b, err := goban.Drawn(all)
	if err != nil {
		t.Fatal(err)
	}
	return Game{Setup: First, boards: []goban.Board{b}}
}

func begun(t *testing.T, s Setup) Game {
	t.Helper()
	g, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// played is a game after stones and passes, one word each.
func played(t *testing.T, g Game, words string) Game {
	t.Helper()
	for _, w := range strings.Fields(words) {
		g = done(t, g, w)
	}
	return g
}

// done is a game after actions, each a whole text.
func done(t *testing.T, g Game, texts ...string) Game {
	t.Helper()
	for _, text := range texts {
		a, err := Read(text)
		if err != nil {
			t.Fatal(err)
		}
		if g, err = g.Play(a); err != nil {
			t.Fatalf("%s after %q: %v", text, g.Texts(), err)
		}
	}
	return g
}

// refuses holds that a stone is refused for one reason, whether it is looked at or played, with nothing changed.
func refuses(t *testing.T, g Game, name string, want error) {
	t.Helper()
	p := point(t, name)
	if _, err := g.Look(p); err != want {
		t.Errorf("%s after %q: %v, want %v", name, g.Texts(), err, want)
	}
	after, err := g.Play(At(goban.None, p))
	if err != want || after.Board() != g.Board() || after.Turn() != g.Turn() || len(after.Texts()) != len(g.Texts()) {
		t.Errorf("%s played after %q: %v", name, g.Texts(), err)
	}
}

// takes holds how many stones of each side come off with a stone, which is then played.
func takes(t *testing.T, g Game, name string, theirs, own int) Game {
	t.Helper()
	off, err := g.Look(point(t, name))
	if err != nil || len(off.Theirs) != theirs || len(off.Own) != own {
		t.Errorf("%s takes %v, %v", name, off, err)
	}
	return done(t, g, name)
}

// ends holds that the score has decided a game, for whom and by how much.
func ends(t *testing.T, g Game, winner goban.Side, by area.Halves, text string) {
	t.Helper()
	if side, lead := g.Score().Lead(); !g.Over() || g.Counting() || side != winner || lead != by || g.Score().Text() != text {
		t.Errorf("ended is %v: %s", g.Over(), g.Score().Text())
	}
}
