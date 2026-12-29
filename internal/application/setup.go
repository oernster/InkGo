package application

import (
	"fmt"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"

	"inkgo/internal/domain/area"
	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// sets answers a tap on the page of a new game.
func (t *Desk) sets(a gamedesk.Act, at int) {
	s := &t.s.Setup
	switch a {
	case SetSize:
		s.Set.Size = goban.Sizes[at]
	case SetLot:
		s.Lot = at == 1
	case SetHandicap:
		s.handicaps(at == 1)
	case SetFree:
		s.Set.Free = !s.Set.Free
	case SetKomi:
		s.Set.Komi = max(0, min(s.Set.Komi+area.Halves(2*at-1), game.MostKomi))
	case SetTaps:
		if t.twoTaps(s.Set.Size) != (at == 1) {
			t.otherwise(s.Set.Size)
		}
	case SetRated:
		s.Rated = at == 1
	case SetClock, SetBase, SetCount, SetExtra:
		s.clocks(a, at)
	case gamedesk.Start:
		t.starts()
	}
}

// handicaps goes to the next handicap up or down: none, then from the fewest stones to the most. The komi that is
// usual with one or without comes with it (FR-015).
func (s *Setup) handicaps(up bool) {
	was := s.Set.Handicap
	switch {
	case up && was == 0:
		s.Set.Handicap = goban.FewestHandicap
	case up:
		s.Set.Handicap = min(was+1, goban.MostHandicap)
	case was <= goban.FewestHandicap:
		s.Set.Handicap, s.Set.Free = 0, false
	default:
		s.Set.Handicap--
	}
	if (was == 0) != (s.Set.Handicap == 0) {
		s.Set.Komi = game.KomiFor(s.Set.Handicap)
	}
}

// otherwise has a stone placed in the other way on a board of a size (FR-044).
func (t *Desk) otherwise(size goban.Size) {
	of := t.s.Otherwise
	for i, s := range of {
		if s == size {
			t.s.Otherwise = append(of[:i:i], of[i+1:]...)
			return
		}
	}
	t.s.Otherwise = append(of, size)
}

// starts begins a game as it is chosen.
func (t *Desk) starts() {
	s := &t.s.Setup
	if s.stands() != "" {
		return
	}
	seats := gamedesk.Taken(s.Seats[:])
	if s.Lot && t.Seed()%2 == 1 {
		seats[0], seats[1] = seats[1], seats[0]
	}
	t.Begins(Game{Start: played.Start[Set]{Set: Set{Setup: s.Set, Rules: ruled}, Seats: seats, Clock: s.Clock, Rated: s.Rated}})
}

// stands is why no game can start from what is chosen; empty where one can.
func (s *Setup) stands() string { return gamedesk.Unfit(s.Seats[:], s.Rated) }

// SetupView is the page of a new game.
type SetupView struct {
	Seats                       [2]gamedesk.SeatView
	Sizes, Colours, Taps, Kinds []gamedesk.Choice
	Handicap, Komi              gamedesk.Dial
	Handicapped, Free           bool
	Clock                       ClockView
	Casual                      string // why a game can only be casual; empty where it need not be
	Stands                      string
}

// Setup is the page of a new game as it stands.
func (t *Desk) Setup() SetupView {
	s := &t.s.Setup
	v := SetupView{Handicapped: s.Set.Handicap > 0, Free: s.Set.Free, Clock: s.clock(), Stands: s.stands()}
	for i, side := range []string{"Black, who moves first", "White"} {
		v.Seats[i] = t.seatView(i, side)
	}
	for i, under := range []string{"a short game", "a longer one", "the full board"} {
		size := goban.Sizes[i]
		v.Sizes = append(v.Sizes, gamedesk.Choice{Name: gamedesk.Said(size.Name()), Under: under, On: size == s.Set.Size})
	}
	v.Colours = gamedesk.Choices(b(s.Lot), "As set above", "By lot")
	v.Taps = under(gamedesk.Choices(b(t.twoTaps(s.Set.Size)), "One tap", "Two taps"), "plays at once", "look, then play")
	v.Handicap = gamedesk.Dial{Value: "none", Down: s.Set.Handicap > 0, Up: s.Set.Handicap < goban.MostHandicap}
	if v.Handicapped {
		v.Handicap.Value = fmt.Sprint(s.Set.Handicap)
	}
	v.Komi = gamedesk.Dial{Value: s.Set.Komi.String(), Down: s.Set.Komi > 0, Up: s.Set.Komi < game.MostKomi}
	v.Kinds = under(gamedesk.Choices(b(s.Rated), "Casual", "Rated"), "help allowed", "no help, "+game.EvenKomi.String()+" komi")
	if !s.ratable() {
		v.Casual, v.Kinds = "Rated needs two names, no handicap and komi "+game.EvenKomi.String()+".", v.Kinds[:1]
		if s.Seats[0].Who == played.Machine || s.Seats[1].Who == played.Machine {
			v.Casual = "Rated games are for two people."
		}
	}
	return v
}

// b is the second of two choices where it is on.
func b(on bool) int {
	if on {
		return 1
	}
	return 0
}

// under puts a line under each choice.
func under(of []gamedesk.Choice, lines ...string) []gamedesk.Choice {
	for i := range of {
		of[i].Under = lines[i]
	}
	return of
}

// seatView is a seat of a new game. Without an engine program the computer is not among those who may sit (FR-084).
func (t *Desk) seatView(at int, side string) gamedesk.SeatView {
	v := t.SeatView(at, side, false)
	for i := range v.Levels {
		v.Levels[i].Name, v.Levels[i].Under = ink.Words{Typed: fmt.Sprint(i + 1)}, Strengths[i]
	}
	if t.opponent {
		return v
	}
	var who []gamedesk.Choice
	var acts []gamedesk.Act
	for i, a := range v.Acts {
		if a != gamedesk.SeatMachine {
			who, acts = append(who, v.Who[i]), append(acts, a)
		}
	}
	v.Who, v.Acts = who, acts
	return v
}

// Opponent reports whether the computer can be played.
func (t *Desk) Opponent() bool { return t.opponent }

// LookView is what one of the looks is called and made of.
type LookView struct{ Name, What string }

var looks = [Looks]LookView{
	{"Wood", "Golden wood, slate and shell stones"},
	{"Plain", "White paper, flat stones"},
	{"Colour", "Blue stones for Black, yellow for White"},
}

// EquipmentView is the page of looks with what else is chosen about a board.
type EquipmentView struct {
	Looks          [Looks]LookView
	Turns, Letters []gamedesk.Choice
}

// Equipment is that page.
func (t *Desk) Equipment() EquipmentView {
	return EquipmentView{
		Looks:   looks,
		Turns:   under(gamedesk.Choices(b(t.S.Turning), "Still", "Turning"), "both on one side", "to face the player"),
		Letters: under(gamedesk.Choices(b(t.s.Bare), "Shown", "Not shown"), "at the edge", "stones only"),
	}
}
