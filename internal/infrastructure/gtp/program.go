// Package gtp asks an engine program that speaks the Go Text Protocol, version 2, over its standard input and output:
// for a move and for the stones it takes for dead. It knows how to start such a program, how long to wait for it and
// how to end it. What is legal it never decides.
package gtp

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

const (
	// look is how often it is asked whether an answer is still wanted.
	look = 20 * time.Millisecond
	// longest is how much of an answer is read. The longest there is names each point of the largest board once.
	longest = 1 << 14
	// ends is how long a killed program has to let go of its pipes.
	ends = 2 * time.Second
)

// What a program is given up for. It is ended then and started afresh when it is asked again.
var (
	ErrLate    = errors.New("the engine program took too long")
	ErrHalted  = errors.New("the engine program is no longer asked")
	ErrEnded   = errors.New("the engine program ended by itself")
	ErrAnswer  = errors.New("the engine program did not answer as the protocol has it")
	ErrRefuses = errors.New("the engine program refuses")
)

// line is one of what a program says, else why there are no more.
type line struct {
	text string
	err  error
}

// program is one that runs. One goroutine uses it.
type program struct {
	cmd   *exec.Cmd
	in    io.WriteCloser
	lines chan line
	done  chan struct{} // closed once nobody listens
}

// start runs a command. Its errors on standard error go nowhere: GNU Go writes there what is no fault.
func start(cmd *exec.Cmd) (*program, error) {
	cmd.WaitDelay = ends
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("starting the engine program: %w", err)
	}
	p := &program{cmd: cmd, in: in, lines: make(chan line), done: make(chan struct{})}
	go p.reads(out)
	return p, nil
}

// reads passes on what the program says, line by line, until it ends or nobody listens.
func (p *program) reads(out io.Reader) {
	in := bufio.NewScanner(out)
	in.Buffer(nil, longest)
	says := func(l line) bool {
		select {
		case p.lines <- l:
			return true
		case <-p.done:
			return false
		}
	}
	for in.Scan() {
		if !says(line{text: strings.TrimRight(in.Text(), "\r")}) {
			return
		}
	}
	err := ErrEnded
	if in.Err() != nil {
		err = errors.Join(ErrAnswer, in.Err())
	}
	says(line{err: err})
}

// kill ends the program and waits until it is gone.
func (p *program) kill() {
	close(p.done)
	p.in.Close()
	_ = p.cmd.Process.Kill() // one that has ended already is gone as well
	_ = p.cmd.Wait()         // it says that it was killed
}

// waits is until when an answer is waited for and whether it is still wanted.
type waits struct {
	until  time.Time
	halted func() bool
}

// ask sends a command and answers what the program says to it.
func (p *program) ask(w waits, words string) (string, error) {
	if _, err := io.WriteString(p.in, words+"\n"); err != nil {
		return "", errors.Join(ErrEnded, err)
	}
	every := time.NewTicker(look)
	defer every.Stop()
	var said []string
	size := 0
	for {
		select {
		case <-every.C:
			if w.halted() {
				return "", ErrHalted
			}
			if time.Now().After(w.until) {
				return "", fmt.Errorf("%w: %s", ErrLate, words)
			}
		case l := <-p.lines:
			if l.err != nil {
				return "", fmt.Errorf("%w: %s", l.err, words)
			}
			if size += len(l.text); size > longest {
				return "", fmt.Errorf("%w: too long, %s", ErrAnswer, words)
			}
			switch {
			case l.text != "":
				said = append(said, l.text)
			case len(said) > 0:
				return meant(words, strings.Join(said, "\n"))
			}
		}
	}
}

// meant is what an answer says: after = what was asked for, after ? why not.
func meant(words, said string) (string, error) {
	text := strings.TrimSpace(said[1:])
	switch said[:1] {
	case "=":
		return text, nil
	case "?":
		return "", fmt.Errorf("%w: %s: %s", ErrRefuses, words, text)
	}
	return "", fmt.Errorf("%w: %s", ErrAnswer, words)
}
