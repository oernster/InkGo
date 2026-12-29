package application

import (
	"errors"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/sitting"
	"remarkablepro-common/domain/played"

	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// Keeper is where the state is kept.
type Keeper interface {
	Read() (State, error)
	Write(State) error
}

// What a tap asks for besides what it asks for in every game's app.
const (
	Point gamedesk.Act = gamedesk.Own + iota // the place of a point, so near that nobody can mean another
	Near                                     // the rest of the room round it
	Place                                    // the stone that is looked at
	NotThere
	Closer // nine by nine points, larger, else the whole board
	SeeEarlier
	PassTurn

	WithBeside // marks what goes with the stone marked last
	AgreeScore
	PlayOn
	UndoMarks

	AsTwo // a game against the computer goes on between two people
	LeaveOff

	SetSize
	SetLot
	SetHandicap // 1 more, 0 less; so are the others with an arrow each way
	SetFree
	SetKomi
	SetTaps
	SetRated
	SetClock
	SetBase
	SetCount
	SetExtra
	SetLetters
)

// Questions of this game's own.
const (
	askPass gamedesk.Ask = gamedesk.OwnAsk + iota
	askLeave
)

// refusal is a stone that was refused with the reason.
type refusal struct {
	at  goban.Point
	why error
}

// Desk is the app as it runs. Only the run loop uses it.
type Desk struct {
	*gamedesk.Desk[Set]
	state Keeper
	s     State
	// opponent is whether there is an engine program to play against.
	opponent bool
	rules    referee
	boards   map[int]*referee // of the games in a list, by their numbers

	seen *goban.Point // where a stone is looked at before it is placed
	part *goban.Point // the left foot of the part that is shown larger
	// refused is the last tap, where it asked for what the rules do not allow; earlier shows the board it would
	// have brought back.
	refused *refusal
	earlier bool
	marked  *goban.Point  // the stone marked last
	tried   []goban.Point // a branch, which began where the game stands
	goes    int           // how many moves are asked to be taken back
}

// Open is the app as it was left; opponent says whether there is an engine program.
func Open(d gamedesk.Deps[Set], state Keeper, opponent bool) *Desk {
	t := &Desk{state: state, opponent: opponent, boards: map[int]*referee{}}
	s, err := state.Read()
	t.s = s
	t.Desk = gamedesk.Open(t.made(), d, t, &t.s.State)
	t.sound()
	t.Settle(err)
	return t
}

// made is how the app is made up of what is shared.
func (t *Desk) made() gamedesk.Set[Set] {
	var levels []gamedesk.Level
	for i := range Strengths {
		levels = append(levels, gamedesk.Level{Name: strength(i)})
	}
	return gamedesk.Set[Set]{
		Name: Name, Noun: "game", Pages: int(gamedesk.OwnPage), Looks: int(Looks), Lessons: len(told), Levels: levels,
		Rules: sitting.Rules[Set]{
			Turn:  func(g Game) int { return seat(t.rules.game(g).Turn()) },
			Still: func(g Game) bool { return t.rules.game(g).Counting() },
		},
		Narrowings: narrowings(t.opponent), GoingFirst: true,
		Steps: func(g Game) int { return len(t.rules.game(g).Moves()) },
		Kin:   func(one, other Game) bool { return one.Set.Size == other.Set.Size },
		Pool:  on(rated), PoolName: "Large figure: local rating on " + rated.Name(),
		Row: t.row, Someone: t.someone,
	}
}

// Seats, Remember, Opened and Side are what the shared desk asks of this app; About is with the lists.
func (t *Desk) Seats() []played.Seat { return t.s.Setup.Seats[:] }
func (t *Desk) Remember() error      { return t.state.Write(t.s) }
func (t *Desk) Side(at int) string   { return goban.Sides[at].Name() }

func (t *Desk) Opened() {
	t.seen, t.part, t.refused, t.earlier, t.marked, t.tried, t.goes = nil, nil, nil, false, nil, nil, 0
}

// Look is the look in use and Letters whether the board has letters and numbers at its edge.
func (t *Desk) Look() Look    { return Look(t.S.Look) }
func (t *Desk) Letters() bool { return !t.s.Bare }

// game is the one that is open, by the rules.
func (t *Desk) game() game.Game { return t.rules.game(t.Sit.Game()) }

// Do does what a tap asks and remembers it.
func (t *Desk) Do(a gamedesk.Act, at int) {
	t.Touched()
	was := t.refused
	t.refused, t.earlier = nil, a == SeeEarlier && was != nil && errors.As(was.why, new(game.Repeat))
	if t.earlier {
		t.refused = was
	}
	switch {
	case t.Sit != nil && t.plays(a, at):
	case a == SetLetters:
		t.s.Bare = at == 1
	case a >= SetSize || a == gamedesk.Start:
		t.sets(a, at)
	case a < gamedesk.Own:
		t.Does(a, at)
	}
	if t.Ask != gamedesk.AskBack {
		t.goes = 0
	}
	t.s.Setup.settles()
	t.Keep()
}

// Stands stops the clock while another screen shows over the game, else lets it go on. While moves are tried it
// stands in any case.
func (t *Desk) Stands(on bool) {
	if t.Desk.Stands(on || t.tries()); t.Sit != nil && t.Ask == askPass {
		t.Sit.Stands(on)
	}
}

// Turned reports whether the page is to be shown the other way up: to White, who is to move or to agree.
func (t *Desk) Turned() bool {
	if t.S.Turning && t.Live() && t.game().Counting() && gamedesk.Machine(t.Sit.Game()) == gamedesk.None {
		return t.asked() == goban.White
	}
	return t.Desk.Turned()
}
