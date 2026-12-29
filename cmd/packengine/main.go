// Command packengine makes the engine program that is built into the app: it builds GNU Go 3.8 for the tablet from its
// source with the Zig compiler and packs it where the app embeds it.
//
//	go run ./cmd/packengine -archive gnugo-3.8.tar.gz -zig path/to/zig -work an/empty/folder
//
// With -here it writes GNU Go for this computer to a file as well, for the tests of tests/engine. DEVELOPMENT.md has
// where the archive and the compiler are from.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"inkgo/internal/infrastructure/gnugo"
)

// archiveSum is the SHA-256 of gnugo-3.8.tar.gz as the GNU project hands it out. No other archive is built.
const archiveSum = "da68d7a65f44dcf6ce6e4e630b6f6dd9897249d34425920bfdd4e07ff1866a72"

func main() {
	archive := flag.String("archive", "", "the source of GNU Go 3.8 as it was downloaded")
	zig := flag.String("zig", "", "the program of the Zig compiler")
	work := flag.String("work", "", "a folder for what is made on the way")
	here := flag.String("here", "", "where to write GNU Go for this computer, if it is wanted")
	flag.Parse()
	if *archive == "" || *zig == "" || *work == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*archive, *zig, *work, *here); err != nil {
		fmt.Fprintln(os.Stderr, "packengine:", err)
		os.Exit(1)
	}
}

func run(archive, zig, work, here string) error {
	body, err := sound(archive, archiveSum)
	if err != nil {
		return err
	}
	if zig, err = filepath.Abs(zig); err != nil {
		return err
	}
	if work, err = filepath.Abs(work); err != nil {
		return err
	}
	source, err := unpack(body, filepath.Join(work, "source"))
	if err != nil {
		return fmt.Errorf("unpacking %s: %w", archive, err)
	}
	b := builder{zig: zig, source: source, work: work}
	program, err := b.all(here)
	if err != nil {
		return err
	}
	sum, err := gnugo.Pack(filepath.FromSlash(gnugo.Folder), program)
	if err != nil {
		return err
	}
	fmt.Printf("packed %d bytes in %s, SHA-256 %s\n", len(program), gnugo.Folder, sum)
	return nil
}

var errOther = errors.New("this is not the archive that was checked: its SHA-256 is")

// sound reads an archive, refusing any but the one with that checksum.
func sound(archive, want string) ([]byte, error) {
	body, err := os.ReadFile(archive)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(body)
	if got := hex.EncodeToString(sum[:]); got != want {
		return nil, fmt.Errorf("%w %s, not %s", errOther, got, want)
	}
	return body, nil
}
