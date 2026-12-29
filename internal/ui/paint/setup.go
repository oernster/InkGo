package paint

import (
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/theme"

	"inkgo/internal/application"
	"inkgo/internal/domain/goban"
)

// Sizes on the page of a new game.
const (
	setupTop  = 160
	underTall = 124 // of buttons with a second line
	underStep = 210 // from such a row to the next
	dialRow   = 262 // the same of the row with the handicap and its words
	timePx    = 36
)

// strengths is said under the levels of the computer.
const strengths = "Strengths are approximate. They are no kyu or dan grades."

// setup is the page of a new game. On its side it has two columns, upright one after the other.
func (p *Painter) setup(g *page, v application.SetupView) {
	g.Titled("New game", application.Name, p.Mark)
	x, w := margin, g.W-2*margin
	col := gameroom.Pick(g.Wide, (w-margin)/2, w)
	right := gameroom.Pick(g.Wide, x+col+margin, x)
	overtime := v.Clock.Count.Value != ""
	air := gameroom.Pick(g.Wide, gameroom.Pick(overtime, 4, 34), 40)
	if !g.Wide && (overtime || v.Seats[0].Levels != nil || v.Seats[1].Levels != nil) {
		air = 8
	}

	who := func(x, y, seat int) int {
		return y + gameroom.Who(g, image.Pt(x, y), col, v.Seats[seat], seat, strengths, p.piece(g, goban.Sides[seat]))
	}
	first := who(x, setupTop, 0)
	second := who(right, gameroom.Pick(g.Wide, setupTop, first), 1)
	y := max(first, second) + air

	gameroom.Choose(g, rect(x, y, col, underTall), "Board", v.Sizes, 42, application.SetSize, 0)
	colours := gameroom.Pick(g.Wide, y, y+underStep+air)
	gameroom.Choose(g, rect(right, colours, col, gameroom.RowTall), "Colours", v.Colours, 38, application.SetLot, 0)
	y = gameroom.Pick(g.Wide, y+underStep, colours+gameroom.RowStep) + air

	p.start(g, v, x, y, col)

	half := gameroom.Pick(g.Wide, col, (w-margin)/2)
	taps, beside := image.Pt(right, y), right
	if !g.Wide {
		taps, beside = image.Pt(x, y+dialRow+air), x+half+margin
	}
	gameroom.Choose(g, rect(taps.X, taps.Y, half, underTall), "Placing a stone", v.Taps, 40, application.SetTaps, 0)
	y += dialRow + air
	p.kind(g, v, beside, y, half)
	low := y + underStep
	if !g.Wide {
		y = low + air
	}

	gameroom.Choose(g, rect(x, y, col, underTall), "Clock", v.Clock.Kinds, 36, application.SetClock, 0)
	about, room := image.Pt(right, low+40), half
	if !g.Wide {
		about, room = image.Pt(650, y+underStep+14), 930
	}
	low = max(low, p.times(g, v.Clock, x, y+underStep, about, room))
	const rulesDown, rulesPx, startUp = 34, 34, 126
	g.Fit("Rules: area counting, Tromp-Taylor rules. How to play explains them.", x, low+rulesDown, w, rulesPx, gamepage.Label, canvas.Sans, theme.Black, canvas.Start)
	if low+rulesDown > g.H-gamepage.Foot-startUp {
		g.Cut = append(g.Cut, "the page of a new game is too full")
	}
	if v.Stands != "" {
		gameroom.Stands(g, v.Stands)
	} else {
		gameroom.Start(g, "Start", gamedesk.Start)
	}
	g.Along(p.Along(gamedesk.GoHome)...)
}

// start is what the board begins with and what makes up for it.
func (p *Painter) start(g *page, v application.SetupView, x, y, col int) {
	const says, px, step, most, tick, tall = 186, 30, 38, 3, 156, 96
	komi := x + gameroom.Pick(g.Wide, col/2, 780)
	gameroom.Label(g, x, y, komi-x, "Handicap for Black")
	dial(g, x, y+gameroom.RowDown, dialWide, v.Handicap, application.SetHandicap)
	gameroom.Label(g, komi, y, col/2, "Komi for White")
	dial(g, komi, y+gameroom.RowDown, dialWide, v.Komi, application.SetKomi)
	if v.Handicapped {
		gameroom.Tick(g, rect(x, y+tick, col, tall), "Black puts the handicap stones where they like", v.Free, application.SetFree, 0)
		return
	}
	g.Tell("Handicap: stones Black has on the board at the start. Komi: points added to White's score, since Black moves first.", x, y+says, col, px, step, most, canvas.Sans, canvas.Start)
}

// kind is whether a game counts for the ratings, else why it cannot.
func (p *Painter) kind(g *page, v application.SetupView, x, y, w int) {
	const name, px, gap, down, step, most = "Kind of game", 40, 14, 92, 42, 3
	if v.Casual == "" {
		gameroom.Choose(g, rect(x, y, w, underTall), name, v.Kinds, px, application.SetRated, 0)
		return
	}
	button := (w - gap) / 2
	gameroom.Choose(g, rect(x, y, button, underTall), name, v.Kinds, px, application.SetRated, 0)
	g.Tell(v.Casual, x+button+gap+gap, y+down, w-button-2*gap, gamepage.Said, step, most, canvas.Sans, canvas.Start)
}

// times are how long the clock chosen is, with an arrow each way; also how it runs, said at about. It answers where
// they end.
func (p *Painter) times(g *page, v application.ClockView, x, y int, about image.Point, room int) int {
	const (
		first, up, down  = 190, 22, 36
		second           = 104
		cross, extra     = 646, 690 // the places of the length of a period with what is said before it
		narrow           = 160
		step, most, last = 44, 3, 92
	)
	if v.Base.Value == "" {
		return y
	}
	g.Tell(v.About, about.X, about.Y, room, gamepage.Said, step, most, canvas.Sans, canvas.Start)
	say := func(s string, x, y int) { g.Say(s, x, y+down, first, timePx, canvas.Sans, canvas.Start) }
	say("Each has", x, y)
	dial(g, x+first, y-up, dialWide, v.Base, application.SetBase)
	if v.Extra.Value == "" {
		return y + last
	}
	y += second
	if v.Count.Value == "" {
		say("adding", x, y)
		dial(g, x+first, y-up, dialWide, v.Extra, application.SetExtra)
		return y + last
	}
	say("then", x, y)
	dial(g, x+first, y-up, dialWide, v.Count, application.SetCount)
	say("x", cross, y)
	dial(g, extra, y-up, narrow, v.Extra, application.SetExtra)
	return y + last
}

// dialWide is the room for a value between its arrows.
const dialWide = 190

// dial is a value with an arrow each way, wider than the shared one so that "10 min" stands clear of both.
func dial(g *page, x, y, room int, d gamedesk.Dial, act gamedesk.Act) {
	const arrow, tall, px, drop = 96, 92, 40, 60
	g.Step(rect(x, y, arrow, tall), -1, false, d.Down, act, 0)
	g.Fit(d.Value, x+arrow+room/2, y+drop, room, px, gamepage.Said, canvas.SansBold, theme.Black, canvas.Middle)
	g.Step(rect(x+arrow+room, y, arrow, tall), 1, false, d.Up, act, 1)
}
