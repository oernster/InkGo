// Package shot is a sample of every page: what the tests lay out and what the pictures of the README show. Its
// names are nobody's.
package shot

import (
	"fmt"
	"strings"
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/ink"
	byhand "remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/gameroom/shots"

	"inkgo/internal/application"
	"inkgo/internal/application/sample"
)

// Sample is a page with a desk that shows it.
type Sample = shots.Shot[*application.Desk]

type taps = []tap.Tap

// written is a name by hand.
var written = byhand.ByHand("player three")

func does(k *sample.Kit, of ...tap.Tap) *sample.Kit {
	for _, t := range of {
		k.Do(t.Do, t.At)
	}
	return k
}

// The boards by their place among the sizes, with the clocks that are used.
const (
	small, medium, large = 0, 1, 2
	none, fixed, periods = 0, 1, 2
)

// board is a game between two names, no clock and nothing given.
func board(size int) taps {
	return taps{
		tap.On(gamedesk.SeatNamed, 0), tap.On(gamedesk.SeatNamed, 1),
		tap.On(application.SetSize, size), tap.On(application.SetClock, none), tap.On(application.SetRated, 0),
	}
}

func who(seat, player int) taps {
	return taps{tap.On(gamedesk.SeatAnother, seat), tap.On(gamedesk.OpenPlayer, player)}
}

func against(seat, level int) taps {
	return taps{tap.On(gamedesk.SeatMachine, seat), tap.On(gamedesk.SeatLevel, seat*len(application.Strengths)+level)}
}

// starts begins a game with what was chosen and plays so far.
func starts(k *sample.Kit, moves string, of ...taps) *sample.Kit {
	var all taps
	for _, t := range of {
		all = append(all, t...)
	}
	k.Chooses(all...)
	k.Plays(moves)
	return k
}

func fresh(moves string, of ...taps) *sample.Kit { return starts(sample.Against(), moves, of...) }

var rated = taps{tap.On(application.SetRated, 1)}

func resigns(k *sample.Kit) { does(k, tap.On(gamedesk.Resign, 0), tap.On(gamedesk.Yes, 0)) }

// counts agrees with the score of the whole game.
func counts(k *sample.Kit) *sample.Kit {
	k.Taps("C2")
	return does(k, tap.On(application.AgreeScore, 0), tap.On(application.AgreeScore, 0))
}

// Kept is a kit with games of every kind behind it, the last an unfinished one.
func Kept() *sample.Kit {
	k := sample.Against()
	does(k, tap.On(gamedesk.AddPlayer, 0))
	k.Named(written)
	does(k, tap.On(gamedesk.KeepName, 0), tap.On(gamedesk.AddPlayer, 0))
	k.Named(ink.Words{Typed: "Player 4"})
	does(k, tap.On(gamedesk.KeepName, 0))

	for level := range len(application.Strengths) - 1 {
		starts(k, middle(14+2*level), board(small), against(1, level))
		resigns(k)
	}
	for _, moves := range []string{application.Ko, middle(12)} { // Black gives the second one up
		starts(k, moves, board(small), rated)
		resigns(k)
	}
	counts(starts(k, application.Whole, board(small), rated))
	counts(starts(k, application.Whole, board(small), who(0, 2), who(1, 1)))
	resigns(starts(k, application.Own, board(large), who(0, 2), who(1, 1)))

	starts(k, application.Own, board(small), who(0, 1), who(1, 3))
	does(k, tap.On(application.LeaveOff, 0), tap.On(gamedesk.Yes, 0))
	up, down := tap.On(application.SetHandicap, 1), tap.On(application.SetHandicap, 0)
	resigns(starts(k, "E5 F6 D4 F4 F5 G5 E6", board(small), who(1, 2), taps{tap.On(gamedesk.SeatGuest, 0), up, up}))
	starts(k, application.Medium, board(medium), taps{down, down}, who(0, 1), rated, taps{tap.On(application.SetClock, fixed)})
	for k.Clocked() > 0 { // the clocks stop where nobody touches the page for long
		k.Passes(time.Minute)
		does(k, tap.On(gamedesk.SetTurning, 0))
	}
	resigns(starts(k, middle(16), board(small), rated))
	counts(starts(k, application.Whole, board(small)))

	starts(k, application.Large, board(large), who(0, 3))
	starts(k, first(application.Medium, 11), board(medium), who(0, 1), against(1, 1))
	return starts(k, middle(25), board(small))
}

// lessons are the pages of how to play.
const lessons = 12

