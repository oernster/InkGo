package application_test

import (
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	kit "remarkablepro-common/application/gamedesk/sample"

	"inkgo/internal/application/sample"
	"inkgo/internal/domain/goban"
)

// The games of the approved drawings, on 9 x 9.
const (
	whole = "E5 E7 D6 F6 C7 D7 F4 F5 G4 G5 H4 H5 E6 G8 C8 D8 B8 F7 C6 D9 C9 C2 H3 J4 H2 J3 H1 J2 D4 J1 E4 J5 C4 pass B4 pass A4 pass pass"
	ko    = "D5 F6 E6 F4 E4 G5 D7 G3 C3 G7 D2 E5 F5"
	own   = "E5 B3 C3 B2 C2 B1 C1 A3 A1 G7"
)

var errDisk = errors.New("the disk is full")

var tap = kit.On

// middle is the first so many moves of the whole game.
func middle(moves int) string { return strings.Join(strings.Fields(whole)[:moves], " ") }

// begun is a kit with a game started and played so far.
func begun(moves string, of ...kit.Tap) *sample.Kit {
	k := sample.New()
	k.Chooses(of...)
	k.Plays(moves)
	return k
}

func says(t *testing.T, k *sample.Kit, want string) {
	t.Helper()
	if s := k.Table().Said; !strings.Contains(s, want) {
		t.Errorf("it says %q, want %q", s, want)
	}
}

// texts are what the game saved last holds.
func texts(k *sample.Kit) string { return strings.Join(k.Last().Texts(), ", ") }

// has holds the last texts of the game saved last.
func has(t *testing.T, k *sample.Kit, want string) {
	t.Helper()
	if s := texts(k); !strings.HasSuffix(s, want) {
		t.Errorf("the game has %q, want %q at its end", s, want)
	}
}

func name(p *goban.Point) string {
	if p == nil {
		return ""
	}
	return p.Name()
}

func names(of []goban.Point) string {
	var out []string
	for _, p := range of {
		if p.Column == gamedesk.None {
			out = append(out, "-")
			continue
		}
		out = append(out, p.Name())
	}
	return strings.Join(out, " ")
}

// labels are the buttons of the page.
func labels(k *sample.Kit) string {
	var out []string
	for _, b := range k.Table().Buttons {
		out = append(out, b.Label)
	}
	return strings.Join(out, "/")
}

func tools(k *sample.Kit, want ...gamedesk.Act) bool {
	of := k.Table().Tools
	if len(of) != len(want) {
		return false
	}
	for i, a := range want {
		if of[i] != a {
			return false
		}
	}
	return true
}

// at is the colour of a point of the board that shows.
func at(t *testing.T, k *sample.Kit, point string) goban.Side {
	t.Helper()
	p, err := goban.ReadPoint(point)
	if err != nil {
		t.Fatal(err)
	}
	return k.Table().Board.At(p)
}

func on(of []gamedesk.Choice) string {
	for _, c := range of {
		if c.On {
			return c.Name.Typed
		}
	}
	return ""
}

// is reports whether something said has each of some words.
func is(said string, words ...string) bool {
	for _, w := range words {
		if !strings.Contains(said, w) {
			return false
		}
	}
	return true
}
