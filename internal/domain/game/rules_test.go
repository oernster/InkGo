package game

import (
	"testing"

	"inkgo/internal/domain/goban"
)

// P-1 (FR-021, FR-025, FR-027 and FR-075).
func TestKo(t *testing.T) {
	t.Parallel()
	g := takes(t, stands(t, ". X O . . . . . .", "X O . O . . . . ."), "C1", 1, 0)
	refuses(t, g, "B1", Repeat{0})
	if p, ok := g.Closed(); !ok || p.Name() != "B1" {
		t.Errorf("closed is %s, %v", p.Name(), ok)
	}
	away := done(t, g, "J9")
	if p, ok := away.Closed(); ok {
		t.Errorf("%s is closed still", p.Name())
	}
	back := takes(t, done(t, away, "A9"), "B1", 1, 0)
	if back.Taken(goban.Black) != 1 || back.Taken(goban.White) != 1 {
		t.Error("stones taken are counted otherwise")
	}
	refuses(t, g, "B1", Repeat{0}) // the game it was tried from is as it was
}

// P-2: whoever is to move after it, an earlier board is refused (FR-021 and FR-025).
func TestPositionalRepetition(t *testing.T) {
	t.Parallel()
	g := takes(t, played(t, begun(t, First), "D1 A2 C2 J9 B1 B2 A1"), "C1", 2, 0)
	refuses(t, g, "B1", Repeat{6})
	if want := played(t, begun(t, First), "D1 A2 C2 J9 B1 B2").Board(); g.BoardAfter(6) != want {
		t.Errorf("after move 6 it was\n%s", g.BoardAfter(6))
	}
	// without the third board from there it is no repetition: the comparison is of whole boards
	g.boards[6] = g.boards[6].With(goban.Black, goban.Point{Column: 8, Row: 0})
	takes(t, g, "B1", 1, 0)
}

// P-3: three kos.
func TestThreeKos(t *testing.T) {
	t.Parallel()
	g := stands(t, "X . X O . . . . .", ". X O . . . . . .", ". . . . . . . . .", ". . . . . . . . .", ". . . . . . . . .", ". . . . . . . . .",
		". . . . . . . . .", ". X O . . . X O .", "X O . O . X O . O")
	for _, name := range []string{"C1", "B9", "H1", "B1", "C9"} {
		g = takes(t, g, name, 1, 0)
	}
	refuses(t, g, "G1", Repeat{0})
}

// P-4 (FR-023 and FR-024): two of one's own come off, unless that brings the first board back.
func TestSelfCapture(t *testing.T) {
	t.Parallel()
	start := stands(t, "O O . . . . . . .", ". O . . . . . . .", ". O . . . . . . .")
	g := takes(t, played(t, start, "A1 J9"), "A2", 0, 2)
	if g.Taken(goban.White) != 2 || g.Turn() != goban.White {
		t.Error("the stones are not White's to have taken")
	}
	refuses(t, played(t, start, "A1 pass"), "A2", Repeat{0})
}

// P-5 and P-6 (FR-020 and FR-023).
func TestAStoneWithoutLiberty(t *testing.T) {
	t.Parallel()
	refuses(t, stands(t, "O . . . . . . . .", ". O . . . . . . ."), "A1", ErrSingle)
	takes(t, stands(t, "X . . . . . . . .", "O X . . . . . . .", ". O X . . . . . ."), "A1", 2, 0)
}

// P-7: snapback (FR-020).
func TestSnapback(t *testing.T) {
	t.Parallel()
	g := stands(t, "X X . O . . . . .", ". O X . . . . . .", ". O X . . . . . .")
	takes(t, takes(t, takes(t, g, "A1", 0, 0), "A2", 1, 0), "A1", 3, 0)
}

