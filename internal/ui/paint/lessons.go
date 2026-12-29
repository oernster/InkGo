package paint

import (
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameroom"

	"inkgo/internal/application"
	"inkgo/internal/ui/look"
)

const looksTitle = "Boards and stones"

// looks is the page of looks with what else is chosen about a board.
func (p *Painter) looks(g *page, d *application.Desk) {
	const (
		wideCard, beside = 696, 496 // the room for a board on a card, where the words beside one begin
		largest, small   = 610, 420
		over, left       = 26, 26
		row, px, tall    = 1000, 38, 116
		rowUpright       = 1606
		apart            = 40
		note, notePx     = 24, 34
		noteStep, most   = 44, 3
	)
	v := d.Equipment()
	var of []gameroom.Look
	for _, l := range v.Looks {
		of = append(of, gameroom.Look(l))
	}
	g.Titled(looksTitle, application.Name, p.Mark)
	shown := application.Middle()
	gameroom.Looks(g, of, int(d.Look()), gameroom.Cards{Picture: wideCard, Beside: beside}, func(i int, r image.Rectangle) {
		k := gameroom.Pick(g.Wide, largest, small)
		at := image.Pt(r.Min.X+left, r.Min.Y+(r.Dy()-k)/2)
		if g.Wide {
			at = image.Pt((r.Min.X+r.Max.X-k)/2, r.Min.Y+over)
		}
		p.art.Board(g.Canvas, look.Placed{At: at, Side: k, Size: shown.Board.Size()}, application.Look(i), false, shown)
	})
	y, w := gameroom.Pick(g.Wide, row, rowUpright), g.W-2*margin
	half := (w - apart) / 2
	gameroom.Choose(g, rect(margin, y, half, tall), "The board as you play", v.Turns, px, gamedesk.SetTurning, 0)
	gameroom.Choose(g, rect(margin+half+apart, y, half, tall), "Letters and numbers", v.Letters, px, application.SetLetters, 0)
	const step = gameroom.RowDown + tall + 30 // from a row to what is under it
	g.Tell("Ring: the last stone played. Red cross: a dead stone. Every board and stone was drawn for InkGo.", margin, y+step+note, w, notePx, noteStep, most, canvas.Sans, canvas.Start)
	g.Along(p.Along(gamedesk.GoHome)...)
}

// lesson is a page of how to play. Its board has its letters whatever was chosen, since the words name points.
func (p *Painter) lesson(g *page, d *application.Desk) {
	l, at, pages := d.Lesson()
	p.Lesson(g, gameroom.Lesson{Title: l.Title, Says: l.Says, Under: l.Under, Draw: func(g *page, r image.Rectangle) {
		p.art.Board(g.Canvas, look.Placed{At: r.Min, Side: min(r.Dx(), r.Dy()), Size: l.Board.Size()}, p.look, true, l.Shown)
	}}, at, pages)
}
