package look

import (
	"image/color"
	"math"
	"strconv"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"

	"inkgo/internal/application"
	"inkgo/internal/domain/goban"
)

// marker draws what is said about points: each mark has a shape of its own, so that no colour is needed to read it.
type marker struct {
	canvas.Canvas
	b Placed
	grid
	on goban.Board
}

// guides are two lines through a point from edge to edge.
func (m marker) guides(p goban.Point) {
	const from, thin, wide = 0.62, 7, 9 // from: how much of the way to the first line is left free
	width := float64(wide)
	if many, _ := m.b.many(); many == int(goban.Largest) {
		width = thin
	}
	at, near, side := m.b.Middle(p), m.first*from, float64(m.b.Side)
	x, y := float64(m.b.At.X), float64(m.b.At.Y)
	if at[1] > y && at[1] < y+side {
		m.Line(x+near, at[1], x+side-near, at[1], width, theme.Blue)
	}
	if at[0] > x && at[0] < x+side {
		m.Line(at[0], y+near, at[0], y+side-near, width, theme.Blue)
	}
}

// under is the ground of a stone that is not on the board yet.
func (m marker) under(p goban.Point) {
	m.dot(p, m.stone/2, max(6, m.stone*0.07), theme.White, theme.Blue)
}

// against is the colour that shows on the stone of a point.
func (m marker) against(p goban.Point) color.Color {
	if m.on.At(p) == goban.Black {
		return theme.White
	}
	return theme.Black
}

// square is one about a point, so far each way, with an edge.
func (m marker) square(p goban.Point, half, edge float64, fill, line color.Color) {
	at := m.b.Middle(p)
	r := canvas.Bounds([][2]float64{{math.Round(at[0] - half), math.Round(at[1] - half)}, {math.Round(at[0] + half), math.Round(at[1] + half)}})
	m.Fill(r, line)
	m.Fill(r.Inset(round(edge)), fill)
}

// dot is a disc about a point with an edge.
func (m marker) dot(p goban.Point, r, edge float64, fill, line color.Color) {
	at := m.b.Middle(p)
	m.Disc(at[0], at[1], r, line)
	m.Disc(at[0], at[1], r-edge, fill)
}

// marks draws all there are, over the stones.
func (m marker) marks(s application.Shown) {
	if s.Last != nil && m.b.Has(*s.Last) {
		at := m.b.Middle(*s.Last)
		m.Ring(at[0], at[1], m.stone*0.25, max(2, m.stone*0.07), m.against(*s.Last))
	}
	if s.Closed != nil && m.b.Has(*s.Closed) {
		m.square(*s.Closed, m.stone*0.26, 7, theme.White, theme.Black)
	}
	for i, p := range s.Tried {
		if m.b.Has(p) {
			at := m.b.Middle(p)
			m.StyledText(strconv.Itoa(i+1), round(at[0]), round(at[1]+m.stone*0.17), round(m.stone*0.46), canvas.SansBold, m.against(p), canvas.Middle)
		}
	}
	if s.Score != nil {
		m.owners(s)
	}
	for _, p := range s.Dead {
		m.cross(p)
	}
	r := m.pitch * 0.16
	if len(s.Free) == 1 {
		r = m.pitch * 0.2
	}
	for _, p := range s.Free {
		at := m.b.Middle(p)
		m.Ring(at[0], at[1], r, 9, theme.Blue)
	}
}

// owners marks whose every empty point is: a square of the colour of its side, a yellow dot for nobody's.
func (m marker) owners(s application.Shown) {
	for _, p := range s.Board.Points() {
		if s.Board.At(p) != goban.None {
			continue
		}
		switch owner, half, edge := s.Score.Owner(p), m.pitch*0.13, max(2, m.pitch*0.03); {
		case owner == goban.None:
			m.dot(p, m.pitch*0.17, max(3, m.pitch*0.05), theme.Yellow, theme.Black)
		case s.Neutral:
		case owner == goban.Black:
			m.square(p, half, edge, theme.Black, theme.White)
		default:
			m.square(p, half, edge, theme.White, theme.Black)
		}
	}
}

// cross goes over a dead stone, red on white so that it shows on either colour.
func (m marker) cross(p goban.Point) {
	const arm, broad, slim = 0.3, 0.2, 0.11
	at, h := m.b.Middle(p), m.stone*arm
	beam := func(up, width float64, col color.Color) {
		n := width / 2 / math.Sqrt2 // its ends are square
		m.Polygon([][2]float64{
			{at[0] - h + up*n, at[1] - up*h - n}, {at[0] + h + up*n, at[1] + up*h - n},
			{at[0] + h - up*n, at[1] + up*h + n}, {at[0] - h - up*n, at[1] - up*h + n},
		}, col)
	}
	for _, up := range []float64{-1, 1} {
		beam(up, m.stone*broad, theme.White)
	}
	for _, up := range []float64{-1, 1} {
		beam(up, m.stone*slim, theme.Red)
	}
}
