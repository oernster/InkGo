// Package gnugo holds the engine program that is built into the app: GNU Go for the tablet, packed by the command
// packengine. The app runs it from its own cache folder.
package gnugo

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"remarkablepro-common/infrastructure/atomic"
)

// packed is the one place of the program's bytes. They are not in the repository: where packengine was never run the
// folder holds a word on that alone.
//
//go:embed packed
var packed embed.FS

// The files of a packed program, in packengine's folder and in the app's cache.
const (
	// Folder is where the files are, from the root of the repository.
	Folder = "internal/infrastructure/gnugo/packed"
	zipped = "gnugo.gz"
	sum    = "gnugo.sha256"
	name   = "gnugo"
)

// mode lets the user of the app alone change the program and run it.
const mode = 0o700

// Program is a packed one.
type Program struct {
	zipped []byte
	sum    string // of the program as it runs, in hexadecimal digits
}

// ErrNone says that no engine program was built into the app.
var ErrNone = errors.New("no engine program is built into this app")

// BuiltIn is the program that is built in; ErrNone where there is none.
func BuiltIn() (Program, error) { return in(packed, path.Base(Folder)) }

func in(files fs.FS, folder string) (Program, error) {
	z, err := fs.ReadFile(files, path.Join(folder, zipped))
	if errors.Is(err, fs.ErrNotExist) {
		return Program{}, ErrNone
	}
	if err != nil {
		return Program{}, err
	}
	s, err := fs.ReadFile(files, path.Join(folder, sum))
	return Program{z, strings.TrimSpace(string(s))}, err
}

// Pack writes a program into a folder as BuiltIn finds it. It answers the program's checksum.
func Pack(folder string, program []byte) (string, error) {
	var z bytes.Buffer
	w, err := gzip.NewWriterLevel(&z, gzip.BestCompression)
	if err != nil {
		return "", err
	}
	if _, err := w.Write(program); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	s := digest(program)
	if err := atomic.Write(filepath.Join(folder, zipped), z.Bytes()); err != nil {
		return "", err
	}
	return s, atomic.Write(filepath.Join(folder, sum), []byte(s+"\n"))
}

func digest(of []byte) string {
	s := sha256.Sum256(of)
	return hex.EncodeToString(s[:])
}

// most is how large a program may be when it is unpacked.
const most = 64 << 20

// Out has the program in a cache folder and answers its path. It is written once; one that is not byte for byte what
// was packed is written again.
func (p Program) Out(folder string) (string, error) {
	at := filepath.Join(folder, name)
	if there, err := os.ReadFile(at); err != nil || digest(there) != p.sum {
		body, err := p.unpacked()
		if err != nil {
			return "", fmt.Errorf("the engine program built in: %w", err)
		}
		if err := atomic.Write(at, body); err != nil {
			return "", fmt.Errorf("writing the engine program out: %w", err)
		}
	}
	return at, os.Chmod(at, mode)
}

func (p Program) unpacked() ([]byte, error) {
	r, err := gzip.NewReader(bytes.NewReader(p.zipped))
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(r, most))
	if err != nil {
		return nil, err
	}
	if digest(body) != p.sum {
		return nil, errors.New("it is not what its checksum says")
	}
	return body, nil
}

// Command is the program ready to be started from a cache folder. It is looked at anew each time.
func (p Program) Command(folder string) func(more ...string) (*exec.Cmd, error) {
	return func(more ...string) (*exec.Cmd, error) {
		at, err := p.Out(folder)
		if err != nil {
			return nil, err
		}
		cmd := exec.Command(at, more...)
		cmd.Dir = folder
		return cmd, nil
	}
}
