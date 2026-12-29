# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md), the rules of the game with their sources in [RULES.md](RULES.md). The
approved screens are the golden images in `tests/fit/testdata`, one for each layout.
[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md) says what was chosen, over what and at what cost.

"Go" here is the board game; the programming language is "the Go language".

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, the shared `ui/theme`; pure hues, black, white and greys only. The wooden board and its stones are pictures and keep their own | the same guard; the shared `ui/theme` tests |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | The rules say what is legal and who has won; the engine program is never asked | `TestAnswersThatAreNoMoves` in `internal/application` |
| I-7 | The rules agree with a second referee written apart from them | `TestBothRulesAgreeOnEveryOpening` and `TestBothRulesAgreeOnChanceGames` in `internal/domain/game`; `tests/rules` with games of a third |
| I-8 | No earlier board comes back: boards are compared whole, never by a key | the same tests |
| I-9 | Scores, komi and margins are whole numbers of half points | `TestWorkedScores` in `internal/domain/area` |
| I-10 | An action is saved before it is shown; one that cannot be saved did not happen | `TestEndedAfterEveryAction` in `internal/infrastructure/kept`; the shared `application/sitting` tests |
| I-11 | An answer of the computer that belongs to a position no longer there is dropped | `TestTakingBackAgainstTheComputer`; the shared `ui/gameloop`: `TestASearchIsHalted` |
| I-12 | Without an engine program no page speaks of a computer to play against | `TestNoEngineNoComputer` in `internal/application` |
| I-13 | The engine program that runs is byte for byte the one that was built in | `TestWrittenOutOnce` in `internal/infrastructure/gnugo` |
| I-14 | It is built from one archive alone, known by its checksum | `TestAnotherArchiveIsRefused` in `cmd/packengine` |
| I-15 | Ratings and results are worked out from the games kept, never stored beside them | the shared `application/gamebook` tests |
| I-16 | Every page draws as its golden image; no word is cut; every place that answers a tap is large enough and lies on no other; every point of the board answers | `tests/fit` |
| I-17 | Black, White and an empty point differ by grey alone in every look | `TestToldApartWithoutColour` in `internal/ui/look` |
| I-18 | InkGo opens no network connection | `TestNoNetwork` in `tests/structural`, over everything the binary is built from |
| I-19 | No text of the app gives the computer a grade | `TestNoGrades` in `tests/structural` |
| I-20 | The log names no player | `TestTheLogNamesNobody` in `internal/infrastructure/kept` |

## 2. Layers

```
internal/domain/
  goban                     the board: points and their names, strings, liberties, what a stone takes off
  area                      counting: whose each empty point is, scores in half points
  game                      a game: its moves, what is legal, passes, dead stones, the agreement, its end
internal/application        what the app does: the Desk, which answers a tap and gives each page as a view; the
                            Engine it asks for the computer's moves
  sample                    the desk over stores in memory with an engine that says what it is told, for the tests and
                            the pictures
internal/infrastructure/
  gtp                       the engine: a program asked over the Go Text Protocol; how each strength plays
  gnugo                     GNU Go's bytes, built in; written out and checked before each start
  kept                      where games, players, notes and state are kept
internal/ui/
  look                      the three looks: boards and stones at any size, their marks
  paint                     the board and the pages that are this game's own, in both layouts, on the shared pages
  shot                      one of each kind of page, for the golden images and the pictures
cmd/inkgo                   the composition root
cmd/packengine              builds GNU Go for the tablet from its source and packs it for `gnugo`
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the pages as pictures
tools/looks.py              makes the pictures of the wood look
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
tests/fit                   every page in both layouts, held to its golden image; every point tapped
tests/run                   the whole app on a fake screen
tests/rules                 the rules against games of another referee
tests/engine                GNU Go itself against the rules; the strengths against each other; by hand
tests/structural            the shared guards over this tree, with the network and the grades
tests/speed                 the pages and the rules timed, run on the tablet
```

## 3. How it runs

### 3.1 The rules

A `game.Game` is a value that never changes: playing a move gives a new one. It holds every board the game has had, so a move that
would bring one back is found by comparing whole boards. A game is kept as the words of its moves and played through again when it is
opened, never trusted as a position.

Two passes open the counting. Marking dead stones, both agreeing and playing on are moves of the game like any other, so the app that is
killed in the middle of counting opens there again. Four passes end the game with the board as it stands.

### 3.2 A tap

