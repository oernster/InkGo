// Package rules holds the rules of the app against games played by another program: a small referee in Python,
// written from RULES.md before the app, which every position on the approved drawings was played through.
package rules

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"inkgo/internal/domain/area"
	"inkgo/internal/domain/game"
	"inkgo/internal/domain/goban"
)

// games is a file with more of them than are kept here.
var games = flag.String("games", filepath.Join("testdata", "games.jsonl"), "the games to play through, one a line")

// longest is how much one line of the file can hold.
const longest = 1 << 26

// record is one game. Boards are the ones after each move, row after row from the foot. Why says of each point
// before each move whether a stone could go there and Back which move's board it would have brought back.
type record struct {
	Size, Handicap int
	Moves, Boards  []string
	Why            []string
	Back           []map[string]int
	Taken          [2]int
	Komi           area.Halves
	Dead           []string
	Off            int
	Stones, Empty  [2]int
	Neutral        int
	Says, Owners   string
}

// marks are the letters of a board.
var marks = map[goban.Side]byte{goban.None: '.', goban.Black: 'X', goban.White: 'O'}

func points(t *testing.T, names []string) (out []goban.Point) {
	t.Helper()
	for _, name := range names {
		p, err := goban.ReadPoint(name)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

func drawn(b goban.Board) string {
	out := make([]byte, 0, b.Size().Points())
	for _, p := range b.Points() {
		out = append(out, marks[b.At(p)])
	}
	return string(out)
}

// refusal is the letter of what the rules say of a point, with the move whose board would come back.
func refusal(g game.Game, p goban.Point) (byte, int) {
	_, err := g.Look(p)
	var back game.Repeat
	switch {
	case err == nil:
		return '.', 0
	case errors.Is(err, game.ErrOccupied):
		return 'o', 0
	case errors.Is(err, game.ErrSingle):
		return 's', 0
	case errors.As(err, &back):
		return 'r', back.After
	}
	return '?', 0
}

func replayed(t *testing.T, line int, r record) (looks int) {
	t.Helper()
	g, err := game.New(game.Setup{Size: goban.Size(r.Size), Handicap: r.Handicap, Komi: r.Komi})
	if err != nil {
		t.Fatal(err)
	}
	for i, move := range r.Moves {
		for j, p := range g.Board().Points() {
			looks++
			if why, after := refusal(g, p); why != r.Why[i][j] || after != r.Back[i][p.Name()] {
				t.Fatalf("game %d, before move %d: %s is %c, after %d; want %c, after %d", line, i+1, p.Name(), why, after, r.Why[i][j], r.Back[i][p.Name()])
			}
		}
		a, err := game.Read(move)
		if err == nil {
			g, err = g.Play(a)
		}
		if err != nil || drawn(g.Board()) != r.Boards[i] {
			t.Fatalf("game %d, move %d, %s: %v\n%s", line, i+1, move, err, g.Board())
		}
		if g.Counting() {
			g, _ = g.Play(game.GoOn)
		}
	}
	if taken := [2]int{g.Taken(goban.Black), g.Taken(goban.White)}; taken != r.Taken {
		t.Fatalf("game %d: %v stones taken, want %v", line, taken, r.Taken)
	}
	counted(t, line, g, r)
	return looks
}

// counted holds the score of the last board with some strings dead.
func counted(t *testing.T, line int, g game.Game, r record) {
	t.Helper()
	var dead []goban.Point
	for _, p := range points(t, r.Dead) {
		stones, _ := g.Board().Joined(p)
		dead = append(dead, stones...)
	}
	s := area.Count(g.Board(), dead, r.Komi)
	owners := make([]byte, 0, len(r.Owners))
	for _, p := range s.Board.Points() {
		if s.Board.At(p) != goban.None {
			owners = append(owners, '-')
			continue
		}
		owners = append(owners, marks[s.Owner(p)])
	}
	if s.Stones != r.Stones || s.Empty != r.Empty || s.Neutral != r.Neutral || s.Text() != r.Says || string(owners) != r.Owners {
		t.Fatalf("game %d: %v, %v, %d, %s, want %v, %v, %d, %s", line, s.Stones, s.Empty, s.Neutral, s.Text(), r.Stones, r.Empty, r.Neutral, r.Says)
	}
}

// FR-020 to FR-023, FR-050, FR-054 and FR-060.
func TestTheGamesOfAnotherProgram(t *testing.T) {
	t.Parallel()
	f, err := os.Open(*games)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, longest)
	many, moves, looks := 0, 0, 0
	for lines.Scan() {
		var r record
		if err := json.Unmarshal(lines.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		many++
		moves += len(r.Moves)
		looks += replayed(t, many, r)
	}
	if err := lines.Err(); err != nil || many == 0 {
		t.Fatalf("%d games, %v", many, err)
	}
	t.Logf("%d games, %d moves, %d points looked at", many, moves, looks)
}
