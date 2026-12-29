package application

import (
	"strings"

	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// The games that are shown in lessons, signs and pictures, move by move: one of each size, the smallest whole, then
// one with a stone that may not be taken back and one with a move that takes off its own.
const (
	Whole  = "E5 E7 D6 F6 C7 D7 F4 F5 G4 G5 H4 H5 E6 G8 C8 D8 B8 F7 C6 D9 C9 C2 H3 J4 H2 J3 H1 J2 D4 J1 E4 J5 C4 pass B4 pass A4 pass pass"
	Medium = "K10 D4 D10 K4 H3 L6 K2 L3 F3 C7 C9 G10 J8 E8 G8"
	Large  = "Q16 D16 D3 Q4 O3 R6 Q2 R3 K3 D5 C5 C6 C4 D6 F3 C10 F17 C14 D18 C17 K17 R14 O17 S16 R17 R10 " +
		"O10 O5 M4 P14 O14 P13 O13 P12 O12 Q17 R16 R15 Q18 S17 P17 S18"
	Ko  = "D5 F6 E6 F4 E4 G5 D7 G3 C3 G7 D2 E5 F5"
	Own = "E5 B3 C3 B2 C2 B1 C1 A3 A1 G7"
)

// Pictured are the boards of those of each size, the smallest first, without the ring round the last stone.
func Pictured() (out []Shown) {
	for i, moves := range []string{Whole, Medium, Large} {
		out = append(out, Shown{Board: gone(goban.Sizes[i], moves).Board()})
	}
	return out
}

// gone is a game after moves the rules allow.
func gone(on goban.Size, moves string) game.Game {
	g, _ := game.Replay(game.Setup{Size: on, Komi: game.EvenKomi}, strings.Fields(moves))
	return g
}