// FR-025 and FR-028, with the games of the drawings.
func TestWhyAStoneIsRefused(t *testing.T) {
	t.Parallel()
	ko := played(t, begun(t, First), "D5 F6 E6 F4 E4 G5 D7 G3 C3 G7 D2 E5 F5")
	refuses(t, ko, "E5", Repeat{12})
	refuses(t, ko, "F5", ErrOccupied)
	refuses(t, ko, "K1", goban.ErrPoint)
	if p, ok := ko.Closed(); !ok || p.Name() != "E5" {
		t.Error("E5 is not marked as closed")
	}
	for _, k := range []Action{At(goban.Black, point(t, "A1")), By(goban.Black, Pass)} {
		if after, err := ko.Play(k); err != ErrTurn || len(after.Moves()) != 13 {
			t.Errorf("Black plays in White's turn: %v", err)
		}
	}
	if _, err := ko.Play(At(goban.White, point(t, "A1"))); err != nil {
		t.Errorf("White in its own turn: %v", err)
	}
	for r, want := range map[Repeat]string{
		{0}:  "the board would be as it was at the start",
		{6}:  "the board would be as it was after move 6",
		{-1}: "the board would be as it was before all stones of the handicap were down",
	} {
		if r.Error() != want {
			t.Errorf("%d is told as %q", r.After, r.Error())
		}
	}
	takes(t, played(t, begun(t, First), "E5 B3 C3 B2 C2 B1 C1 A3 A1 G7"), "A2", 0, 2)
}

// FR-010, FR-013 and FR-015.
func TestSetups(t *testing.T) {
	t.Parallel()
	if First != (Setup{Size: 9, Komi: 15}) || !First.Even() || KomiFor(0) != 15 || KomiFor(2) != 1 || (Setup{Size: 9, Handicap: 2, Komi: 15}).Even() || (Setup{Size: 9, Komi: 13}).Even() {
		t.Error("a first game is another")
	}
	for s, offered := range map[Setup]bool{
		First: true, {Size: 13, Komi: 0}: true, {Size: 19, Komi: 40}: true, {Size: 19, Handicap: 9, Komi: 1}: true, {Size: 9, Handicap: 2, Free: true}: true,
		{Size: 5}: false, {Size: 0}: false, {Size: -9}: false, {Size: 20}: false, {Size: 9, Komi: 41}: false, {Size: 9, Komi: -1}: false,
		{Size: 9, Handicap: 1}: false, {Size: 9, Handicap: 10}: false, {Size: 9, Handicap: -2}: false, {Size: 9, Handicap: 10, Free: true}: false,
	} {
		if err := s.Check(); (err == nil) != offered {
			t.Errorf("%+v: %v", s, err)
		}
		if _, err := Replay(s, nil); (err == nil) != offered {
			t.Errorf("%+v is opened: %v", s, err)
		}
	}
	for _, s := range []Setup{{Size: 5, Handicap: 2}, {Size: 0}, {Size: 1 << 40}} {
		if _, err := New(s); err == nil {
			t.Errorf("%+v is begun", s)
		}
	}
}

// FR-013: every board on the way is an earlier one (R-20), White is next.
func TestHandicap(t *testing.T) {
	t.Parallel()
	g := begun(t, Setup{Size: 19, Handicap: 3, Komi: HandicapKomi})
	if g.Turn() != goban.White || g.Board().Count(goban.Black) != 3 || len(g.Moves()) != 0 || len(g.Legal()) != 361-3+1 {
		t.Errorf("begins with\n%s", g.Board())
	}
	for back, stones := range []int{3, 2, 1, 0} {
		if got := g.BoardAfter(-back).Count(goban.Black); got != stones {
			t.Errorf("%d before the start: %d stones", back, got)
		}
	}
	// White holds all but C3: a stone there leaves the board as it was after the first stone of the handicap
	g = begun(t, Setup{Size: 9, Handicap: 2})
	full := goban.New(9)
	full = full.With(goban.White, full.Points()...).With(goban.None, point(t, "C3"))
	g.boards, g.turn = append(g.boards, full), goban.Black
	refuses(t, g, "C3", Repeat{-1})
}

// FR-014: Black puts them down one after another; a pass waits for the last.
func TestFreeHandicap(t *testing.T) {
	t.Parallel()
	g := begun(t, Setup{Size: 9, Handicap: 3, Free: true, Komi: HandicapKomi})
	for i, name := range []string{"A1", "B1", "J9"} {
		if g.Turn() != goban.Black || g.Placing() != 3-i || len(g.Legal()) != 81-i {
			t.Errorf("before stone %d: %s is to move, %d to put down", i+1, g.Turn().Name(), g.Placing())
		}
		if _, err := g.Play(By(goban.None, Pass)); err != ErrHandicap {
			t.Errorf("a pass before stone %d: %v", i+1, err)
		}
		g = done(t, g, name)
	}
	if g.Turn() != goban.White || g.Placing() != 0 || len(g.Moves()) != 3 {
		t.Error("White is not to move after the third")
	}
	done(t, g, "pass", "B9", "C9")
}