// All are the pages in the order they were drawn in, then those that were not.
func All() []Sample {
	const plain, contrast = int(application.Plain), int(application.HighContrast)
	at := func(k *sample.Kit, of ...tap.Tap) *application.Desk { return does(k, of...).Desk }
	new := func(k *sample.Kit, of ...taps) *application.Desk {
		does(k, tap.On(gamedesk.GoNew, 0))
		for _, t := range of {
			does(k, t...)
		}
		return k.Desk
	}
	near := func(k *sample.Kit, name string) *sample.Kit { k.Nears(name); return k }
	nine := func(moves int) *sample.Kit { return fresh(middle(moves), board(small)) }
	big := func() *sample.Kit { return near(fresh(application.Large, board(large)), "M14") }
	whole := func() *sample.Kit { return fresh(application.Whole, board(small)) }
	counting := func() *sample.Kit { k := whole(); k.Taps("C2"); return k }
	refused := func() *sample.Kit { return near(fresh(application.Ko, board(small)), "E5") }
	computer := func(dead string) *sample.Kit {
		k := fresh(application.Whole, board(small), against(0, 1), who(1, 1))
		k.Engine.Says = []string{dead}
		_ = k.Thinks()
		return k
	}
	tried := does(nine(25), tap.On(gamedesk.TryMove, 0))
	for _, p := range []string{"J3", "J2", "D4"} {
		tried.Taps(p)
	}
	replay := counts(whole())
	does(replay, tap.On(gamedesk.GoHome, 0), tap.On(gamedesk.OpenGame, replay.Last().ID), tap.On(gamedesk.Step, 20))
	stuck := fresh("E5", board(small), against(1, 0))
	_ = stuck.Thinks() // it has nothing to say
	name := func() *sample.Kit { return does(sample.New(), tap.On(gamedesk.AddPlayer, 0)) }
	hand, keys := name(), name()
	hand.Named(written)
	keys.Do(gamedesk.TypeName, 0)
	keys.Named(ink.Words{Typed: "Player 3"})

	of := []Sample{
		{Name: "front", Desk: at(Kept(), tap.On(gamedesk.GoHome, 0))},
		{Name: "new-game", Desk: new(sample.Against())},
		{Name: "new-computer", Desk: new(sample.Against(), taps{tap.On(application.SetSize, medium)}, against(1, 1))},
		{Name: "new-clock", Desk: new(sample.Against(), taps{tap.On(gamedesk.SeatGuest, 1), tap.On(application.SetSize, large), tap.On(application.SetClock, periods)})},
		{Name: "look-first", Desk: big().Desk},
		{Name: "closer", Desk: at(big(), tap.On(application.Closer, 0))},
		{Name: "nine", Desk: nine(25).Desk},
		{Name: "thirteen", Desk: fresh(application.Medium, board(medium)).Desk},
		{Name: "refused", Desk: refused().Desk},
		{Name: "earlier", Desk: at(refused(), tap.On(application.SeeEarlier, 0))},
		{Name: "own-stones", Desk: near(fresh(application.Own, board(small)), "A2").Desk},
		{Name: "computer", Desk: fresh(first(application.Medium, 11), board(medium), against(1, 1)).Desk},
		{Name: "clocks", Desk: clocks(plain).Desk},
		{Name: "agree", Desk: at(nine(26), tap.On(gamedesk.TakeBack, 0), tap.On(gamedesk.TakeBack, 0))},
		{Name: "trying", Desk: tried.Desk},
		{Name: "resign", Desk: at(nine(25), tap.On(gamedesk.Resign, 0))},
		{Name: "passed", Desk: nine(len(strings.Fields(application.Whole)) - 1).Desk},
		{Name: "counting", Desk: counting().Desk},
		{Name: "counting-computer", Desk: computer("dead C2").Desk},
		{Name: "not-agreed", Desk: at(whole(), tap.On(application.PlayOn, 0))},
		{Name: "over", Desk: counts(whole()).Desk},
		{Name: "games", Desk: at(Kept(), tap.On(gamedesk.GoGames, 0))},
		{Name: "replay", Desk: replay.Desk},
		{Name: "players", Desk: at(Kept(), tap.On(gamedesk.GoPlayers, 0))},
		{Name: "player", Desk: at(Kept(), tap.On(gamedesk.GoPlayers, 0), tap.On(gamedesk.OpenPlayer, 1))},
		{Name: "looks", Desk: at(sample.New(), tap.On(gamedesk.GoLooks, 0))},
	}
	for i := range lessons {
		of = append(of, Sample{Name: fmt.Sprintf("how-%d", i+1), Desk: at(sample.New(), tap.On(gamedesk.GoHow, 0), tap.On(gamedesk.Turn, i))})
	}

	changed := computer("dead C2")
	changed.Taps("B4")
	unfilled := fresh(open, board(small))
	unfilled.Taps("C2")
	bare := does(near(fresh(application.Large, board(large)), "S2"), tap.On(gamedesk.SetLook, contrast), tap.On(application.SetLetters, 1), tap.On(application.Closer, 0))
	return append(of,
		Sample{Name: "new-handicap", Desk: new(sample.New(), taps{tap.On(application.SetHandicap, 1), tap.On(application.SetFree, 0), tap.On(gamedesk.SeatGuest, 1)})},
		Sample{Name: "new-refused", Desk: new(sample.New(), who(1, 1))},
		Sample{Name: "pass", Desk: at(nine(25), tap.On(application.PassTurn, 0))},
		Sample{Name: "leave", Desk: at(nine(25), tap.On(application.LeaveOff, 0))},
		Sample{Name: "paused", Desk: at(clocks(int(application.Wood)), tap.On(gamedesk.Pause, 0))},
		Sample{Name: "changed", Desk: changed.Desk},
		Sample{Name: "open-points", Desk: unfilled.Desk},
		Sample{Name: "stuck", Desk: stuck.Desk},
		Sample{Name: "bare", Desk: bare.Desk},
		Sample{Name: "menu", Desk: nine(25).Desk, Menu: true},
		Sample{Name: "name", Desk: hand.Desk},
		Sample{Name: "name-typed", Desk: keys.Desk},
		Sample{Name: "front-first", Desk: sample.New().Desk},
	)
}

// clocks is a rated game with overtime: Black has lost two of five periods.
func clocks(look int) *sample.Kit {
	k := fresh(application.Medium, board(medium), rated)
	resigns(k)
	down := tap.On(application.SetBase, 0)
	starts(does(k, tap.On(gamedesk.SetLook, look)), "", board(medium), rated, taps{tap.On(application.SetClock, periods), down, down})
	for i, m := range strings.Fields(application.Medium)[:14] {
		if i == 1 {
			k.Passes(20 * time.Second)
		}
		k.Plays(m)
	}
	k.Passes(3*time.Minute + 70*time.Second)
	return k
}
