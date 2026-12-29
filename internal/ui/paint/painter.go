// Package paint draws InkGo's pages in each layout. Every place, size and word is that of the approved drawings; what
// is the same in every board game's app is drawn by the shared gameroom.
package paint

import (
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameloop"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"inkgo/internal/application"
	"inkgo/internal/domain/goban"
	"inkgo/internal/ui/look"
)

type page = gameroom.Page

// Painter draws in one layout. One goroutine uses it, as it does the art and the fonts.
type Painter struct {
	*gameroom.Painter
	art     *look.Art
	look    application.Look // of the page being drawn
	letters bool             // at the edge of a board
}

// Painters are those of both layouts.
type Painters struct{ gameroom.Both[*Painter] }

// All that is beside a board on its side.
const panelX, panelW = 1640, 490

// New is the painters of an app that calls itself so.
func New(f *canvas.Fonts, art *look.Art, about screens.About) Painters {
	kit := gameroom.Kit{
		Name: application.Name, Motto: application.Motto, Mark: about.Mark, Left: panelX, Room: panelW, Tall: true,
		Tools: map[gamedesk.Act]gameroom.Tool{
			application.PassTurn:   {Sign: gamepage.Pass, Label: "Pass"},
			application.WithBeside: {Sign: gamepage.Cross, Label: "Those beside it too"},
		},
	}
	return Painters{gameroom.Pair(func(l surface.Layout) *Painter { return &Painter{Painter: gameroom.New(f, l, kit), art: art} })}
}

// Thinks answers what the computer is to do.
type Thinks = func(application.Job, func() bool) (application.Answer, error)

// App is what the run loop runs: the desk as it is drawn, with what looks for the computer's moves.
func (p Painters) App(d *application.Desk, think Thinks) gameloop.App[application.Job, application.Answer] {
	return gameloop.App[application.Job, application.Answer]{
		Desk: d, Job: d.Job, Think: think, Took: d.Took,
		Page: func(l surface.Layout) gameroom.Drawn { return p.For(l).Page(d) },
		Room: func(l surface.Layout) *gameroom.Painter { return p.For(l).Painter },
	}
}

// Page draws the page that is showing.
func (p *Painter) Page(d *application.Desk) gameroom.Drawn {
	const ratings = "Each board size has a rating of its own. Ratings are worked out on this tablet from its own games and mean nothing beyond it. " +
		"Games against the computer, with a guest, with a handicap or with help do not count."
	const figure = 150 // from one column of a player's tables to the next
	g := p.Begin()
	p.look, p.letters = d.Look(), d.Letters()
	note := d.Note()
	var box *writing.Box
	switch d.Page() {
	case gamedesk.Front:
		p.front(g, d)
	case gamedesk.New:
		p.setup(g, d.Setup())
	case gamedesk.Play, gamedesk.Trying, gamedesk.Replay:
		note = "" // the page has a place of its own for it
		p.table(g, d)
	case gamedesk.Games:
		gameroom.Games(p.Painter, g, d.Games(gameroom.GamesEach), func(g *page, r image.Rectangle, of gamedesk.Row[application.Set]) int {
			p.small(g, d.Shown(of.Game), r.Min, r.Dy())
			return r.Min.X + r.Dy()
		})
	case gamedesk.Players:
		p.Players(g, d.Everyone(gameroom.PlayersEach(g.Wide)), ratings)
	case gamedesk.Player:
		p.Player(g, d.Player(), figure)
	case gamedesk.Naming:
		box = p.Naming(g, d.Naming(), "Black", p.piece(g, goban.Black))
	case gamedesk.Looks:
		p.looks(g, d)
	case gamedesk.How:
		p.lesson(g, d)
	}
	return p.Ends(g, note, box)
}

// small draws a board as a picture of itself, k wide.
func (p *Painter) small(g *page, s application.Shown, at image.Point, k int) {
	s.Last = nil // too small to see
	p.art.Board(g.Canvas, look.Placed{At: at, Side: k, Size: s.Board.Size()}, p.look, false, s)
}

func (p *Painter) piece(g *page, side goban.Side) func(image.Rectangle) {
	return func(r image.Rectangle) { p.art.Stone(g.Canvas, r, p.look, side) }
}

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

const margin = gamepage.Margin
