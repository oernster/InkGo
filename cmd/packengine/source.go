package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const dirMode, fileMode = 0o755, 0o644

// unpack puts the files of an archive into a folder and answers the one folder that they are all in.
func unpack(archive []byte, folder string) (string, error) {
	z, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return "", err
	}
	top := ""
	for in := tar.NewReader(z); ; {
		h, err := in.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		name := filepath.FromSlash(path.Clean(h.Name))
		if !filepath.IsLocal(name) {
			return "", fmt.Errorf("%s leaves the folder", h.Name)
		}
		first, _, inside := strings.Cut(name, string(filepath.Separator))
		if !inside || top != "" && first != top {
			return "", fmt.Errorf("%s is not in one folder with the rest", h.Name)
		}
		top = first
		at := filepath.Join(folder, name)
		if err := os.MkdirAll(filepath.Dir(at), dirMode); err != nil {
			return "", err
		}
		body, err := io.ReadAll(in)
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(at, body, fileMode); err != nil {
			return "", err
		}
	}
	if top == "" {
		return "", errors.New("there is nothing in it")
	}
	return filepath.Join(folder, top), nil
}

// target is what is built for: Zig's name of it, how many bytes a long has there and which of the things GNU Go asks
// about are there. More is what linking needs.
type target struct {
	name, zig string
	long      int
	has       []string
	more      []string
}

var unix = []string{
	"HAVE_SYS_TIME_H", "HAVE_SYS_TIMES_H", "HAVE_SYS_TYPES_H", "HAVE_GETTIMEOFDAY", "HAVE_TIMES", "HAVE_UNISTD_H", "HAVE_USLEEP",
	"HAVE_VSNPRINTF", "TIME_WITH_SYS_TIME",
}

var tablet = target{"tablet", "aarch64-linux-musl", 8, unix, []string{"-lm", "-static", "-s"}}

// computer is this computer, on which the programs run that make GNU Go's tables. Only Windows was tried.
func computer(system string) target {
	if system == "windows" {
		return target{"here", "x86_64-windows-gnu", 4, []string{
			"HAVE_SYS_TIME_H", "HAVE_SYS_TYPES_H", "HAVE_GETTIMEOFDAY", "HAVE_UNISTD_H", "HAVE_USLEEP", "HAVE_VSNPRINTF",
			"HAVE_WINSOCK_IO_H", "TIME_WITH_SYS_TIME",
		}, []string{"-lws2_32"}}
	}
	return target{"here", "native", 8, unix, []string{"-lm"}}
}

var asked = regexp.MustCompile(`#cmakedefine (\w+)[^\n]*`)

// config is GNU Go's config.h for a target, from the form it has for the program CMake.
func config(form string, t target) string {
	form = strings.ReplaceAll(form, "${PRAGMAS}", "")
	return asked.ReplaceAllStringFunc(form, func(s string) string {
		switch name := asked.FindStringSubmatch(s)[1]; {
		case name == "SIZEOF_LONG":
			return fmt.Sprintf("#define %s %d", name, t.long)
		case slices.Contains(t.has, name):
			return "#define " + name + " 1"
		default:
			return "/* " + name + " is not here */"
		}
	})
}

// sources are the C files that a CMakeLists.txt names for a part of GNU Go.
func sources(list, part string) ([]string, error) {
	m := regexp.MustCompile(`(?s)SET\(` + regexp.QuoteMeta(part) + `_SRCS(.*?)\)`).FindStringSubmatch(list)
	if m == nil {
		return nil, fmt.Errorf("no sources of %s are named", part)
	}
	return slices.DeleteFunc(strings.Fields(m[1]), func(s string) bool { return !strings.HasSuffix(s, ".c") }), nil
}

// rules are the words of every use of a macro in a CMakeLists.txt, those in quotes that say nothing left out.
func rules(list, macro string) (out [][]string) {
	for _, m := range regexp.MustCompile(`(?ms)^`+macro+`\((.*?)\)`).FindAllStringSubmatch(list, -1) {
		out = append(out, strings.Fields(strings.ReplaceAll(m[1], `""`, "")))
	}
	return out
}
