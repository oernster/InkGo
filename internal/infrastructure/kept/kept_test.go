package kept

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/infrastructure/gamefiles"
	"remarkablepro-common/testkit"

	"inkgo/internal/application"
	"inkgo/internal/domain/goban"
)

func seven() uint64 { return 7 }

// run is the app on files, which a test may end at any moment by opening another on them.
type run struct {
	t      *testing.T
	folder string
	clock  *testkit.Clock
	log    testkit.Log
	*application.Desk
}

func opened(t *testing.T, folder string) *run {
	r := &run{t: t, folder: folder, clock: testkit.NewClock()}
	r.killed()
	return r
}

func (r *run) killed() {
	deps, keeper := In(r.folder, r.clock.Now, seven, &r.log)
	r.Desk = application.Open(deps, keeper, false)
}

// text is what was played in the open game.
func (r *run) text() string { return strings.Join(r.Sit.Game().Texts(), ", ") }

// taps taps a point close to it.
func (r *run) taps(name string) {
	r.Do(application.Point, slices.IndexFunc(r.Table().Board.Points(), func(p goban.Point) bool { return p.Name() == name }))
}

// FR-003 and FR-006: whatever was done last is there after the app was ended at once, once and no more.
func TestEndedAfterEveryAction(t *testing.T) {
	t.Parallel()
	r := opened(t, t.TempDir())
	for _, a := range []tap.Tap{tap.On(gamedesk.GoNew, 0), tap.On(application.SetClock, int(gameclock.Total)), tap.On(application.SetLetters, 1), tap.On(gamedesk.Start, 0)} {
		r.Do(a.Do, a.At)
		r.killed()
	}
	r.Do(gamedesk.Resume, 0)
	var played []string
	want := ""
	for _, name := range []string{"E5", "C3", "G3", "C7"} {
		r.taps(name)
		played = append(played, name)
		want = strings.Join(played, ", ")
		if r.killed(); r.Page() != gamedesk.Play || r.text() != want {
			t.Fatalf("page %v with %q, want %q", r.Page(), r.text(), want)
		}
		r.Do(gamedesk.Resume, 0)
	}
	r.Do(gamedesk.Resign, 0)
	r.Do(gamedesk.Yes, 0)
	said := r.Table().Said
	if r.killed(); r.text() != want || r.Table().Said != said || !strings.Contains(said, "resigned") {
		t.Errorf("%q says %q, before it said %q", r.text(), r.Table().Said, said)
	}
}

// copied is a folder that holds what a release kept.
func copied(t *testing.T, release string) string {
	t.Helper()
	to := t.TempDir()
	if err := os.CopyFS(to, os.DirFS(filepath.Join("testdata", release))); err != nil {
		t.Fatal(err)
	}
	return to
}

// NFR-DATA-002: what each release kept opens in this one.
func TestFilesOfEveryRelease(t *testing.T) {
	t.Parallel()
	releases, err := os.ReadDir("testdata")
	if err != nil || len(releases) == 0 {
		t.Fatal(len(releases), err)
	}
	for _, release := range releases {
		r := opened(t, copied(t, release.Name()))
		if r.Page() != gamedesk.Play || r.text() != "D4, F6, C3" || r.Note() != "" {
			t.Errorf("%s opens at page %v with %q, saying %q", release.Name(), r.Page(), r.text(), r.Note())
		}
		if r.Do(gamedesk.GoHome, 0); r.Front().Games != "3 kept" {
			t.Errorf("%s has %s", release.Name(), r.Front().Games)
		}
	}
}

// FR-007: a file that is damaged or tells of a rule there is not is set aside, not lost.
func TestADamagedFile(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		file string
		harm func(string) string
	}{
		{gamefiles.StateFile, func(s string) string { return s[:min(100, len(s)-1)] }},
		{"games/1.json", func(s string) string { return s[:100] }},
		{"games/1.json", func(s string) string { return strings.Replace(s, `"Rules":1`, `"Rules":9`, 1) }},
	} {
		folder := copied(t, "1.0.0")
		at := filepath.Join(folder, filepath.FromSlash(c.file))
		body, err := os.ReadFile(at)
		if err != nil {
			t.Fatal(err)
		}
		harmed := c.harm(string(body))
		if harmed == string(body) {
			t.Fatalf("%s was not harmed", c.file)
		}
		if err := os.WriteFile(at, []byte(harmed), 0o600); err != nil {
			t.Fatal(err)
		}
		r := opened(t, folder)
		if r.Page() != gamedesk.Front || r.Note() == "" {
			t.Errorf("%s: page %v, saying %q", c.file, r.Page(), r.Note())
		}
		beside, err := filepath.Glob(at + "*")
		kept := false
		for _, b := range beside {
			body, readErr := os.ReadFile(b)
			kept = kept || readErr == nil && string(body) == harmed
		}
		if err != nil || !kept {
			t.Errorf("%s was not kept: %q, %v", c.file, beside, err)
		}
	}
}

// NFR-LOG-001: no player's name reaches the log.
func TestTheLogNamesNobody(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	r := opened(t, folder)
	if err := os.WriteFile(filepath.Join(folder, gamefiles.StateFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	r.killed()
	if !r.log.Says("remembered") || r.log.Says("Player") {
		t.Error("the log does not say what happened, else it names a player")
	}
}