One goroutine, the shared `ui/gameloop`, owns the desk and the screen. A frame records the places on it that answer as it is drawn, so what is
drawn and what answers cannot differ. `Desk.Do` takes the act, the shared `sitting` saves what came of it, then the page is drawn from a
fresh view. After a stone only the parts of the page that changed are shown again.

Each point of the board has two places: one close to it, where a stone may be played at once; one as far as half the way to the next
point, where a tap shows the stone first.

### 3.3 The computer's move

When there is something for the computer to do the loop asks the desk for a `Job`: a move, else which stones are dead. It is worked on by a
goroutine of its own. `application.Thinker` asks the `Engine` with the whole game, then plays the answer in the rules. An answer that is
late, wrong or not legal ends the program; it is started afresh and asked once more, at its quickest level. If that fails too the page says so with Try again and
Play on as two people. Leaving the game, taking back or closing ends the search.

### 3.4 The engine program

`gtp` starts the program on the first question, keeps it running and ends it with the app. Before each question it plays the whole game
through in it. The three lower strengths ask for the program's list of best moves, leave out what the rules do not allow and draw one by its
weight. The strongest takes the program's own move. A question has the share of the clock that the job gives it, never more than a minute;
less than 16 KB of an answer is read.

The program is packed into the binary. `gnugo` writes it to the app's cache folder once, looks at its checksum before every start and writes it
again if it differs.

### 3.5 Clocks

A clock is worked out from the time a turn began; nothing counts down. The loop looks at it every few seconds and redraws the page
where the figure changed. The tablet is held awake only while a clock runs or the computer searches. After five minutes without a touch the
game pauses. No clock runs while the score is agreed.

### 3.6 What is kept

| File | Holds |
|---|---|
| `~/.config/inkgo/state.json` | the page showing, the choices for a new game, the look, how stones are placed on each board, the pens as they were last left |
| `~/.config/inkgo/players.json` | the players with their names, handwriting included |
| `~/.config/inkgo/games/` | a file for each game: who sat where, what was chosen, every move with the clocks after it, how it ended |
| `~/.config/inkgo/notes/` | one file for the notes on each game |
| `~/.cache/inkgo/gnugo` | the engine program, once the computer has played |

Every file is written whole or not at all. One that cannot be read or that holds what the rules do not know is moved aside and
kept, its name ending in `.unread`; the front page says so.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/played`, `infrastructure/gamefiles` | a game as it is kept, whatever its rules; the files of games and players |
| `application/gamebook`, `domain/rating` | the players with their figures and ratings, worked out from the games |
| `application/sitting`, `domain/gameclock` | a game being played: clocks, taking back, pausing, every action saved first |
| `application/gamedesk` | what every board game's app does the same: its pages, players, names, lists, questions and what it remembers |
| `ui/gameroom`, `ui/gamepage`, `ui/spots` | every page that is the same in such an app; the head and foot of a page, seats, buttons, signs, the menu; what is drawn is what answers |
| `ui/gameloop` | the run: turns, taps, the pen, the clock and the search beside them |
| `application/notebook`, `ui/writing`, `domain/ink`, `infrastructure/notebooks` | notes by hand; names written by hand |
| `ui/keys`, `domain/letters` | a name typed |
| `infrastructure/launch`, `statefile`, `atomic`, `awake`, `genicon`, `pngfile` | the start, the state kept, files written whole, staying awake, the launcher icon, the pictures |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, About and the licence |
| `testkit`, `testkit/deskkit`, `archtest` | golden images, the fake screen with a whole app on it, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| How earlier boards are compared | whole | by a key alone | two boards with one key would refuse a legal move |
| Marking and agreeing | moves of the game | a state beside it | one way to save, to open again and to play through |
| The engine | a program of its own, spoken to over a pipe | its C code linked in | the binary stays without C; a fault or a wait in it ends that program alone |
| What it is told | the whole game before each question | each move as it comes | taking back, a restart and an answer dropped need no care of their own; it costs a moment in a long game |
| Which of its moves a weaker strength plays | one drawn from its best by weight | its quickest level alone | that level was hardly weaker than the strongest |
| Its bytes | made from its source, kept out of git, told by `cmd/packengine` | in the repository | a clone stays small and is built and tested without it |
| The computer's games | change no rating | rated | its strength has not been measured against people |
| The wood look | pictures made by a script | drawn as the app runs | wood takes the tablet too long to work out |
| A look whose picture is missing | high contrast stands in | the app stops | a game can go on without wood |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
