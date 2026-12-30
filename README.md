# InkGo

The board game Go on your eInk reMarkable Paper Pro device

![A finished game in landscape: a golden wooden board with slate and shell stones, a square on each point that counts and the score beside it](docs/inkgo-won-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](docs/inkgo-counting-portrait.png).*

Go, also called Weiqi or Baduk, for two people at one tablet or for one against the computer. The board fills the short
side of the screen and looks like wood. A game waits for as long as you like: put the tablet down in the middle of one and go on
another day.

> **Commercial licences available.** InkGo is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; GNU Go (the computer's play) and the third-party
> libraries keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
likes a quiet game with no sound, no advert and no clock they did not ask for.

![The front page in landscape: a game to go on with beside New game, Games, Players, Boards and stones and How to play](docs/inkgo-front-landscape.png)

## Who it is not for

- An unmodified tablet.
- Anyone who wants to play somebody on another tablet: both players sit at this one.
- A strong player looking for a match. GNU Go is an older program; how it fares against people was not measured here.
- Anyone who needs Japanese, Chinese or AGA rules: InkGo has one set of rules, described below.
- Anyone who wants to be told which move was best or to load SGF files. This release does neither.

## What it does

- **Three boards:** 9 x 9, 13 x 13 and 19 x 19.
- **Two people** at one tablet. If you sit facing each other, the page can turn to whoever moves.
- **The computer** at four strengths, from 1, the weakest. They are approximate and stand for no kyu or dan grade.
- **Placing a stone exactly:** on 19 x 19 the first tap shows where the stone would go, the second plays it. Closer shows
  nine by nine points at twice the size. On the smaller boards one tap plays. You can choose for each board.
- **Every rule kept:** a move that is not allowed is refused with the reason, down to the earlier board it would bring back.
- **The score agreed by both:** after two passes you tap the stones that are dead, see the score change and both agree. If you do not
  agree, you play on, which costs no points.
- **Handicap** of 2 to 9 stones, set for you or put down where you like. **Komi** from 0 to 20 in half points.
- **Clocks:** one fixed time, Japanese or Canadian overtime, time added for each move. They start at none.
- **Taking back:** against the computer at once, between two people only when the other agrees.
- **Try a move:** play on from the game in a branch of its own. The game itself stays as it is.
- **Casual or rated.** A rated game allows no help.
- **Players** with names written by hand or typed, their results, a local rating for each size of board.
- **Games** all kept, found by player, board, result and kind, played through move by move. An unfinished one can be deleted; a
  finished one stays.
- **Three looks:** golden wood with slate and shell stones, a plain one, one with blue and yellow stones.
- **Notes by hand** on a finished game.
- **How to play** in twelve short pages, each with a board.
- **Turns with the tablet** between a landscape and a portrait layout.

![The full board in landscape: blue lines show where a stone would go, with the buttons Play M14 and Closer](docs/inkgo-look-first-landscape.png)

Every move is saved before it is shown. A clock is drawn again every few seconds, so the figure on the page may be up to 10 seconds
old; the clock itself is not. When nobody has touched the tablet for five minutes a timed game pauses.

A rating is worked out on this tablet from its own games. It says nothing beyond them. Games against the computer, with a guest or
with a handicap change no rating.

It asks for no account, has no active AI in the software and never opens a network connection.

### The rules it plays

Tromp-Taylor rules: your score is your stones on the board and the empty points only they reach. No move may bring back an earlier
board of the game. A move may take off two or more of your own stones; InkGo asks first. Stones taken count for nothing.
[RULES.md](RULES.md) names where each rule was read.

### The computer

It is GNU Go 3.8, built into the app. Measured on the tablet by itself, a move at strength 4 took at most about 3 seconds on 9 x 9
and 6 seconds on 19 x 19; the others took at most 1.2 seconds on 19 x 19. A rare move may take longer. The whole app has not been
timed there yet. InkGo's own rules check every move it makes.

## Built with

| Part | With |
|---|---|
| Language | the Go language 1.26, one binary with no C code of its own |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| The computer's play | [GNU Go 3.8](https://www.gnu.org/software/gnugo/), a program of its own that InkGo starts |
| Boards and stones | drawn for InkGo; [SOURCES.md](SOURCES.md) lists every picture |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/InkGo/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick InkGo and press Install.
4. Open AppLoad on the tablet and start InkGo.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/InkGo.git
Set-Location InkGo
.\build.ps1 -WithoutComputer
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/InkGo.git
cd InkGo
./build.sh --without-computer
./deploy.sh <tablet address>
```

Built so, it is for two people only. GNU Go is not in the repository;
[DEVELOPMENT.md](DEVELOPMENT.md#the-computer-player) says how to build it in.

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [RULES.md](RULES.md): the rules of the game, each with its source
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

InkGo takes about 12 MB. The first game against the computer writes GNU Go out beside it, another 7 MB. InkFoundry keeps the old copy
until an update is in place, so an update needs about twice the 12 MB for a moment.

Your games and notes are kept as well and grow slowly. It does not watch the room left, so about 50 MB free is a sensible amount.

## Supporting the project

InkGo is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to InkGo" width="120"></a>

## Licence

© Oliver Ernster. InkGo is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

GNU Go is © the Free Software Foundation, under the GNU General Public License, version 3 or later. The archive of its source is
attached to each release. The `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts keep their own terms.
[NOTICE.md](NOTICE.md) says what each licence covers. InkGo is not connected with the GNU project or with any Go association.
