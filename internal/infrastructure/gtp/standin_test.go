package gtp

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The test's own program stands in for an engine program: started with what it is to say in its surroundings it
// speaks the protocol instead of testing.
const (
	saysKey  = "INKGO_STAND_IN_SAYS"
	heardKey = "INKGO_STAND_IN_HEARD"
	between  = "|"
	ready    = "ready"
)

// What it does instead of answering.
const (
	silent  = "silent"
	stops   = "ends"
	endless = "endless"
	long    = "long"
)

func TestMain(m *testing.M) {
	if says, ok := os.LookupEnv(saysKey); ok {
		stands(strings.Split(says, between))
		return
	}
	os.Exit(m.Run())
}

// stands answers what sets a game up with = alone and all else with what it is to say, one after another.
func stands(says []string) {
	heard, err := os.OpenFile(os.Getenv(heardKey), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		panic(err)
	}
	defer heard.Close()
	fmt.Fprintln(heard, ready, strings.Join(os.Args[1:], " "))
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		fmt.Fprintln(heard, in.Text())
		verb, _, _ := strings.Cut(in.Text(), " ")
		if slices.Contains([]string{"boardsize", "clear_board", "komi", "play", "set_free_handicap"}, verb) && says[0] != stops {
			fmt.Print("=\r\n\r\n")
			continue
		}
		word := says[0]
		if len(says) > 1 {
			says = says[1:]
		}
		switch word {
		case silent:
		case stops:
			return
		case endless:
			for {
				if _, err := fmt.Println("= D4"); err != nil {
					return
				}
			}
		case long:
			fmt.Println("=" + strings.Repeat(" D4", longest))
		default:
			fmt.Printf("\n%s\n\n", word)
		}
	}
}

// standIn is an engine on the stand-in, with what it was asked, run by run.
func standIn(t *testing.T, says ...string) (e *Engine, heard func() []string) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "heard")
	chance := uint64(0)
	e = New(func(more ...string) (*exec.Cmd, error) {
		cmd := exec.Command(self, more...)
		cmd.Env = append(os.Environ(), saysKey+"="+strings.Join(says, between), heardKey+"="+file)
		return cmd, nil
	}, func() uint64 { chance++; return chance - 1 })
	t.Cleanup(e.Close)
	return e, func() []string {
		t.Helper()
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(b)), "\n")
	}
}
