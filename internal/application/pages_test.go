package application_test

import (
	"fmt"
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	kit "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/ink"

	. "inkgo/internal/application"
	"inkgo/internal/application/sample"
	"inkgo/internal/domain/goban"
)

// FR-001 and FR-010 with FR-013 and FR-015: what a new install offers.
func TestWhatANewInstallOffers(t *testing.T) {
	t.Parallel()
	k := sample.Against()
	if v := k.Front(); v.Open != nil || v.Games != "" || v.Players != "2 names, local ratings" {
		t.Errorf("the front page: %+v", v)
	}
	k.Do(gamedesk.GoNew, 0)
	v := k.Setup()
	if on(v.Seats[0].Who) != "Player 1" || on(v.Seats[1].Who) != "Player 2" || v.Seats[0].Side != "Black, who moves first" || len(v.Seats[0].Who) != 4 ||
		on(v.Sizes) != "9 x 9" || on(v.Colours) != "As set above" || on(v.Taps) != "One tap" || on(v.Kinds) != "Casual" || on(v.Clock.Kinds) != "None" ||
		v.Handicap != (gamedesk.Dial{Value: "none", Up: true}) || v.Komi != (gamedesk.Dial{Value: "7.5", Down: true, Up: true}) || v.Casual != "" || v.Stands != "" || v.Clock.Base.Value != "" {
		t.Errorf("a new game offers %+v", v)
	}
	k.Do(gamedesk.SeatMachine, 1)
	v = k.Setup()
	if l := v.Seats[1].Levels; len(l) != 4 || on(l) != "1" || l[0].Under != "weakest" || l[3].Under != "strongest" || v.Casual != "Rated games are for two people." || len(v.Kinds) != 1 {
		t.Errorf("the strengths are %+v", l)
	}
}

// FR-012.
func TestColoursByLot(t *testing.T) {
	t.Parallel()
	k, black := sample.New(), map[int]bool{}
	for range 4 {
		k.Chooses(tap(SetLot, 1))
		black[k.Last().Seats[0].Player] = true
		if k.Last().Starter != 0 {
			t.Error("White begins")
		}
	}
	if len(black) != 2 {
		t.Errorf("by lot Black was only %v", black)
	}
}

// FR-013 to FR-015 and FR-095.
func TestHandicapAndKomi(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(SetRated, 1)
	k.Do(SetHandicap, 1)
	if v := k.Setup(); v.Handicap.Value != "2" || !v.Handicapped || v.Komi.Value != "0.5" || on(v.Kinds) != "Casual" || v.Casual != "Rated needs two names, no handicap and komi 7.5." {
		t.Errorf("with a handicap: %+v", v)
	}
	for range 9 {
		k.Do(SetHandicap, 1)
	}
	if v := k.Setup(); v.Handicap.Value != "9" || v.Handicap.Up {
		t.Errorf("the most: %+v", v.Handicap)
	}
	for range 6 {
		k.Do(SetHandicap, 0)
	}
	k.Do(SetFree, 0)
	k.Do(gamedesk.Start, 0)
	says(t, k, "Black puts down the handicap: stone 1 of 3.")
	if !tools(k, gamedesk.GoHome, gamedesk.TryMove, gamedesk.Resign) || k.Table().Info != "9 x 9, casual, komi 0.5, 3 stones, move 1" {
		t.Errorf("before the first: %+v", k.Table())
	}
	k.Do(PassTurn, 0)
	k.Plays("C3 D3 E3")
	if v := k.Table(); v.Plates[1].Tag != "to move" || v.Narrow.Key != "Komi 0.5. Handicap 3. Ring: the last stone played." {
		t.Errorf("White does not move: %+v", v)
	}
	for range 3 {
		k.Do(SetHandicap, 0)
	}
	if v := k.Setup(); v.Handicap.Value != "none" || v.Free || v.Komi.Value != "7.5" {
		t.Errorf("without one again: %+v", v)
	}
	for range 41 {
		k.Do(SetKomi, 1)
	}
	if v := k.Setup(); v.Komi != (gamedesk.Dial{Value: "20", Down: true}) {
		t.Errorf("the most komi is %+v", v.Komi)
	}
}

// FR-044.
func TestTheWayOfPlacingIsKeptForEachBoard(t *testing.T) {
	t.Parallel()
	k := sample.New()
	want := map[int]string{0: "One tap", 1: "One tap", 2: "Two taps"}
	holds := func() {
		t.Helper()
		for size, taps := range want {
			if k.Do(SetSize, size); on(k.Setup().Taps) != taps {
				t.Errorf("on %s it is %s", goban.Sizes[size].Name(), on(k.Setup().Taps))
			}
		}
	}
	holds()
	k.Do(SetSize, 2)
	k.Do(SetTaps, 0)
	k.Do(SetTaps, 0)
	want[2] = "One tap"
	k.Do(SetSize, 0)
	k.Do(SetTaps, 1)
	want[0] = "Two taps"
	holds()
	k.Do(SetSize, 2)
	k.Do(SetTaps, 1)
	want[2] = "Two taps"
	k.Restart()
	holds()
}

