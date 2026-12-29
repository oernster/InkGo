package paint

import (
	"image"
	"strings"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/gameroom"

	"inkgo/internal/application"
	"inkgo/internal/domain/goban"
	"inkgo/internal/ui/look"
)

// front is the first page: the game to go on with, else a new one, beside the ways to the others.
func (p *Painter) front(g *page, d *application.Desk) {
	v, act := d.Front(), gamedesk.GoNew
	if v.Open != nil {
		act = gamedesk.GoOn
	}
	who := "two people at one tablet"
	if d.Opponent() {
		who = "two people or the computer"
	}
	r := p.Front(g, act, gameroom.Tiles(v,
		gameroom.Tile{Under: who, Mark: p.newMark}, gameroom.Tile{Mark: p.gamesMark}, gameroom.Tile{Mark: p.playersMark},
		gameroom.Tile{Name: looksTitle, Under: "3 looks", Mark: p.looksMark}, gameroom.Tile{Under: "12 short pages", Mark: p.howMark}))
	if v.Open == nil {
		gameroom.Panel(g, r, "New game", p.middle(g, application.Shown{Board: goban.New(goban.Sizes[0])}), []ink.Words{gamedesk.Said(strings.ToUpper(who[:1]) + who[1:])})
		return
	}
	lines := [][]ink.Words{v.Open.Who}
	for _, s := range append(v.Turn, v.More) {
		if s != "" {
			lines = append(lines, []ink.Words{gamedesk.Said(s)})
		}
	}
	gameroom.Panel(g, r, "Continue", p.middle(g, d.Shown(v.Open.Game)), lines...)
}

// middle draws a board as large as it goes in the middle of a room.
func (p *Painter) middle(g *page, s application.Shown) func(image.Rectangle) {
	return func(r image.Rectangle) {
		k := min(r.Dx(), r.Dy())
		at := r.Min.Add(image.Pt((r.Dx()-k)/2, (r.Dy()-k)/2))
		p.art.Board(g.Canvas, look.Placed{At: at, Side: k, Size: s.Board.Size()}, p.look, false, s)
	}
}

// The pictures over the names on the front page, each in a place of its own.

func (p *Painter) newMark(g *page, r image.Rectangle) {
	const row = 5
	gameroom.InRow(r, row, func(i int, at image.Rectangle) {
		p.art.Stone(g.Canvas, at, p.look, goban.Sides[i%len(goban.Sides)])
	})
}

func (p *Painter) gamesMark(g *page, r image.Rectangle) {
	of := application.Pictured()
	gameroom.InRow(r, len(of), func(i int, at image.Rectangle) { p.small(g, of[i], at.Min, at.Dx()) })
}

func (p *Painter) playersMark(g *page, r image.Rectangle) {
	gameroom.PlayersMark(g, r, func(i int, at image.Rectangle) { p.art.Stone(g.Canvas, at, p.look, goban.Sides[i]) })
}

func (p *Painter) looksMark(g *page, r image.Rectangle) {
	gameroom.InRow(r, int(application.Looks), func(i int, at image.Rectangle) {
		p.art.Corner(g.Canvas, at.Min, at.Dx(), application.Look(i), map[goban.Point]goban.Side{
			{}: goban.Black, {Column: 1, Row: 1}: goban.White, {Column: 2, Row: 1}: goban.Black, {Column: 1, Row: 2}: goban.Black, {Column: 2, Row: 2}: goban.White,
		}, nil)
	})
}

// howMark is a white stone about to lose its last liberty.
func (p *Painter) howMark(g *page, r image.Rectangle) {
	k := min(r.Dy(), r.Dx()/2)
	at := image.Pt((r.Min.X+r.Max.X-k)/2, r.Min.Y+(r.Dy()-k)/2)
	p.art.Corner(g.Canvas, at, k, p.look, map[goban.Point]goban.Side{
		{Column: 1, Row: 1}: goban.White, {Row: 1}: goban.Black, {Column: 1, Row: 2}: goban.Black, {Column: 2, Row: 1}: goban.Black,
	}, &goban.Point{Column: 1})
}
