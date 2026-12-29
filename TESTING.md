# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The code shared with the other apps is tested in its own repository,
`reMarkablePro-common`, with its own gate. Run every app's gate after changing
it.

## The gate

```powershell
.\test.ps1
```

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree. The formatting is checked
first and stops it; the rest run at the same time, each told in this order. Any
failure fails the gate:

1. `gofmt -l` over `cmd`, `internal` and `tests`: nothing may be listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor and naming every
   function short of it.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain`, `internal/application` | 100% | reachable with no device, no disk and no clock |
| `internal/infrastructure` | none | it joins the shared stores and the engine program to the app; the disk's own faults are the shared module's |
| `internal/ui` | none | the drawing is proved by the golden images in `tests/fit`, the run by `tests/run` and by the shared `ui/gameloop` tests |

## What each suite proves

`internal/domain/goban`: points and their names, strings and liberties, what a stone takes off, handicap points.

`internal/domain/area`: whose each empty point is and the worked scores of RULES.md, in half points.

`internal/domain/game`: the positions of RULES.md, each kind of refusal, passes, marking, agreeing and playing on. The rules agree with a
second referee written apart from them, slow and plain: over every opening of a few moves on the smallest
boards and over 582 games by chance.

`tests/rules`: 21 games by chance that a third referee, written in another language before the app, played and judged. At every move
the board, every point where a stone may go and the score are compared.

`internal/application`: every page and every act on it through the desk, over stores in memory with a clock that a test moves and an engine
that says what it is told. Placing, refusals, taking back, trying, clocks, counting, the figures, the lists, answers that come late, are not
legal or do not come.

`internal/infrastructure/gtp`: the whole conversation with an engine program, held with a small stand-in that the test itself builds: what
it is told, how each strength picks its move, a program that says nothing, says nonsense or ends.

`internal/infrastructure/gnugo`: the program written out once, checked before each start and written again when it differs.

`internal/infrastructure/kept`: the app ended after every kind of action and opened again; damaged files set aside; the files of every
release so far opened; a log that names nobody.

`internal/ui/look`: stones and empty points told apart by grey alone; stones that never touch; a picture that is missing; every picture in
SOURCES.md with its checksum; what About says with and without the engine program.

`cmd/packengine`: any other archive refused, a file in it that would leave the folder refused, the list of what is to
be built read from GNU Go's own.

`tests/run`: the whole app on a fake screen: a stone and the computer's answer, two taps on the full board. Turns, the pen, the clock's
pace and a search that fails are proved by the shared `ui/gameloop` tests, on a small game made up for them.

`tests/fit`: every kind of page in both layouts is held to its golden image, with no word cut and every place that answers large enough
for a finger and clear of the others. Every point of every board answers a tap; those of the full board are 80 px wide.

`tests/structural` runs the shared guards over this tree and two of its own: no grade for the computer and no network. Each guard is proved by
a planted violation.

## What the tests never do

They never reach the network, the tablet or the wall clock for a verdict. They do not start GNU Go, which has a run by hand below. They
do not say how a strength fares against a person.

How the colours, the wood and the text read on the panel is checked by hand on a real tablet.

## GNU Go by hand

These hold GNU Go 3.8 itself against the rules and the strengths against each other, through the same code as the app's. They need it built for
this computer: `cmd/packengine` with `-here <file>`, see [DEVELOPMENT.md](DEVELOPMENT.md#the-computer-player).

```powershell
$env:INKGO_GNUGO = '<file>'; go test -count=1 -v -timeout 0 ./tests/engine; Remove-Item Env:INKGO_GNUGO
```

- **The positions of RULES.md:** GNU Go allows and refuses the same stones in P-1 to P-7: P-2's ninth move and P-3's sixth are refused, P-4's
  third is allowed.
- **Games by chance:** 20 on each board, 34,293 moves. Before every move its board and every open point are compared
  with the app's.
- **Dead stones:** in P-8 it names C2, which gives Black by 13.5; told to clean up it takes the stone.

It allowed two things that the rules refuse. The test knows both and fails on any third:

- taking off one's own stones where that brings back an earlier board. In P-4, White on A3, B3, B2 and B1: Black A1, White passes, Black A2
  takes off both black stones and the first board is back;
- in games of more than 500 moves, some other moves that bring back an earlier board: it then no longer knows every board of the game.

The app never plays either, since its own rules check each answer.

### The strengths

```powershell
$env:INKGO_GNUGO = '<file>'; go test -count=1 -v -timeout 0 -run Strengths ./tests/engine -board 0 -games 1000; Remove-Item Env:INKGO_GNUGO
```

`-board` is 0, 1 or 2 for 9 x 9, 13 x 13 and 19 x 19. Each strength plays the one below it, colours in turn, komi 7.5. GNU Go at strength 4 names
the dead stones; the app's rules count. A strength has to win 60 of 100 (FR-085). Measured on a computer:

| Board | Games a pair | 2 against 1 | 3 against 2 | 4 against 3 |
|---|---|---|---|---|
| 9 x 9 | 1000 | 717 to 283 | 632 to 368 | 809 to 191 |
| 13 x 13 | 200 | 166 to 34 | 137 to 63 | 172 to 28 |
| 19 x 19 | 100 | 100 to 0 | 66 to 34 | 92 to 8 |

These figures say how the strengths compare with each other, nothing more.

## Long runs by hand

The first plays 20 times as many games by chance against the slow referee. The second plays through another file of games, one a line in the
form of `tests/rules/testdata/games.jsonl`:

```powershell
go test ./internal/domain/game -long -timeout 0
```

```powershell
go test ./tests/rules -games <file>
```

A file of 5,825 games with 218,050 moves passed.

## Golden images

A deliberate change to a page is drawn again with `-update`, then each image
in `tests/fit/testdata` is looked at before it is kept. They are a fifth of the page's size.

```powershell
go test ./tests/fit/ -update
```

## Timing on the tablet

`tests/speed` times each page, the points where a stone may go after 400 moves and opening a game of 400 moves. It holds no checks: read the times against the
NFR-SPEED lines of REQUIREMENTS.md. Close every other app first. Now and then the tablet runs up to five times slower for two or three
seconds, whatever it is asked, so run it several times and tell a slow moment from a slow page.

```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go test -c -o build/speed.test ./tests/speed; Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

```powershell
scp build/speed.test root@<tablet address>:/home/root/speed.test
```

```powershell
ssh root@<tablet address> "chmod +x /home/root/speed.test; /home/root/speed.test -test.run=NONE -test.bench=. -test.benchtime=2x; rm /home/root/speed.test"
```

## Running part of the suite

```powershell
go test ./internal/application/...
```

```powershell
go test -run TestPositionalRepetition ./internal/domain/game/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
