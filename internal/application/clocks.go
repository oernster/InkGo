package application

import (
	"fmt"
	"slices"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/gameclock"
)

// timing is a clock that is offered: what it is called, what is said under that and the time it is first offered
// with. Counts are how many periods there may be, else how many stones a stretch of time has; Extras the lengths to
// choose from. About says how it runs.
type timing struct {
	name, under string
	first       gameclock.Setting
	counts      []int
	extras      []time.Duration
	about       string
}

// The times to choose from: in all, for a period, for a stretch of several stones and what a move adds.
var (
	inAll     = []time.Duration{time.Minute, 2 * time.Minute, 3 * time.Minute, 5 * time.Minute, 10 * time.Minute, 15 * time.Minute, 20 * time.Minute, 30 * time.Minute, 45 * time.Minute, time.Hour, 90 * time.Minute, 2 * time.Hour}
	periods   = []time.Duration{10 * time.Second, 15 * time.Second, 20 * time.Second, 30 * time.Second, 45 * time.Second, time.Minute}
	stretches = []time.Duration{time.Minute, 2 * time.Minute, 3 * time.Minute, 5 * time.Minute, 10 * time.Minute}
	additions = []time.Duration{2 * time.Second, 3 * time.Second, 5 * time.Second, 10 * time.Second, 15 * time.Second, 20 * time.Second, 30 * time.Second}
)

// timings are the clocks in the order they are offered (FR-066).
var timings = []timing{
	{name: "None", under: "no clock"},
	{name: "Fixed", under: "one time", first: gameclock.Setting{Kind: gameclock.Total, Base: 20 * time.Minute},
		about: "One time for the whole game. Whoever uses all of it loses."},
	{name: "Japanese", under: "periods", first: gameclock.Setting{Kind: gameclock.Periods, Base: 10 * time.Minute, Extra: 30 * time.Second, Count: 5},
		counts: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, extras: periods,
		about: "Main time first, then periods. A move made within a period keeps it; a period used up is lost."},
	{name: "Canadian", under: "by stones", first: gameclock.Setting{Kind: gameclock.Stretches, Base: 10 * time.Minute, Extra: 5 * time.Minute, Count: 10},
		counts: []int{5, 10, 15, 20, 25}, extras: stretches,
		about: "Main time first, then so many stones within a time. Once they are played, that time starts afresh."},
	{name: "Added", under: "each move", first: gameclock.Setting{Kind: gameclock.Increment, Base: 10 * time.Minute, Extra: 5 * time.Second},
		extras: additions, about: "Each move and each pass adds this time to what is left."},
}

// timed is the timing of a clock and which of them it is.
func timed(c gameclock.Setting) (timing, int) {
	i := slices.IndexFunc(timings, func(t timing) bool { return t.first.Kind == c.Kind })
	return timings[max(0, i)], i
}

// soundClock reports whether a clock is one this app could have chosen.
func soundClock(c gameclock.Setting) bool {
	t, i := timed(c)
	if i <= 0 {
		return c == gameclock.Setting{}
	}
	counts := c.Count == 0 && t.counts == nil || slices.Contains(t.counts, c.Count)
	extras := c.Extra == 0 && t.extras == nil || slices.Contains(t.extras, c.Extra)
	return slices.Contains(inAll, c.Base) && counts && extras && !c.Ahead
}

// next is the value beside one in a ladder of them, up or down; the same one at its end.
func next(ladder []int, from int, up bool) int {
	at := slices.Index(ladder, from)
	if up {
		return ladder[min(at+1, len(ladder)-1)]
	}
	return ladder[max(at-1, 0)]
}

// clocks answers a tap on the clock of a new game.
func (s *Setup) clocks(a gamedesk.Act, at int) {
	of, _ := timed(s.Clock)
	switch a {
	case SetClock:
		s.Clock = timings[at].first
	case SetBase:
		s.Clock.Base = gameclock.Step(inAll, s.Clock.Base, at == 1)
	case SetCount:
		s.Clock.Count = next(of.counts, s.Clock.Count, at == 1)
	case SetExtra:
		s.Clock.Extra = gameclock.Step(of.extras, s.Clock.Extra, at == 1)
	}
}

// ClockView is the clock of a new game as it is chosen. A dial without a value is none.
type ClockView struct {
	Kinds              []gamedesk.Choice
	Base, Count, Extra gamedesk.Dial
	About              string
}

func (s *Setup) clock() ClockView {
	of, at := timed(s.Clock)
	v := ClockView{About: of.about}
	for i, t := range timings {
		v.Kinds = append(v.Kinds, gamedesk.Choice{Name: gamedesk.Said(t.name), Under: t.under, On: i == at})
	}
	if c := s.Clock; c.Timed() {
		v.Base = gamedesk.Dialled(inAll, c.Base)
		if of.counts != nil {
			v.Count = gamedesk.Dial{Value: fmt.Sprint(c.Count), Down: next(of.counts, c.Count, false) != c.Count, Up: next(of.counts, c.Count, true) != c.Count}
		}
		if of.extras != nil {
			v.Extra = gamedesk.Dialled(of.extras, c.Extra)
		}
	}
	return v
}

// lag is what a clock on this tablet shows less than it knows.
const lag = "Clocks lag by up to 10 s."

// runs says beside a board how its clock runs once the main time is over.
func runs(c gameclock.Setting) string {
	switch c.Kind {
	case gameclock.Periods:
		return fmt.Sprintf("Overtime: %s of %s; one used up is lost. %s", gamedesk.Many(c.Count, "period"), gameclock.Said(c.Extra), lag)
	case gameclock.Stretches:
		return fmt.Sprintf("Overtime: %d stones in %s each time. %s", c.Count, gameclock.Said(c.Extra), lag)
	case gameclock.Increment:
		return fmt.Sprintf("Each move adds %s. %s", gameclock.Said(c.Extra), lag)
	}
	return lag
}

// overtime is what a seat with so much time has of its overtime; empty while its main time runs.
func overtime(g Game, at int, left time.Duration) string {
	_, periods := g.Clock.Parts(left)
	switch {
	case periods == 0:
		return ""
	case g.Clock.Kind == gameclock.Periods:
		return gamedesk.Many(periods, "period")
	}
	made := 0
	if g.Made != nil {
		made = g.Made[at]
	}
	return gamedesk.Many(g.Clock.Count-made, "stone") + " to play"
}
