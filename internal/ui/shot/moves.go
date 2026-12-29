package shot

import (
	"strings"

	"inkgo/internal/application"
)

// open is the whole game stopped before its last points are filled.
const open = "E5 E7 D6 F6 C7 D7 F4 F5 G4 G5 H4 H5 E6 G8 C8 D8 B8 F7 C6 D9 C9 C2 H3 J4 H2 J3 H1 J2 D4 J1 pass pass"

// first is so many moves of a game.
func first(moves string, many int) string { return strings.Join(strings.Fields(moves)[:many], " ") }

// middle is so many moves of the whole game.
func middle(many int) string { return first(application.Whole, many) }
