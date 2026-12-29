// Package run has the whole app run on a screen a test taps.
package run

import (
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/testkit/deskkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgo"
	"inkgo/internal/application"
	"inkgo/internal/application/sample"
	"inkgo/internal/domain/goban"
	"inkgo/internal/ui/look"
	"inkgo/internal/ui/paint"
)

func starts(t *testing.T, k *sample.Kit) *deskkit.Rig {
	t.Helper()
	files := screens.Files{Manifest: inkgo.Manifest, Logo: inkgo.Logo, Subtitle: "s", Version: "1", Licence: "one line\n", Address: "a"}
	info, err := screens.NewInfo(files)
	if err != nil {
		t.Fatal(err)
	}
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	art, err := look.New(f)
	if err != nil {
		t.Fatal(err)
	}
	return deskkit.Runs(t, paint.New(f, art, info.About).App(k.Desk, application.NewThinker(k.Engine).Think), files, func() (string, int) {
		return k.Table().Said, len(k.Sit.Game().Moves)
	})
}

// point is which place of a board a point is.
func point(t *testing.T, s goban.Size, name string) int {
	t.Helper()
	for i, p := range goban.New(s).Points() {
		if p.Name() == name {
			return i
		}
	}
	t.Fatalf("no point %s", name)
	return 0
}

// FR-046, FR-080: a stone put down at once with the computer's after it, which shows only what changed.
func TestAStoneIsAnswered(t *testing.T) {
	t.Parallel()
	k := sample.Against("C3")
	k.Chooses(tap.On(gamedesk.SeatMachine, 1))
	r := starts(t, k)
	r.Taps(application.Point, point(t, 9, "E5"))
	if s := r.Sees("both stones", func(s deskkit.Seen) bool { return s.Moves == 2 }); s.Whole != 1 {
		t.Errorf("%d whole frames for two stones", s.Whole)
	}
	if n := len(k.Engine.Asked); n != 1 {
		t.Errorf("the program was asked %d times", n)
	}
}

// FR-040 and FR-041: on the full board the first tap shows the stone and the second plays it.
func TestTwoTapsOnTheFullBoard(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(tap.On(application.SetSize, 2))
	r := starts(t, k)
	at := point(t, goban.Largest, "Q16")
	r.Taps(application.Near, at)
	r.Sees("where it goes", func(s deskkit.Seen) bool { return s.Moves == 0 && strings.Contains(s.Said, "Q16") })
	r.Taps(application.Near, at)
	if s := r.Sees("the stone", func(s deskkit.Seen) bool { return s.Moves == 1 }); s.Whole != 1 {
		t.Errorf("%d whole frames for one stone", s.Whole)
	}
}
