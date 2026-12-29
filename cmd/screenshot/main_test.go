package main

import (
	"os"
	"path/filepath"
	"testing"

	"inkgo/internal/ui/shot"
)

// What the pages look like is held by tests/fit; this is about the files.
func TestThePicturesAreWritten(t *testing.T) {
	t.Parallel()
	in := t.TempDir()
	if err := run(in, shot.All()[:1]); err != nil {
		t.Fatal(err)
	}
	if of, err := os.ReadDir(in); err != nil || len(of) != 2 {
		t.Errorf("%d pictures: %v", len(of), err)
	}
	if run(filepath.Join(in, "nowhere"), shot.All()[:1]) == nil {
		t.Error("a folder that is not there was written to")
	}
}
