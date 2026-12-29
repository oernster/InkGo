package look

import (
	"image"
	"math"
	"strconv"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"

	"inkgo/internal/application"
	"inkgo/internal/domain/goban"
)

// Full is a side of the board on a game's page: the short side of the page (FR-040).
const Full = 1620

// grid is how a board of so many points each way is laid out at its full size: from one line to the next, from the
// edge to the first and how large a stone is.
type grid struct{ pitch, first, stone float64 }

var grids = map[goban.Size]grid{9: {168, 138, 160}, 13: {116, 114, 110}, goban.Largest: {80, 90, 76}}

// Placed is where a board is drawn: its upper left corner and its side. Part is the left foot of the part of it that
// is drawn alone, larger.
type Placed struct {
	At   image.Point
	Side int
	Size goban.Size
	Part *goban.Point
}

func (b Placed) scale() float64 { return float64(b.Side) / Full }

// many is how many points show each way with the first of them.
func (b Placed) many() (int, goban.Point) {
	if b.Part != nil {
		return application.Across, *b.Part
	}
	return int(b.Size), goban.Point{}
}

func (b Placed) grid() grid {
	many, _ := b.many()
	g, s := grids[goban.Size(many)], b.scale()
	return grid{g.pitch * s, g.first * s, g.stone * s}
}

// Pitch is how far apart its points are.
func (b Placed) Pitch() float64 { return b.grid().pitch }

// Middle is where a point lies.
func (b Placed) Middle(p goban.Point) [2]float64 {
	g := b.grid()
	_, from := b.many()
	return [2]float64{
		float64(b.At.X) + g.first + float64(p.Column-from.Column)*g.pitch,
		float64(b.At.Y+b.Side) - g.first - float64(p.Row-from.Row)*g.pitch,
	}
}

// Has reports whether a point is on what is drawn.
func (b Placed) Has(p goban.Point) bool {
	many, from := b.many()
	return p.Column >= from.Column && p.Column < from.Column+many && p.Row >= from.Row && p.Row < from.Row+many
}

// lines draws the ground with its lines, its dots and the letters and numbers at its edge.
func (a *Art) lines(c canvas.Canvas, b Placed, look application.Look, letters bool) {
	const runsOn, dot, leastDot = 0.38, 8, 2.5
	c.Picture(a.ground(look, b.Side), image.Rect(0, 0, b.Side, b.Side).Add(b.At))
	many, from := b.many()
	g, s := b.grid(), b.scale()
	width := 2.5
	if look == application.HighContrast {
		width = 3
	}
	width = max(1, width*min(1, s*1.15))
	// a part runs on past its edge where the board does
	more := func(on bool) float64 {
		if on {
			return g.pitch * runsOn
		}
		return 0
	}
	last := goban.Point{Column: from.Column + many - 1, Row: from.Row + many - 1}
	low, high := b.Middle(from), b.Middle(last)
	left, right := low[0]-more(from.Column > 0), high[0]+more(last.Column < int(b.Size)-1)
	foot, top := low[1]+more(from.Row > 0), high[1]-more(last.Row < int(b.Size)-1)
	for i := range many {
		m := b.Middle(goban.Point{Column: from.Column + i, Row: from.Row + i})
		c.Line(left, m[1], right, m[1], width, theme.Black)
		c.Line(m[0], foot, m[0], top, width, theme.Black)
	}
	for _, p := range b.Size.Stars() {
		if b.Has(p) {
			m := b.Middle(p)
			c.Disc(m[0], m[1], max(leastDot, dot*s), theme.Black)
		}
	}
	if letters && s >= leastLettered(many) {
		names(c, b, many, from)
	}
}

// leastLettered is the scale from which on there is room for letters at the edge.
func leastLettered(many int) float64 {
	if many == int(goban.Largest) {
		return 0.95
	}
	return 0.7
}

// names draws the letters and numbers at the edge.
func names(c canvas.Canvas, b Placed, many int, from goban.Point) {
	const px, drop, broad, narrow = 30, 11, 27, 26
	band := narrow * b.scale()
	if many == int(goban.Largest) {
		band = broad * b.scale()
	}
	near := round(band)
	say := func(s string, x, y int) {
		c.StyledText(s, x, y+drop, px, canvas.SansBold, theme.Black, canvas.Middle)
	}
	for i := range many {
		p := goban.Point{Column: from.Column + i, Row: from.Row + i}
		m := b.Middle(p)
		for _, at := range []int{near, b.Side - near} {
			say(goban.Letter(p.Column), round(m[0]), b.At.Y+at)
			say(strconv.Itoa(p.Row+1), b.At.X+at, round(m[1]))
		}
	}
}

func round(v float64) int { return int(math.Round(v)) }

// Board draws a board with its stones and its marks. letters is whether it has letters and numbers at its edge,
// where there is room.
func (a *Art) Board(c canvas.Canvas, b Placed, look application.Look, letters bool, s application.Shown) {
	look = a.can(look)
	if b.Part == nil {
		img := a.lined(b, look, letters)
		c.Picture(img, img.Rect.Add(b.At))
	} else {
		a.lines(c, b, look, letters)
	}
	m := marker{Canvas: c, b: b, grid: b.grid(), on: s.Board}
	if s.Seen != nil {
		m.guides(*s.Seen)
	}
	px := round(m.stone / (2 * radius))
	for _, p := range s.Board.Points() {
		if side := s.Board.At(p); side != goban.None && b.Has(p) {
			a.put(c, b.Middle(p), a.stone(look, side, px))
		}
	}
	if s.Seen != nil && b.Has(*s.Seen) && s.Board.At(*s.Seen) == goban.None {
		const smaller = 0.62
		m.under(*s.Seen)
		a.put(c, b.Middle(*s.Seen), a.stone(look, s.Turn, round(float64(px)*smaller)))
	}
	m.marks(s)
}

// CornerPoints is how many points each way a Corner has.
const CornerPoints = 3

// Corner draws a piece of a board for a sign: three points each way in a square, with stones on some and a blue ring
// where one would go. The first point is at the left foot.
func (a *Art) Corner(c canvas.Canvas, at image.Point, side int, look application.Look, on map[goban.Point]goban.Side, wanted *goban.Point) {
	const first, apart, large, line, ring, edge = 0.2, 0.3, 0.28, 3, 0.07, 6
	look = a.can(look)
	c.Picture(a.ground(look, side), image.Rect(0, 0, side, side).Add(at))
	k := float64(side)
	middle := func(p goban.Point) [2]float64 {
		return [2]float64{float64(at.X) + (first+apart*float64(p.Column))*k, float64(at.Y) + (1-first-apart*float64(p.Row))*k}
	}
	low, high := middle(goban.Point{}), middle(goban.Point{Column: CornerPoints - 1, Row: CornerPoints - 1})
	for i := range CornerPoints {
		m := middle(goban.Point{Column: i, Row: i})
		c.Line(low[0], m[1], high[0], m[1], line, theme.Black)
		c.Line(m[0], low[1], m[0], high[1], line, theme.Black)
	}
	for p, of := range on {
		a.put(c, middle(p), a.stone(look, of, round(large*k/(2*radius))))
	}
	if wanted != nil {
		m := middle(*wanted)
		c.Ring(m[0], m[1], k*ring, edge, theme.Blue)
	}
}
