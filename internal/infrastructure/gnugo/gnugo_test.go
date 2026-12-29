package gnugo

import (
	"bytes"
	"errors"
	"os"
	"path"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// packs is a program packed in a folder of the test's own.
func packs(t *testing.T, body string) (Program, string) {
	t.Helper()
	root := t.TempDir()
	if _, err := Pack(filepath.Join(root, "packed"), []byte(body)); err != nil {
		t.Fatal(err)
	}
	p, err := in(os.DirFS(root), "packed")
	if err != nil {
		t.Fatal(err)
	}
	return p, root
}

func reads(t *testing.T, at string) string {
	t.Helper()
	b, err := os.ReadFile(at)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The program is written out once and put right where the file is not what was packed.
func TestWrittenOutOnce(t *testing.T) {
	t.Parallel()
	const body = "the bytes of a program"
	p, _ := packs(t, body)
	cache := filepath.Join(t.TempDir(), "inkgo")
	at, err := p.Out(cache)
	if err != nil || reads(t, at) != body {
		t.Fatalf("%s: %v", at, err)
	}
	before, err := os.Stat(at)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Out(cache); err != nil {
		t.Fatal(err)
	}
	if after, err := os.Stat(at); err != nil || !os.SameFile(before, after) {
		t.Errorf("a sound file is written again: %v", err)
	}
	if err := os.WriteFile(at, []byte("the bytes of a progran"), mode); err != nil {
		t.Fatal(err)
	}
	cmd, err := p.Command(cache)("--mode", "gtp")
	if err != nil || reads(t, at) != body {
		t.Errorf("one with a wrong byte stays: %v", err)
	}
	if cmd.Path != at || len(cmd.Args) != 3 {
		t.Errorf("it starts %v", cmd.Args)
	}
}

// What was packed wrongly is never written out, let alone started.
func TestWhatIsNotAProgram(t *testing.T) {
	t.Parallel()
	good, _ := packs(t, "a program")
	other, _ := packs(t, "another")
	for name, p := range map[string]Program{
		"another checksum": {good.zipped, other.sum},
		"cut short":        {good.zipped[:len(good.zipped)-9], good.sum},
		"no archive":       {[]byte("words"), good.sum},
	} {
		cache := t.TempDir()
		if _, err := p.Command(cache)(); err == nil {
			t.Errorf("%s: started", name)
		}
		if left, _ := os.ReadDir(cache); len(left) != 0 {
			t.Errorf("%s: %v is in the cache", name, left)
		}
	}
	file := filepath.Join(t.TempDir(), "a file")
	if err := os.WriteFile(file, nil, mode); err != nil {
		t.Fatal(err)
	}
	if _, err := good.Out(file); err == nil {
		t.Error("a file is taken for the cache folder")
	}
}

// FR-084: without the packed files there is no program; with them it is sound.
func TestBuiltIn(t *testing.T) {
	t.Parallel()
	if _, err := in(fstest.MapFS{"packed/README.txt": {}}, "packed"); !errors.Is(err, ErrNone) {
		t.Errorf("a folder without a program: %v", err)
	}
	if _, err := in(fstest.MapFS{path.Join("packed", zipped): {}}, "packed"); err == nil || errors.Is(err, ErrNone) {
		t.Errorf("a program without a checksum: %v", err)
	}
	p, err := BuiltIn()
	if errors.Is(err, ErrNone) {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	body, err := p.unpacked()
	if err != nil {
		t.Fatal(err)
	}
	// 64 bits, little end first, for processor 183: aarch64
	if head := []byte("\x7fELF\x02\x01"); !bytes.HasPrefix(body, head) || body[18] != 183 {
		t.Error("what is built in does not run on the tablet")
	}
}
