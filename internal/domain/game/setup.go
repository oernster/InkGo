package game

import (
	"errors"
	"fmt"

	"inkgo/internal/domain/area"
	"inkgo/internal/domain/goban"
)

// Setup is what the game itself asks before it starts.
type Setup struct {
	Size goban.Size
	// Handicap is how many stones Black has before White's first move; 0 for none. Free leaves it to Black
	// where they go: they are then Black's first moves.
	Handicap int
	Free     bool
	Komi     area.Halves
}

// The komi there may be, that of an even game and that of one with a handicap.
const (
	MostKomi     = 20 * area.Point
	EvenKomi     = 15 * area.Point / 2
	HandicapKomi = area.Point / 2
)

// First is what the first game ever is offered with.
var First = Setup{Size: goban.Sizes[0], Komi: EvenKomi}

// KomiFor is the komi offered with a handicap or without one.
func KomiFor(handicap int) area.Halves {
	if handicap > 0 {
		return HandicapKomi
	}
	return EvenKomi
}

// Even reports whether both sides start as a rated game asks: no handicap and the usual komi.
func (s Setup) Even() bool { return s.Handicap == 0 && s.Komi == EvenKomi }

// ErrSetup says that no game can start like that.
var ErrSetup = errors.New("no game starts like that")

// Check is why the app does not offer a setup; nil where it does.
func (s Setup) Check() error {
	if !s.Size.Offered() {
		return fmt.Errorf("%w: a board of %s", ErrSetup, s.Size.Name())
	}
	return s.fits()
}

// fits is why the rules cannot begin with a setup. They hold for smaller boards than are offered too.
func (s Setup) fits() error {
	switch {
	case s.Size < 1 || s.Size > goban.Largest:
		return fmt.Errorf("%w: a board of %s", ErrSetup, s.Size.Name())
	case s.Komi < 0 || s.Komi > MostKomi:
		return fmt.Errorf("%w: a komi of %d halves", ErrSetup, s.Komi)
	case s.Handicap == 0:
		return nil
	case s.Handicap < goban.FewestHandicap || s.Handicap > goban.MostHandicap || !s.Free && len(s.Size.Handicap(s.Handicap)) == 0:
		return fmt.Errorf("%w: a handicap of %d", ErrSetup, s.Handicap)
	}
	return nil
}
