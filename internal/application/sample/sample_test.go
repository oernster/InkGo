package sample

import (
	"errors"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"

	"inkgo/internal/application"
)

func TestTheKitPlaysAGame(t *testing.T) {
	t.Parallel()
	k := New()
	k.Chooses(tap.On(application.SetClock, 1), tap.On(application.SetSize, 2))
	k.Plays("Q16 D4 pass")
	k.Nears("C3")
	k.Passes(time.Minute)
	if got := strings.Join(k.Last().Texts(), " "); got != "Q16 D4 pass" || k.Table().Seen == nil || k.Ends().Winner >= 0 {
		t.Errorf("%q, %v", got, k.Ends())
	}
	k.Restart()
	if k.Page() != gamedesk.Play {
		t.Errorf("opened again at page %v", k.Page())
	}
}

func TestTheStandInSaysWhatItIsTold(t *testing.T) {
	t.Parallel()
	k := Against()
	k.Chooses(tap.On(gamedesk.SeatMachine, 1))
	k.Plays("E5 D4 pass pass")
	k.Engine.Says = []string{"dead E5"}
	if err := k.Thinks(); err != nil || k.Last().Moves[4].Text != "dead E5" {
		t.Errorf("%v, %v", k.Last().Texts(), err)
	}
	k = Against()
	k.Chooses(tap.On(gamedesk.SeatMachine, 0))
	if k.Plays("resign"); k.Ends().Winner != 1 {
		t.Errorf("%+v", k.Ends())
	}
	e := &Engine{Says: []string{"none", "dead Z9"}}
	if _, err := e.Dead(application.Question{}, nil); !errors.Is(err, application.ErrNoView) {
		t.Error(err)
	}
	if of, err := e.Dead(application.Question{}, nil); err == nil {
		t.Errorf("Z9 is read as %v", of)
	}
	if e.Close(); e.Closed != 1 {
		t.Error("it was not closed")
	}
	if _, err := e.Move(application.Question{}, nil); !errors.Is(err, ErrSilent) || len(e.Asked) != 3 {
		t.Error(err)
	}
}