func TestGamesThatCannotStart(t *testing.T) {
	t.Parallel()
	k := sample.Against()
	k.Chooses(tap(gamedesk.SeatMachine, 0), tap(gamedesk.SeatMachine, 1))
	if !is(k.Setup().Stands, "computer plays one side") || len(k.Games.Kept) != 0 || k.Page() != gamedesk.New {
		t.Errorf("%q", k.Setup().Stands)
	}
	// one that may not be rated is casual (FR-095)
	k.Chooses(tap(gamedesk.SeatNamed, 0), tap(gamedesk.SeatGuest, 1), tap(SetRated, 1))
	if k.Last().Rated {
		t.Error("a guest plays a rated game")
	}
}

// FR-093, FR-096 to FR-098 and FR-063.
func TestListsPlayersAndFigures(t *testing.T) {
	t.Parallel()
	k := begun(whole, tap(SetRated, 1))
	k.Taps("C2")
	k.Do(AgreeScore, 0)
	k.Do(AgreeScore, 0)
	if p := k.Table().Plates; !is(k.Table().Key, "Both ratings changed.") || !is(k.Table().Narrow.Key, "Both ratings changed.") || p[0].Under != "rating 1216" {
		t.Errorf("after a rated game: %+v", k.Table())
	}
	k.Chooses(tap(SetSize, 1)) // rated still
	k.Plays("K10 D4")
	k.Do(gamedesk.Resign, 0)
	k.Do(gamedesk.Yes, 0)
	k.Chooses(tap(SetRated, 0), tap(SetClock, 1))
	k.Clock.Pass(21 * 60e9)
	k.Plays("E5")
	k.Chooses(tap(SetSize, 0), tap(SetClock, 0))
	k.Do(LeaveOff, 0)
	k.Do(gamedesk.Yes, 0)
	k.Chooses(tap(SetHandicap, 1))
	k.Do(gamedesk.GoGames, 0)
	var rows []string
	for _, r := range k.Desk.Games(8).Rows {
		how := ""
		for _, w := range r.How {
			how += w.Typed
		}
		rows = append(rows, how+": "+r.What)
	}
	want := []string{"Unfinished: 9 x 9, casual, move 1", "Abandoned by agreement: 9 x 9, casual, komi 7.5", "Player 2 won on time: 13 x 13, casual, komi 7.5",
		"Player 2 won by resignation: 13 x 13, rated, komi 7.5", "Player 1 won, Black by 13.5: 9 x 9, rated, komi 7.5"}
	if strings.Join(rows, "\n") != strings.Join(want, "\n") {
		t.Errorf("the list is\n%s", strings.Join(rows, "\n"))
	}
	for taps, want := range map[[3]int]string{
		{2, 3, 0}: "No tied games", {2, 4, 1}: "", {1, 3, 0}: "No games on 19 x 19", {3, 1, 2}: "", {3, 2, 2}: "",
	} {
		k.Do(gamedesk.GoGames, 0)
		for range taps[1] {
			k.Do(gamedesk.Narrow, taps[0])
		}
		if v := k.Desk.Games(8); v.None != want && !(want == "" && v.Of > 0) {
			t.Errorf("narrowed by %v: %q, %d", taps, v.None, v.Of)
		}
	}
	k.Do(gamedesk.GoPlayers, 0)
	k.Do(gamedesk.AddPlayer, 0)
	k.Named(ink.Words{Typed: "Player 3"})
	k.Do(gamedesk.KeepName, 0)
	e := k.Everyone(4)
	if e.Of[0].Played != "3 games, 1 won. 13 x 13: 1184. 19 x 19: 1200." || e.Of[0].Rating != "1216" || e.Of[2].Played != "no games yet" || e.Pool != "Large figure: local rating on 9 x 9" {
		t.Errorf("the players are %+v", e)
	}
	k.Do(gamedesk.OpenPlayer, 1)
	v := k.Player()
	if len(v.Tables) != 1 || fmt.Sprint(v.Tables[0].Rows) != "[{9 x 9 as Black [1 1 0 0]} {9 x 9 as White [0 0 0 0]} {13 x 13 [2 0 0 2]} {19 x 19 [0 0 0 0]}]" ||
		v.Title != "Local rating on 9 x 9" || v.Says != "From 1 rated game on this tablet, for this tablet only. 13 x 13: 1184 from 1 game. 19 x 19: no rated game yet." {
		t.Errorf("the first is %+v", v)
	}
	if v := k.Front(); v.Turn[0] != "Move 1, Player 2 to move" || v.Turn[1] != "9 x 9, casual, komi 0.5, 2 stones" {
		t.Errorf("the front page: %+v", v)
	}
	if of := sample.Against().Desk; len(of.Games(8).Narrowed) != 4 {
		t.Error("the list is narrowed in other ways")
	}
}

