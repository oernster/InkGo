// Command screenshot draws the app's pages on a computer, for the pictures in the README and on the project site:
//
//	go run ./cmd/screenshot -out docs
//
// The folder must exist.
package main

import (
	"flag"
	"fmt"
	"image"
	"os"
	"path/filepath"

	"remarkablepro-common/infrastructure/pngfile"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameroom/shots"
	"remarkablepro-common/ui/screens"

	"inkgo"
	"inkgo/internal/ui/look"
	"inkgo/internal/ui/paint"
	"inkgo/internal/ui/shot"
)

func main() {
	out := flag.String("out", ".", "the folder the pictures are written to")
	flag.Parse()
	if err := run(*out, shot.All()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(out string, of []shot.Sample) error {
	about, err := screens.NewAbout(inkgo.Manifest, inkgo.Logo)
	if err != nil {
		return fmt.Errorf("about: %w", err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		return err
	}
	art, err := look.New(fonts)
	if err != nil {
		return err
	}
	return shots.Each(of, paint.New(fonts, art, about).Both, func(name string, img *image.RGBA) error {
		path := filepath.Join(out, name+".png")
		if err := pngfile.Save(path, img); err != nil {
			return err
		}
		fmt.Println("wrote", path)
		return nil
	})
}
