package application

import (
	"strings"

	"inkgo/internal/domain/area"
	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// LessonView is a page of how to play: what is so, with a board that shows it and what is said about that.
type LessonView struct {
	Title, Says, Under string
	Shown
}

// lesson is one with the way its board is come to.
type lesson struct {
	title, says, under string
	shown              func() Shown
}

// The positions of the lessons that are shown nowhere else: games by their moves, else a drawing.
const (
	free  = "E5 E6 C3 G4 C4 J9 G7 J8 H7"
	takes = "D6 D5 E6 E5 C5 J1 F5 J2 D4 J3"
	seki  = `
		. . X O . . . . .
		. . X O . . . . .
		. . X O . . . . .
		. . X O . . . . .
		. . X O . . . . .
		X X X O O . . . .
		X O O X O . . . .
		X O . X O . . . .
		X O . X O . . . .`
	mostOf = 32 // moves of the whole game that lead to its middle
)

// told are the lessons (FR-106 and FR-107).
var told = []lesson{
	{"The board",
		"Two players take turns, Black first. Each turn puts one stone on a point: a crossing of two lines. Stones never move. Whoever holds more of the board at the end wins.",
		"Black C7, White G3, Black G7, White C3. The dots only help the eye.",
		func() Shown { return Shown{Board: after("C7 G3 G7 C3").Board()} }},
	{"Liberties",
		"The empty points beside a stone are its liberties. Stones of one colour joined side by side share theirs. Slanting neighbours are not joined.",
		"Blue rings: liberties. The black stones C3 and C4 share 6. The stone E5 has 3, since White is on E6.",
		func() Shown {
			s := Shown{Board: after(free).Board()}
			for _, p := range points("C3 E5") {
				_, rings := s.Board.Joined(p)
				s.Free = append(s.Free, rings...)
			}
			return s
		}},
	{"Taking stones",
		"Fill the last liberty of the other side's stones and they come off the board. A joined string is taken as a whole.",
		"Black to move. A stone on the blue ring, E4, takes D5 and E5 together.",
		func() Shown { return Shown{Board: after(takes).Board(), Free: points("E4")} }},
	{"No board comes back",
		"A move may not bring back any earlier board of the game. This stops the two sides taking and retaking one stone for ever.",
		"Black has just taken a white stone on E5. White may not take back there at once: the board would be as it was after move 12. White plays elsewhere first.",
		func() Shown {
			g := after(Ko)
			p, _ := g.Closed()
			return Shown{Board: g.Board(), Last: last(g), Closed: &p}
		}},
	{"Taking off one's own",
		"A move that leaves one's own stones with no liberty takes them off. It is allowed for two stones or more and is seldom wise. InkGo asks first.",
		"Black to move. A stone on the blue ring, A2, takes off itself and A1: 2 black stones.",
		func() Shown { return Shown{Board: after(Own).Board(), Free: points("A2")} }},
	{"Passing",
		"A player may pass at any turn. When both have passed, one after the other, the game stops and the score is counted.",
		"Here both parts are closed. Both pass. Four passes in a row end the game as the board stands.",
		func() Shown { return Shown{Board: after(Whole).Board()} }},
	{"Dead stones",
		"A stone that cannot be saved need not be taken. After two passes both players agree which stones are dead; these come off.",
		"The white stone C2 is alone in Black's part: dead. If you do not agree, play on and take it. That costs no points under these rules.",
		func() Shown { return Shown{Board: after(Whole).Board(), Dead: points("C2")} }},
	{"Counting",
		"Your score is your stones on the board and the empty points that only your stones reach. Stones taken in play count for nothing.",
		"C2 has come off. Black: 19 stones and 32 empty points, 51. White: 15 and 15, 30. Squares: whose each empty point is.",
		counted},
	{"Komi",
		"Moving first helps Black. To make up for it White is given points, called komi. A half point means that nobody can tie.",
		"The same board with komi 7.5: White has 30 + 7.5 = 37.5. Black has 51 and wins by 13.5.",
		counted},
	{"Handicap",
		"A stronger player may give the other a start. The weaker one takes Black and has 2 to 9 stones on the board before White's first move.",
		"Four stones on a 13 x 13 board. White moves next. InkGo then sets komi to half a point.",
		func() Shown {
			const stones = 4
			g, _ := game.New(game.Setup{Size: goban.Sizes[1], Handicap: stones, Komi: game.HandicapKomi})
			return Shown{Board: g.Board()}
		}},
	{"Shared life",
		"Sometimes neither side can take the other: whoever tries loses first. Both stay on the board. Go players call this seki.",
		"Whoever plays C1 or C2 first has the stones there taken next. Yellow dots: the 2 points between them, which count for nobody.",
		func() Shown {
			b, _ := goban.Drawn(seki)
			s := area.Count(b, nil, 0)
			return Shown{Board: b, Score: &s, Neutral: true}
		}},
	{"These rules and others",
		"InkGo plays the rules written down by John Tromp and Bill Taylor. You may have learned others; InkGo has these alone.",
		"Elsewhere: Chinese and American (AGA) rules do not allow taking off one's own stones. Japanese rules count stones taken and give no points in a seki.",
		func() Shown { return Shown{Board: middle().Board} }},
}

// Lesson is the page of how to play that is showing, with its number and how many there are.
func (t *Desk) Lesson() (v LessonView, at, of int) {
	l := told[t.S.Told]
	return LessonView{l.title, l.says, l.under, l.shown()}, t.S.Told, len(told)
}

// Middle is a game in the middle of it with a dead stone, to show a look with.
func Middle() Shown {
	v := middle()
	v.Dead = points("C2")
	return v
}

func middle() Shown {
	g := after(strings.Join(strings.Fields(Whole)[:mostOf], " "))
	return Shown{Board: g.Board(), Last: last(g)}
}

// counted is the whole game with its score.
func counted() Shown {
	s := area.Count(after(Whole).Board(), points("C2"), game.EvenKomi)
	return Shown{Board: s.Board, Score: &s}
}

// after is a game on the smallest board after moves the rules allow.
func after(moves string) game.Game {
	return gone(goban.Sizes[0], moves)
}

// points are those of names that are right.
func points(names string) (out []goban.Point) {
	for _, n := range strings.Fields(names) {
		p, _ := goban.ReadPoint(n)
		out = append(out, p)
	}
	return out
}
