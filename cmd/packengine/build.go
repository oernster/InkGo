package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
)

// optimised is how hard the compiler works. GNU Go counts on numbers and addresses that wrap round and looks at the
// same bytes as one kind and as another: without the last three its sort goes wrong and it stops on its first move.
var optimised = []string{"-O2", "-fwrapv", "-fwrapv-pointer", "-fno-strict-aliasing"}

// flags have the compiler take the C of its day without a word.
var flags = append(slices.Clone(optimised), "-std=gnu89", "-DHAVE_CONFIG_H", "-fno-sanitize=undefined", "-fcommon", "-w")

// builder builds GNU Go from its source with Zig, all in the work folder.
type builder struct{ zig, source, work string }

func (b builder) in(t target, name string) string { return filepath.Join(b.work, t.name, name) }

// runs has a program do its work and answers what it writes.
func runs(cmd *exec.Cmd) ([]byte, error) {
	var out, wrong bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &wrong
	if err := cmd.Run(); err != nil {
		const most = 3000 // of what it complains about
		said := wrong.String()
		return nil, fmt.Errorf("%s: %w\n%s", strings.Join(cmd.Args[:min(4, len(cmd.Args))], " "), err, said[:min(most, len(said))])
	}
	return out.Bytes(), nil
}

// each does something for every one of a list, as many at once as the computer has cores, two left free.
func each[T any](of []T, does func(T) error) error {
	errs := make([]error, len(of))
	free := make(chan struct{}, max(1, runtime.NumCPU()-2))
	var all sync.WaitGroup
	for i, one := range of {
		all.Go(func() {
			free <- struct{}{}
			errs[i] = does(one)
			<-free
		})
	}
	all.Wait()
	return errors.Join(errs...)
}

// all is the whole of it: the tables made here, then the program for the tablet.
func (b builder) all(here string) ([]byte, error) {
	this := computer(runtime.GOOS)
	form, err := os.ReadFile(filepath.Join(b.source, "config.h.cmake"))
	if err != nil {
		return nil, err
	}
	for _, t := range []target{this, tablet} {
		if err := os.MkdirAll(filepath.Join(b.work, t.name), dirMode); err != nil {
			return nil, err
		}
		if err := os.WriteFile(b.in(t, "config.h"), []byte(config(string(form), t)), fileMode); err != nil {
			return nil, err
		}
	}
	fmt.Println("the parts for this computer")
	libs, err := b.parts(this)
	if err != nil {
		return nil, err
	}
	fmt.Println("the tables")
	tables, err := b.tables(this, libs)
	if err != nil {
		return nil, err
	}
	if here != "" {
		fmt.Println("the program for this computer")
		at, err := filepath.Abs(here)
		if err != nil {
			return nil, err
		}
		if err := b.program(this, libs, tables, at); err != nil {
			return nil, err
		}
	}
	fmt.Println("the program for the tablet")
	if libs, err = b.parts(tablet); err != nil {
		return nil, err
	}
	at := b.in(tablet, "gnugo")
	if err := b.program(tablet, libs, tables, at); err != nil {
		return nil, err
	}
	body, err := os.ReadFile(at)
	if err == nil && bytes.Contains(body, []byte(b.work)) {
		err = errors.New("the program names a folder of this computer")
	}
	return body, err
}

// named are the C files that a folder's CMakeLists.txt names for a part.
func (b builder) named(folder, part string) ([]string, error) {
	list, err := os.ReadFile(filepath.Join(b.source, folder, "CMakeLists.txt"))
	if err != nil {
		return nil, err
	}
	of, err := sources(string(list), part)
	for i, s := range of {
		of[i] = filepath.Join(b.source, folder, s)
	}
	return of, err
}

// objects compiles files for a target.
func (b builder) objects(t target, of []string) ([]string, error) {
	args := append([]string{"cc", "-target", t.zig}, flags...)
	// The names of files are compiled in. Those of folders of this computer have to stay out of what is handed on.
	args = append(args, "-ffile-prefix-map="+b.source+"=gnugo", "-ffile-prefix-map="+b.work+"=made", "-I"+filepath.Join(b.work, t.name))
	for _, folder := range []string{"engine", "patterns", "sgf", "utils", "interface"} {
		args = append(args, "-I"+filepath.Join(b.source, folder))
	}
	made := make([]string, len(of))
	for i, s := range of {
		made[i] = b.in(t, filepath.Base(filepath.Dir(s))+"_"+strings.TrimSuffix(filepath.Base(s), ".c")+".o")
	}
	return made, each(of, func(s string) error {
		_, err := runs(exec.Command(b.zig, append(slices.Clone(args), "-c", s, "-o", made[slices.Index(of, s)])...))
		return err
	})
}

// library compiles files for a target and puts them together.
func (b builder) library(t target, name string, of []string) (string, error) {
	made, err := b.objects(t, of)
	if err != nil {
		return "", err
	}
	at := b.in(t, "lib"+name+".a")
	if err := os.Remove(at); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	_, err = runs(exec.Command(b.zig, append([]string{"ar", "rcs", at}, made...)...))
	return at, err
}

// parts are GNU Go's own libraries but for the tables.
func (b builder) parts(t target) (map[string]string, error) {
	libs := map[string]string{}
	for name, folder := range map[string]string{"engine": "engine", "board": "engine", "sgf": "sgf", "utils": "utils"} {
		of, err := b.named(folder, name+"_STAT")
		if err != nil {
			return nil, err
		}
		if libs[name], err = b.library(t, name, of); err != nil {
			return nil, err
		}
	}
	return libs, nil
}

// link makes a program of compiled files and libraries.
func (b builder) link(t target, at string, objects []string, libs ...string) error {
	args := slices.Concat([]string{"cc", "-target", t.zig, "-O2"}, objects, libs, t.more, []string{"-o", at})
	_, err := runs(exec.Command(b.zig, args...))
	return err
}

// program links GNU Go itself.
func (b builder) program(t target, libs map[string]string, tables []string, at string) error {
	patterns, err := b.library(t, "patterns", tables)
	if err != nil {
		return err
	}
	of, err := b.named("interface", "gnugo")
	if err != nil {
		return err
	}
	objects, err := b.objects(t, of)
	if err != nil {
		return err
	}
	return b.link(t, at, objects, libs["sgf"], libs["engine"], patterns, libs["engine"], libs["sgf"], libs["utils"])
}