// FR-110's board of a list: many games are remembered and none is mixed up with another.
func TestBoardsOfTheList(t *testing.T) {
	t.Parallel()
	k := sample.New()
	for i := range 40 {
		k.Chooses()
		k.Taps(goban.New(9).Points()[i].Name())
		if v := k.Shown(k.Last()); name(v.Last) != goban.New(9).Points()[i].Name() || v.Board.Count(goban.Black) != 1 {
			t.Fatalf("game %d is drawn as\n%s", i, v.Board)
		}
	}
	k.Plays("J9")
	if v := k.Shown(k.Last()); name(v.Last) != "J9" || v.Board.Count(goban.White) != 1 {
		t.Errorf("after one more it is drawn as\n%s", v.Board)
	}
	k.Do(gamedesk.TakeBack, 0)
	k.Do(gamedesk.Yes, 0)
	if v := k.Shown(k.Last()); v.Board.Count(goban.White) != 0 {
		t.Error("what was taken back is still drawn")
	}
	k.Plays("pass pass")
	if v := k.Front(); v.Turn[0] != "The score is being counted" {
		t.Errorf("%+v", v.Turn)
	}
}

// FR-093 with a finished game played through.
func TestPlayingThrough(t *testing.T) {
	t.Parallel()
	k := begun(whole)
	k.Taps("C2")
	k.Do(AgreeScore, 0)
	k.Do(AgreeScore, 0)
	id := k.Last().ID
	k.Do(gamedesk.GoGames, 0)
	k.Do(gamedesk.OpenGame, id)
	v := k.Table()
	if v.Steps != 39 || v.Step != 39 || v.Score == nil || v.Said != "Player 1 wins: Black by 13.5." {
		t.Errorf("at its end: %+v", v)
	}
	k.Do(gamedesk.Step, 20)
	v = k.Table()
	if v.Said != "After move 20 of 39: D9." || v.Key != "Black by 13.5 in the end. Ring: the last stone played." || name(v.Last) != "D9" || v.Plates[0].Tag != "" || v.Info != "9 x 9, casual, komi 7.5" ||
		!tools(k, gamedesk.GoHome, gamedesk.GoGames, gamedesk.Notes, gamedesk.Rematch) {
		t.Errorf("in its middle: %+v", v)
	}
	k.Do(gamedesk.Step, 0)
	says(t, k, "Before the first move.")
	for do, want := range map[kit.Tap]string{tap(gamedesk.Resign, 0): "White won in the end.", tap(LeaveOff, 0): "Abandoned in the end."} {
		k := begun("E5 D4 C3")
		k.Do(do.Do, 0)
		k.Do(gamedesk.Yes, 0)
		if want[0] == 'W' && k.Ends().Winner == 0 {
			want = "Black won in the end."
		}
		k.Do(gamedesk.GoHome, 0)
		k.Do(gamedesk.OpenGame, k.Last().ID)
		k.Do(gamedesk.Step, 1)
		if v := k.Table(); !is(v.Key, want) {
			t.Errorf("%q, want %q", v.Key, want)
		}
	}
	k = sample.New()
	for range 15 {
		k.Do(SetKomi, 0)
	}
	k.Do(gamedesk.Start, 0)
	k.Plays("pass pass")
	k.Do(AgreeScore, 0)
	k.Do(AgreeScore, 0)
	k.Do(gamedesk.GoHome, 0)
	k.Do(gamedesk.OpenGame, k.Last().ID)
	if k.Do(gamedesk.Step, 1); !is(k.Table().Key, "A tie in the end.") {
		t.Error(k.Table().Key)
	}
}

// FR-017 with a player whose name is written by hand: a sentence calls that one by the colour.
func TestTwoGamesAndANameByHand(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.AddPlayer, 0)
	k.Named(ink.Words{Strokes: []ink.Stroke{ink.Drawn(ink.Fineliner, 0, []ink.Point{{X: 1, Y: 1, W: 2}, {X: 9, Y: 9, W: 2}})}})
	k.Do(gamedesk.KeepName, 0)
	k.Chooses(tap(gamedesk.SeatAnother, 1), tap(gamedesk.OpenPlayer, 3))
	k.Plays("E5 D5")
	one := k.Last().ID
	k.Chooses()
	k.Plays("A1 B1 C1")
	two := k.Last().ID
	k.Do(gamedesk.OpenGame, one)
	if name(k.Table().Last) != "D5" {
		t.Error("the one game is not as it was left")
	}
	k.Do(gamedesk.OpenGame, two)
	if name(k.Table().Last) != "C1" {
		t.Error("nor is the other")
	}
	k.Do(gamedesk.OpenGame, one)
	k.Do(gamedesk.Resign, 0)
	says(t, k, "Resign? White then wins.")
}

// FR-100, FR-032 and FR-034.
func TestLooks(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.GoLooks, 0)
	v := k.Equipment()
	if k.Look() != Wood || !k.Letters() || v.Looks[2].Name != "High contrast" || on(v.Turns) != "Still" || on(v.Letters) != "Shown" {
		t.Errorf("%+v", v)
	}
	k.Do(gamedesk.SetLook, 1)
	k.Do(SetLetters, 1)
	k.Restart()
	if k.Look() != Plain || k.Letters() || on(k.Equipment().Letters) != "Not shown" {
		t.Error("the choice is not kept")
	}
	if m := Middle(); names(m.Dead) != "C2" || m.Last == nil {
		t.Error("the sample is another")
	}
}
