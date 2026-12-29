package paint

import (
	"image"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/theme"

	"inkgo/internal/application"
	"inkgo/internal/domain/goban"
	"inkgo/internal/ui/look"
)

// boardTop is where the board begins on a page upright, under the two players and what is said. On its side it has
// the left of the page, the whole of its height.
const boardTop = 200

// table draws a game: the board as wide as the page is short, all else beside it or over it and under it.
func (p *Painter) table(g *page, d *application.Desk) {
	v := d.Table()
	seat := func(g *page, r image.Rectangle, i int) {
		s := gameroom.Plate(v.Plates[i])
		if !g.Wide && s.More != "" { // the score in a line, where there is no room for it in full
			s.Under = s.More
			if v.Counting {
				s.Tag, s.Strong = "", false
			}
		}
		s.More = ""
		g.Seat(r, s, p.piece(g, goban.Sides[i]))
	}
	if v.Covered {
		p.Paused(g, v.Table, seat)
		return
	}
	at := gameroom.Pick(g.Wide, image.Point{}, image.Pt(0, boardTop))
	p.board(g, v, at)
	along := p.Along(v.Tools...)
	if !g.Wide && v.Counting && v.Sums != nil {
		p.counting(g, v, seat, along)
		return
	}
	if g.Wide {
		v.Info, v.Said, v.Key, v.Beside = v.Narrow.Info, v.Narrow.Said, v.Narrow.Key, ""
	}
	from, to := p.Table(g, v.Table, seat, along)
	if g.Wide && v.Sums != nil {
		p.sums(g, *v.Sums, from, to)
	}
}

// board draws the board with what a tap on it means.
func (p *Painter) board(g *page, v application.Table, at image.Point) {
	b := look.Placed{At: at, Side: look.Full, Size: v.Board.Size(), Part: v.Part}
	p.art.Board(g.Canvas, b, p.look, p.letters, v.Shown)
	if v.Live {
		points(g, b, v)
	}
}

// close is how far from a point a tap can only mean that point, in parts of the way to the next (FR-041).
const close = 0.375

// points has each point answer. One that a tap may play at once does so close to it alone; a tap farther off shows
// the stone there first. While the score is agreed only the stones answer.
func points(g *page, b look.Placed, v application.Table) {
	around := func(m [2]float64, by float64) image.Rectangle {
		at := func(v float64) int { return int(math.Round(v)) }
		return image.Rect(at(m[0]-by), at(m[1]-by), at(m[0]+by), at(m[1]+by))
	}
	for i, p := range v.Board.Points() {
		if !b.Has(p) || v.Counting && v.Board.At(p) == goban.None {
			continue
		}
		m := b.Middle(p)
		if v.Exact {
			g.Spot(around(m, b.Pitch()*close), application.Point, i)
		}
		g.Spot(around(m, b.Pitch()/2), application.Near, i)
	}
}

// counting is all but the board of a page upright on which the score is agreed: two lines of words under the board
// over the buttons.
func (p *Painter) counting(g *page, v application.Table, seat gameroom.Seater, along []gameroom.Tool) {
	const (
		top, high, wide, apart = 14, 136, 762, 778
		said, saidPx           = 194, 40
		key, keyPx             = 1854, 32
		beside, besidePx       = 1896, 34
		button, buttonH, px    = 1912, 92, 40
		gap                    = 16
	)
	for i := range v.Plates {
		seat(g, rect(margin+i*apart, top, wide, high), i)
	}
	line := func(s string, y, px int, st canvas.Style) {
		g.Fit(s, g.W/2, y, gameroom.Upright, px, gamepage.Label, st, theme.Black, canvas.Middle)
	}
	line(v.Said, said, saidPx, canvas.SansBold)
	line(v.Key, key, keyPx, canvas.Sans)
	line(v.Beside, beside, besidePx, canvas.Sans)
	for i, b := range v.Buttons {
		g.Button(gamepage.Across(rect(margin, button, gameroom.Upright, buttonH), len(v.Buttons), i, gap), b.Label, b.Strong, px, b.Act, b.At)
	}
	if v.Sums.More {
		along = append(along, p.Along(application.WithBeside)...)
	}
	g.Along(along...)
}

// sums sets a score out in full in what is left of the column beside the board. Under a long question its rows are
// closer together; the note under them is left out where there is no room for it still.
func (p *Painter) sums(g *page, s application.Sums, from, to int) {
	const (
		over, wide, close, px, up, in, second = 6, 46, 38, 34, 11, 14, 146
		edge, thin, thick                     = 3, 2, 5
		note, notePx, noteStep, most          = 42, 32, 40, 2
		button, buttonPx, buttonOver          = gamepage.Target, 34, 5
	)
	x, y := p.Left, from-over
	rows := append(append([][3]string{{"", goban.Black.Name(), goban.White.Name()}}, s.Rows...), [3]string{"For nobody", "", s.Nobody})
	under := note + noteStep*(most-1)
	if s.More {
		under = buttonOver + button
	}
	row := min(wide, max(close, (to-y-under)/len(rows)))
	drop := row - up
	g.Panel(rect(x, y, p.Room, row*len(rows)), 0, edge, theme.White, theme.Black)
	together := len(s.Rows)
	for i, r := range rows {
		top, st := y+i*row, canvas.Sans
		if i == 0 || i == together {
			st = canvas.SansBold
		}
		switch i {
		case 0:
		case together:
			g.Rule(x, x+p.Room, top, thick, theme.Black)
		default:
			g.Rule(x+edge, x+p.Room-edge, top, thin, theme.Grey)
		}
		g.Say(r[0], x+in, top+drop, p.Room, px, st, canvas.Start)
		g.Say(r[1], x+p.Room-second, top+drop, second, px, st, canvas.End)
		g.Say(r[2], x+p.Room-in, top+drop, second, px, st, canvas.End)
	}
	y += row * len(rows)
	switch {
	case s.More:
		t := p.Along(application.WithBeside)[0]
		g.Button(rect(x, y+buttonOver, p.Room, button), t.Label, false, buttonPx, t.Act, 0)
		y += buttonOver + button
	case y+under <= to:
		y = g.Tell(s.Note, x, y+note, p.Room, notePx, noteStep, most, canvas.Sans, canvas.Start) - noteStep
	}
	if y > to {
		g.Cut = append(g.Cut, "the score beside the board")
	}
}
