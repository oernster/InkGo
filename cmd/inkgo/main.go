// Command inkgo is the composition root: it builds every adapter, hands them to the run loop and owns nothing else.
package main

import (
	"context"
	"errors"
	"image"
	"math/rand/v2"
	"os"
	"os/signal"
	"syscall"
	"time"

	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameloop"
	"remarkablepro-common/ui/screens"

	"inkgo"
	"inkgo/internal/application"
	"inkgo/internal/infrastructure/gnugo"
	"inkgo/internal/infrastructure/gtp"
	"inkgo/internal/infrastructure/kept"
	"inkgo/internal/ui/look"
	"inkgo/internal/ui/paint"
)

const appName = "inkgo"

func main() {
	os.Exit(run())
}

func run() int {
	session, ok := launch.Start(appName, inkgo.Version, image.Pt(screens.ShortSide, screens.LongSide))
	if !ok {
		return 1
	}
	defer session.End()
	log := session.Log

	program, err := gnugo.BuiltIn()
	opponent := err == nil
	if err != nil && !errors.Is(err, gnugo.ErrNone) {
		log.Printf("the engine program: %v", err)
	}
	engine := gtp.New(program.Command(session.Cache), rand.Uint64)
	defer engine.Close()

	// From here only what is built into the binary can end the run.
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkgo.Manifest, Logo: inkgo.Logo, Subtitle: application.Motto, Version: inkgo.Version,
		Licence: inkgo.Licence, Address: inkgo.LicenceAddress, Credits: look.Credits(opponent),
	})
	if err != nil {
		log.Printf("about: %v", err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	art, err := look.New(fonts)
	if err != nil {
		log.Printf("%v", err) // the look that needs no picture stands in
	}
	// A clock that goes on while the tablet sleeps, which the one Go measures by does not.
	now := func() time.Time { return time.Now().Round(0) }
	deps, keeper := kept.In(session.Config, now, rand.Uint64, log)
	desk := application.Open(deps, keeper, opponent)

	// The search is told apart in the log, since the page says only that the computer gave no answer.
	thinker := application.NewThinker(engine)
	think := func(j application.Job, halted func() bool) (application.Answer, error) {
		a, err := thinker.Think(j, halted)
		if err != nil && !halted() {
			log.Printf("the engine program: %v", err)
		}
		return a, err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	gameloop.New(gameloop.Tablet{
		Screen: session.Screen, Log: log, After: time.After, Awake: awake.New(appName, log).Hold, Info: info,
	}, paint.New(fonts, art, info.About).App(desk, think)).Run(ctx)
	return 0
}
