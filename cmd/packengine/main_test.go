package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// packed is an archive of files given as names and what is in them.
func packed(t *testing.T, files ...string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	w := tar.NewWriter(z)
	for i := 0; i < len(files); i += 2 {
		if err := w.WriteHeader(&tar.Header{Name: files[i], Size: int64(len(files[i+1])), Mode: fileMode, Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(files[i+1])); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(w.Close(), z.Close()); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// Only the archive whose checksum is written down is built.
func TestAnotherArchiveIsRefused(t *testing.T) {
	t.Parallel()
	body := packed(t, "gnugo-3.8/README", "GNU Go")
	at := filepath.Join(t.TempDir(), "gnugo-3.8.tar.gz")
	if err := os.WriteFile(at, body, fileMode); err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(t.TempDir(), "work")
	if err := run(at, "zig", work, ""); !errors.Is(err, errOther) {
		t.Errorf("it is built: %v", err)
	}
	if _, err := os.Stat(work); !errors.Is(err, os.ErrNotExist) {
		t.Error("it was unpacked")
	}
	if _, err := sound(filepath.Join(work, "none"), archiveSum); err == nil {
		t.Error("an archive that is not there")
	}
	sum := sha256.Sum256(body)
	if got, err := sound(at, hex.EncodeToString(sum[:])); err != nil || !bytes.Equal(got, body) {
		t.Errorf("the right one: %v", err)
	}
}

func TestUnpacking(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	top, err := unpack(packed(t, "gnugo-3.8/a/b.c", "int x;", "gnugo-3.8/README", "words"), folder)
	if err != nil || top != filepath.Join(folder, "gnugo-3.8") {
		t.Fatalf("%s, %v", top, err)
	}
	if b, err := os.ReadFile(filepath.Join(top, "a", "b.c")); err != nil || string(b) != "int x;" {
		t.Errorf("%q, %v", b, err)
	}
	for name, body := range map[string][]byte{
		"one that leaves":  packed(t, "../out", ""),
		"two folders":      packed(t, "a/x", "", "b/x", ""),
		"a file by itself": packed(t, "x", ""),
		"nothing":          packed(t),
		"no archive":       []byte("words"),
	} {
		in := filepath.Join(t.TempDir(), "in")
		if _, err := unpack(body, in); err == nil {
			t.Errorf("%s: unpacked", name)
		}
	}
}

func TestTheConfiguration(t *testing.T) {
	t.Parallel()
	const form = "#cmakedefine SIZEOF_LONG ${SIZEOF_LONG}\n#cmakedefine HAVE_TIMES 1\n#cmakedefine HAVE_WINSOCK_IO_H\n${PRAGMAS}#define DEFAULT_LEVEL 10\n"
	for want, of := range map[string]target{
		"#define SIZEOF_LONG 8\n#define HAVE_TIMES 1\n/* HAVE_WINSOCK_IO_H is not here */\n#define DEFAULT_LEVEL 10\n":  tablet,
		"#define SIZEOF_LONG 4\n/* HAVE_TIMES is not here */\n#define HAVE_WINSOCK_IO_H 1\n#define DEFAULT_LEVEL 10\n":  computer("windows"),
		"#define SIZEOF_LONG 8\n#define HAVE_TIMES 1\n/* HAVE_WINSOCK_IO_H is not here */\n#define DEFAULT_LEVEL 10\n ": computer("linux"),
	} {
		if got := config(form, of); got != strings.TrimSuffix(want, " ") {
			t.Errorf("%s:\n%s", of.zig, got)
		}
	}
}

const list = `SET(mkpat_SRCS
    mkpat.c
    dfa.c
    ${MORE}
    )
MACRO(RUN_MKPAT OPTIONS1 OPTIONS2 PATNAME DBNAME CNAME)
BUILD_JOSEKI(gogo JG)
RUN_MKPAT(-X "" attpat attack.db apatterns.c)
RUN_MKPAT(-c -b barrierspat barriers.db barriers.c)
RUN_MKPAT_DFA(-b owl owl.dtr owl.db owl.c)
`

func TestWhatThereIsToBuild(t *testing.T) {
	t.Parallel()
	if of, err := sources(list, "mkpat"); err != nil || !slices.Equal(of, []string{"mkpat.c", "dfa.c"}) {
		t.Errorf("%v, %v", of, err)
	}
	if _, err := sources(list, "mkeyes"); err == nil {
		t.Error("a part that is not named")
	}
	openings, rest, err := planned(list, "from", "to")
	if err != nil || len(openings) != 1 || len(rest) != 10 {
		t.Fatalf("%v and %v, %v", openings, rest, err)
	}
	from, to := func(s string) string { return filepath.Join("from", s) }, func(s string) string { return filepath.Join("to", s) }
	for i, want := range [][]string{
		{"-X", "attpat", "-i", from("attack.db"), "-o", to("apatterns.c")},
		{"-c", "-b", "barrierspat", "-i", from("barriers.db"), "-o", to("barriers.c")},
		{"-D", "-m", "-b", "-t", from("owl.dtr"), "owl", "-i", from("owl.db"), "-o", to("owl.c")},
	} {
		if got := rest[7+i]; got.by != "mkpat" || !slices.Equal(got.args, want) {
			t.Errorf("%v, not %v", got.args, want)
		}
	}
	if _, _, err := planned(strings.Replace(list, "gogo JG", "gogo", 1), "from", "to"); err == nil {
		t.Error("a table named in another way")
	}
}
