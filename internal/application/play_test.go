package application_test

import (
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"

	. "inkgo/internal/application"
	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// FR-042 and FR-041: on the smaller boards a tap close to a point plays, one farther off shows where.
func TestPlacingAtOnce(t *testing.T) {
	t.Parallel()
	k := begun("")
	says(t, k, "Tap a point to play there.")
	if v := k.Table(); !v.Exact || !v.Live || v.Last != nil || v.Info != "9 x 9, casual, komi 7.5, move 1" || v.Narrow.Info != "9 x 9 casual, move 1" || v.Narrow.Key != "Komi 7.5." {
		t.Errorf("before the first move: %+v", v)
	}
	k.Taps("E5")
	k.Nears("F6")
	v := k.Table()
	if name(v.Last) != "E5" || name(v.Seen) != "F6" || v.Turn != goban.White || v.Exact || labels(k) != "Play F6/Not there" {
		t.Errorf("a tap farther off: %+v", v)
	}
	says(t, k, "White at F6? Tap it again to play.")
	if v.Key != "Komi 7.5. Blue lines: where the stone would go. Ring: the last stone played." || !tools(k, gamedesk.GoHome, PassTurn, gamedesk.TakeBack, gamedesk.Resign) {
		t.Errorf("the key is %q with %v", v.Key, v.Tools)
	}
	k.Taps("G7") // moves it, however close
	k.Taps("G7")
	has(t, k, "E5, G7")
	k.Nears("C3")
	k.Do(NotThere, 0)
	k.Do(Place, 0)
	k.Do(Point, -1)
	k.Do(Point, 81)
	if v := k.Table(); v.Seen != nil || v.Plates[0].Tag != "to move" || v.Plates[1].Under != "took 0" {
		t.Errorf("taken away again: %+v", v)
	}
	has(t, k, "E5, G7")
}

// FR-040, FR-041, FR-043 and FR-044.
func TestPlacingInTwoTapsAndCloser(t *testing.T) {
	t.Parallel()
	k := begun("", tap(SetSize, 2))
	says(t, k, "Tap a point to see the stone there first.")
	k.Taps("Q16")
	k.Taps("R16")
	if len(k.Last().Moves) != 0 {
		t.Error("a first tap plays")
	}
	k.Taps("R16")
	has(t, k, "R16")
	for from, want := range map[string]string{"T19": "L11: L to T, 11 to 19.", "M14": "H10: H to Q, 10 to 18.", "A1": "A1: A to J, 1 to 9."} {
		if k.Table().Part != nil {
			k.Do(Closer, 0)
		}
		k.Taps(from)
		k.Do(Closer, 0)
		if v := k.Table(); name(v.Part)+v.Said[len("Closer"):] != want {
			t.Errorf("closer round %s: %s, %s, want %s", from, name(v.Part), v.Said, want)
		}
	}
	k.Do(NotThere, 0)
	k.Taps("A1")
	k.Do(Closer, 0)
	if k.Table().Exact || labels(k) != "Play A1/Whole board" {
		t.Error(labels(k))
	}
	k.Do(Closer, 0)
	if k.Table().Part != nil || labels(k) != "Play A1/Closer" {
		t.Error("the whole board does not come back")
	}
	k.Do(Closer, 0)
	k.Do(Place, 0)
	if v := k.Table(); v.Part != nil || name(v.Last) != "A1" {
		t.Errorf("after the stone: %+v", v)
	}
	k.Do(Closer, 0) // with nothing to look at
	if k.Table().Part != nil {
		t.Error("closer to nothing")
	}
}

// FR-021, FR-025 to FR-027.
func TestAMoveThatIsRefused(t *testing.T) {
	t.Parallel()
	k := begun(ko)
	if v := k.Table(); name(v.Closed) != "E5" || !is(v.Key, "Square: closed until the board has changed. Ring: the last stone played.") || v.Plates[0].Under != "took 1" {
		t.Errorf("after the taking: %+v", v)
	}
	k.Taps("E5")
	v := k.Table()
	says(t, k, "E5 is refused: the board would be as it was after move 12.")
	if v.Narrow.Said != "Not E5: the board would be as after move 12." || labels(k) != "See that board" || name(v.Closed) != "E5" || v.Seen != nil {
		t.Errorf("beside the board %q with %s", v.Narrow.Said, labels(k))
	}
	k.Do(SeeEarlier, 0)
	says(t, k, "This was the board after move 12.")
	if v := k.Table(); v.Title != "Earlier" || v.Live || name(v.Last) != "E5" || at(t, k, "F5") != goban.None || labels(k) != "Back to the game" || len(v.Tools) != 0 || v.Plates[0].Under != "took 0" {
		t.Errorf("the earlier board: %+v", v)
	}
	k.Do(NotThere, 0)
	if v := k.Table(); v.Title != Name || at(t, k, "F5") != goban.Black {
		t.Errorf("back again: %+v", v)
	}
	k.Do(SeeEarlier, 0) // with nothing refused
	if k.Table().Title != Name {
		t.Error("an earlier board out of nowhere")
	}
	k.Nears("A1")
	k.Taps("E4")
	says(t, k, "There is a stone on E4 already.")
	if v := k.Table(); name(v.Seen) != "A1" || len(v.Buttons) != 0 {
		t.Error("a refusal takes the preview away")
	}
	k.Do(SeeEarlier, 0)
	if k.Table().Title != Name {
		t.Error("an earlier board for an occupied point")
	}
	k = begun("B1 J9 A2")
	k.Taps("A1")
	says(t, k, "A1 is refused: "+game.ErrSingle.Error()+".")
	k = begun("D1 A2 C2 J9 B1 B2 A1 C1") // P-2
	k.Taps("B1")
	says(t, k, "after move 6")
}

// FR-024.
func TestTakingOffOnesOwnIsAsked(t *testing.T) {
	t.Parallel()
	k := begun(own)
	k.Taps("A2")
	says(t, k, "A2 takes off 2 of your own stones.")
	if labels(k) != "Play A2/Not there" || k.Table().Buttons[0].Strong {
		t.Error(labels(k))
	}
	k.Taps("A2")
	has(t, k, "A2")
	if at(t, k, "A1") != goban.None || k.Table().Plates[1].Under != "took 2" {
		t.Error("they did not come off")
	}
}

// FR-050 and FR-051.
func TestPassing(t *testing.T) {
	t.Parallel()
	k := begun(middle(37))
	k.Do(PassTurn, 0)
	says(t, k, "Pass? Player 1 then moves.")
	if labels(k) != "Yes, pass/No, play on" || k.Table().Live || k.Table().Key != "Komi 7.5. Ring: the last stone played." {
		t.Errorf("%+v", k.Table())
	}
	k.Do(PassTurn, 0) // asked already
	k.Taps("A1")
	k.Do(gamedesk.No, 0)
	if len(k.Last().Moves) != 37 {
		t.Error("a no plays")
	}
	k.Plays("pass")
	v := k.Table()
	says(t, k, "White passed. Pass as well to count the score.")
	if v.Last != nil || v.Key != "Passing gives up a turn. Two passes in a row stop the game for counting." || !is(v.Narrow.Key, "Komi 7.5. Passing") {
		t.Errorf("after a pass: %+v", v)
	}
	k.Do(PassTurn, 0)
	says(t, k, "Pass? The score is then counted.")
}

// FR-074.
func TestTakingBackBetweenPeople(t *testing.T) {
	t.Parallel()
	k := begun(middle(26))
	k.Nears("A9")
	k.Do(gamedesk.TakeBack, 0)
	if v := k.Table(); v.Said != "Player 2 asks to go back to this board, before move 26. Player 1?" || v.Beside != "" || !is(v.Key, "Move 26, J3, would go.") || v.Plates[0].Tag != "to answer" {
		t.Errorf("asked: %+v", v)
	}
	if !tools(k, gamedesk.GoHome, gamedesk.TakeBack) {
		t.Error("a further move cannot be asked for")
	}
	k.Do(gamedesk.TakeBack, 0)
	v := k.Table()
	if v.Said != "Player 1 asks to go back to this board, before move 25. Player 2?" || v.Narrow.Said != "Player 1 asks to go back to this board. Player 2?" ||
		!is(v.Info, "move 25") || v.Key != "Komi 7.5. Moves 25 and 26, H2 and J3, would go. Ring: the last stone played." || labels(k) != "Agree/Decline" || v.Plates[1].Tag != "to answer" || v.Plates[0].Tag != "" {
		t.Errorf("asked again: %+v", v)
	}
	if name(v.Last) != "J4" || at(t, k, "H2") != goban.None {
		t.Error("another board shows")
	}
	k.Do(gamedesk.TakeBack, 0)
	if !is(k.Table().Key, "Moves 24 to 26 would go.") {
		t.Error(k.Table().Key)
	}
	k.Do(gamedesk.No, 0)
	if len(k.Last().Moves) != 26 || at(t, k, "J3") != goban.White {
		t.Error("a no took something back")
	}
	k.Do(gamedesk.TakeBack, 0)
	k.Do(gamedesk.TakeBack, 0)
	k.Games.Err = errDisk
	k.Do(gamedesk.Yes, 0)
	if k.Note() != gamedesk.NotMade || len(k.Last().Moves) != 26 {
		t.Error("what is not saved goes unsaid")
	}
	k.Games.Err = nil
	k.Do(gamedesk.TakeBack, 0)
	k.Do(gamedesk.Yes, 0)
	if len(k.Last().Moves) != 25 {
		t.Errorf("%d moves are left", len(k.Last().Moves))
	}
	k = begun("E5")
	k.Do(gamedesk.TakeBack, 0)
	if v := k.Table(); v.Last != nil || is(v.Key, "Ring") || !tools(k, gamedesk.GoHome) {
		t.Errorf("back to the start: %+v", v)
	}
	k.Do(gamedesk.TakeBack, 0) // none left to ask for
	k.Do(gamedesk.Yes, 0)
	if len(k.Last().Moves) != 0 || !tools(k, gamedesk.GoHome, PassTurn, gamedesk.TryMove, gamedesk.Resign) {
		t.Errorf("the start: %+v", k.Table())
	}
}

// FR-076 and FR-077.
func TestTryingMoves(t *testing.T) {
	t.Parallel()
	k := begun(middle(25))
	k.Do(gamedesk.PlayTried, 0)
	k.Do(gamedesk.TryMove, 0)
	says(t, k, "Trying: the game itself stays at move 26.")
	if v := k.Table(); labels(k) != "Back to the game" || v.Title != "Trying" || v.Info != "nothing here counts" || v.Last != nil || v.Key != "" {
		t.Errorf("a branch begins as %+v", v)
	}
	k.Plays("J3 J2 D4")
	v := k.Table()
	if names(v.Tried) != "J3 J2 D4" || labels(k) != "Play J3 in the game/Back to the game" || !is(v.Key, "Only the first can be kept.") || len(k.Last().Moves) != 25 || v.Plates[1].Tag != "" || v.Plates[0].Tag != "to move" {
		t.Errorf("tried: %+v", v)
	}
	k.Nears("A9")
	if labels(k) != "Play A9/Not there" {
		t.Error(labels(k))
	}
	k.Taps("D4")
	says(t, k, "There is a stone on D4 already.")
	k.Do(NotThere, 0)
	k.Do(gamedesk.TakeBack, 0)
	k.Do(gamedesk.PlayTried, 0)
	has(t, k, "H2, J3")
	if k.Page() != gamedesk.Play {
		t.Error("the branch goes on")
	}
	k.Do(gamedesk.TryMove, 0)
	k.Do(gamedesk.TakeBack, 0)
	k.Do(gamedesk.LeaveTrying, 0)
	if k.Page() != gamedesk.Play || len(k.Last().Moves) != 26 {
		t.Error("the branch changed the game")
	}
	// one that is taken off has no number
	k = begun("D5 F6 E6 F4 E4 G5 D7 G3 C3 G7 D2")
	k.Do(gamedesk.TryMove, 0)
	k.Plays("E5 F5 J9 J8")
	if got := names(k.Table().Tried); got != "- F5 J9 J8" {
		t.Errorf("numbered are %s", got)
	}
	k.Plays("E5")
	if got := names(k.Table().Tried); got != "- F5 J9 J8 E5" && k.Table().Said == "" {
		t.Errorf("numbered are %s", got)
	}
}

// FR-062, FR-063, FR-064 and FR-099.
func TestGivingUpLeavingAndAgain(t *testing.T) {
	t.Parallel()
	k := begun(middle(25))
	k.Do(gamedesk.Resign, 0)
	says(t, k, "Resign? Player 1 then wins.")
	if k.Table().Key != "Komi 7.5. Ring: the last stone played." {
		t.Errorf("the key is %q", k.Table().Key)
	}
	k.Do(gamedesk.Yes, 0)
	says(t, k, "Player 1 wins: Player 2 resigned.")
	v := k.Table()
	if v.Info != "9 x 9, casual, komi 7.5" || v.Plates[0].Tag != "won" || v.Key != "Ring: the last stone played. The game is kept under Games." || v.Score != nil ||
		!tools(k, gamedesk.GoHome, gamedesk.Rematch, gamedesk.GoGames, gamedesk.Notes) || k.Last().End.How != "" {
		t.Errorf("over: %+v", v)
	}
	k.Taps("A1")
	k.Do(gamedesk.Rematch, 0)
	if g := k.Last(); g.Seats[0].Player != 2 || g.Seats[1].Player != 1 || g.Set.Size != 9 || len(g.Moves) != 0 {
		t.Errorf("again: %+v", g)
	}
	acts, words := k.Extras()
	if len(acts) != 2 || acts[1] != LeaveOff || words[1] == "" {
		t.Errorf("the menu has %v", words)
	}
	k.Do(LeaveOff, 0)
	says(t, k, "Leave this game unfinished for good?")
	k.Do(gamedesk.Yes, 0)
	says(t, k, "Left unfinished by agreement: nobody wins.")
	if e := k.Ends(); e.Winner != played.Nobody || !e.Void || k.Table().Plates[0].Tag != "" {
		t.Errorf("left as %+v", e)
	}
	if acts, _ := k.Extras(); acts != nil {
		t.Error("an ended game can be left")
	}
	if Check(k.Last()) != nil {
		t.Error("it cannot be read again")
	}
}

// FR-004.
func TestAMoveThatIsNotSaved(t *testing.T) {
	t.Parallel()
	k := begun("E5")
	k.Games.Err = errDisk
	k.Taps("D4")
	if at(t, k, "D4") != goban.None || k.Table().Said != gamedesk.NotMade || k.Table().Narrow.Said != gamedesk.NotMade {
		t.Errorf("it says %q", k.Table().Said)
	}
}

// FR-071 and FR-070: a look costs time; a move after the end is not played.
func TestTimeUpBeforeTheTap(t *testing.T) {
	t.Parallel()
	k := begun("", tap(SetClock, 1))
	k.Nears("E5")
	k.Clock.Pass(20 * time.Minute)
	k.Do(Place, 0)
	says(t, k, "Player 2 wins: Player 1 ran out of time.")
	if len(k.Last().Moves) != 0 || Check(k.Last()) != nil {
		t.Error("the move was played")
	}
}

// FR-034, with who is asked while the score is agreed.
func TestThePageTurns(t *testing.T) {
	t.Parallel()
	k := begun("E5")
	if k.Turned() {
		t.Error("turned though it is to stand")
	}
	k.Do(gamedesk.SetTurning, 1)
	if !k.Turned() {
		t.Error("not turned to White")
	}
	k.Plays("pass pass")
	if !k.Table().Counting || k.Turned() != (k.Table().Plates[1].Tag == "to agree") {
		t.Error("not turned to whoever is asked")
	}
	k.Do(AgreeScore, 0)
	if k.Turned() != (k.Table().Plates[1].Tag == "to agree") {
		t.Error("not turned to the other")
	}
}
