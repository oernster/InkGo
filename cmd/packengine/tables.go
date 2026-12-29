package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
)

// makers are the programs of GNU Go that write its tables, with the libraries each needs.
var makers = map[string][]string{
	"mkpat": {"utils"}, "joseki": {"board", "sgf", "utils"}, "mkeyes": {"utils"}, "mkmcpat": {"engine", "sgf", "utils"},
	"uncompress_fuseki": {"utils", "board", "sgf", "utils"},
}

// maker is a table to be written: by which program with which words, from what on its input. One without a program's
// own -o is what the program writes on its output.
type maker struct {
	file, by string
	args     []string
	input    string
	prints   bool
}

// tables writes GNU Go's tables as C files and answers all files of its library of patterns.
func (b builder) tables(here target, libs map[string]string) ([]string, error) {
	from, to := filepath.Join(b.source, "patterns"), filepath.Join(b.work, "tables")
	if err := os.MkdirAll(to, dirMode); err != nil {
		return nil, err
	}
	programs := map[string]string{}
	for name, needs := range makers {
		of, err := b.named("patterns", name)
		if err != nil {
			return nil, err
		}
		objects, err := b.objects(here, of)
		if err != nil {
			return nil, err
		}
		programs[name] = b.in(here, name+".exe")
		all := make([]string, len(needs))
		for i, n := range needs {
			all[i] = libs[n]
		}
		if err := b.link(here, programs[name], objects, all...); err != nil {
			return nil, err
		}
	}
	list, err := os.ReadFile(filepath.Join(from, "CMakeLists.txt"))
	if err != nil {
		return nil, err
	}
	openings, rest, err := planned(string(list), from, to)
	if err != nil {
		return nil, err
	}
	write := func(m maker) error {
		cmd := exec.Command(programs[m.by], m.args...)
		cmd.Dir = from
		if m.input != "" {
			body, err := os.ReadFile(m.input)
			if err != nil {
				return err
			}
			cmd.Stdin = bytes.NewReader(body)
		}
		out, err := runs(cmd)
		if err != nil || !m.prints {
			return err
		}
		return os.WriteFile(filepath.Join(to, m.file), out, fileMode)
	}
	if err := each(openings, write); err != nil {
		return nil, err
	}
	if err := each(rest, write); err != nil {
		return nil, err
	}
	of, err := b.named("patterns", "patterns_STAT")
	for _, m := range rest {
		of = append(of, filepath.Join(to, m.file))
	}
	return of, err
}

// planned reads which tables there are to write: the corner openings first, which the rest is made from.
func planned(list, from, to string) (openings, rest []maker, err error) {
	const joseki, pattern, automaton = "BUILD_JOSEKI", "RUN_MKPAT", "RUN_MKPAT_DFA"
	least := map[string]int{joseki: 2, pattern: 3, automaton: 4}
	used := map[string][][]string{}
	for macro, words := range least {
		used[macro] = rules(list, macro)
		if len(used[macro]) == 0 || slices.ContainsFunc(used[macro], func(w []string) bool { return len(w) < words }) {
			return nil, nil, fmt.Errorf("the tables are named in a way that was not expected: %s", macro)
		}
	}
	source := func(name string) string { return filepath.Join(from, name) }
	made := func(name string) string { return filepath.Join(to, name) }

	all := []string{"-C", "joseki"}
	for _, w := range used[joseki] {
		db := w[0] + ".db"
		openings = append(openings, maker{file: db, by: "joseki", args: []string{w[1], source(w[0] + ".sgf")}, prints: true})
		all = append(all, "-i", made(db))
	}
	rest = []maker{
		{file: "josekidb.c", by: "mkpat", args: append(all, "-o", made("josekidb.c"))},
		{file: "patterns.c", by: "mkpat", args: []string{"-b", "pat", "-i", source("patterns.db"), "-i", source("patterns2.db"), "-o", made("patterns.c")}},
		{file: "eyes.c", by: "mkeyes", input: source("eyes.db"), prints: true},
		// these three are named as they are, since the table holds their names
		{file: "mcpat.c", by: "mkmcpat", args: []string{"mc_montegnu_classic.db", "mc_mogo_classic.db", "mc_uniform.db"}, prints: true},
	}
	for _, size := range []string{"9", "13", "19"} {
		rest = append(rest, maker{file: "fuseki" + size + ".c", by: "uncompress_fuseki", args: []string{size, source("fuseki" + size + ".dbz"), "c"}, prints: true})
	}
	// options, then the name of the patterns, their file and the table
	for _, w := range used[pattern] {
		n := len(w) - 3
		rest = append(rest, maker{file: w[n+2], by: "mkpat", args: append(slices.Clone(w[:n+1]), "-i", source(w[n+1]), "-o", made(w[n+2]))})
	}
	for _, w := range used[automaton] {
		n := len(w) - 4
		args := append(append([]string{"-D", "-m"}, w[:n]...), "-t", source(w[n+1]), w[n], "-i", source(w[n+2]), "-o", made(w[n+3]))
		rest = append(rest, maker{file: w[n+3], by: "mkpat", args: args})
	}
	return openings, rest, nil
}
