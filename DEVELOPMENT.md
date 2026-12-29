# Development

How to work on InkGo from source and put it on the tablet. Every command
is PowerShell, run from the repository root unless it says otherwise. Every
script also has a twin for macOS and Linux: `test.sh`, `build.sh`,
`deploy.sh <tablet address>` and `common.sh --check`.

## Tools

| Tool | For | Where |
|---|---|---|
| Go 1.26 | building and testing | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |
| OpenSSH client (`ssh`, `scp`) | deploying to the tablet | built into Windows 10 and 11 |
| Zig 0.17.1 | building the computer player, GNU Go | https://ziglang.org/download/ |

`staticcheck` needs no install: the gate fetches it through `go run` the first
time, so that first run needs the network. Deploying needs the tablet in
developer mode with xovi and AppLoad 0.6.0, reachable over SSH by key; the
shared module's
[SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md)
covers it step by step.

## Getting the source

```powershell
git clone https://github.com/oernster/InkGo.git
```

```powershell
Set-Location InkGo
```

It builds against the shared module, which `go.mod` reaches through a `replace`
directive pointing at `../reMarkablePro-common`. `build.ps1`, `test.ps1` and
`deploy.ps1` each run `common.ps1` first, which clones the module there when it
is missing. A copy already there is used as it is; update it yourself:

```powershell
git -C ..\reMarkablePro-common pull
```

## The computer player

GNU Go's bytes are not in the repository. A clone without them builds and passes its tests; the app then offers no computer to play
against. To pack it, download `gnugo-3.8.tar.gz` from the [GNU project](https://ftp.gnu.org/gnu/gnugo/gnugo-3.8.tar.gz) or from an InkGo
release, unpack Zig and run:

```powershell
go run ./cmd/packengine -archive <gnugo-3.8.tar.gz> -zig <zig.exe> -work build\engine
```

It refuses any other archive by its checksum. It builds the makers of GNU Go's tables for this computer, has them write the tables, builds the
program for the tablet and packs it into `internal\infrastructure\gnugo\packed`, from where `go build` takes it. The same archive gives the same
bytes from whatever folder; that folder has to be new or empty. It took under a minute on a computer with 24 threads.

The compiler's flags matter. GNU Go counts on numbers that wrap round: with plain `-O2` it stops on its first move.
`cmd/packengine/build.go` says which flags prevent that.

With `-here <file>` it also writes GNU Go for this computer, which [TESTING.md](TESTING.md#gnu-go-by-hand) uses.

## Testing

```powershell
.\test.ps1
```

[TESTING.md](TESTING.md) says what it runs and how to read the result.

## Building

```powershell
.\build.ps1
```

It builds nothing where GNU Go is not packed. To build an app for two people only, which is never released:

```powershell
.\build.ps1 -WithoutComputer
```

`build.sh` takes `--without-computer` for the same. Both say at the end whether the computer player is in it.

The steps are the shared module's `build-app.ps1`. In order, it:

1. Runs `test.ps1`; a failure stops the build.
2. Reads `VERSION`.
3. Empties `build\inkgo`.
4. Builds `cmd/inkgo` for `linux/arm64` with no C code into
   `build\inkgo\inkgo`.
5. Scales the logo into the launcher icon with `cmd/genicon`.
6. Writes the AppLoad manifest from `appload\external.manifest.json` plus the
   version.
7. Lists the three files.

## Deploying

Close InkGo first, from its own menu: a running binary cannot be replaced.

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

The computer must be online, even with the tablet on its cable: `deploy.ps1` reads the list of published
versions first and refuses a build later than the published one.

It copies the three files to `/home/root/xovi/exthome/appload/inkgo/` and
never touches what the app keeps. To be sure the tablet runs what you built,
compare the two hashes:

```powershell
(Get-FileHash build\inkgo\inkgo).Hash.ToLower()
```

```powershell
ssh root@<tablet address> "sha256sum /home/root/xovi/exthome/appload/inkgo/inkgo"
```

## Running and the log

There is no way to run it on Windows: the screen exists only inside AppLoad,
which hands it over through the `QTFB_KEY` variable. On the tablet it keeps:

| What | Where |
|---|---|
| The log | `/home/root/.cache/inkgo/inkgo.log` |
| GNU Go, once the computer has played | `/home/root/.cache/inkgo/gnugo` |
| The page showing, the look and the choices for a new game | `/home/root/.config/inkgo/state.json` |
| The players | `/home/root/.config/inkgo/players.json` |
| The games, a file each | `/home/root/.config/inkgo/games/` |
| The notes, one file for each game written about | `/home/root/.config/inkgo/notes/` |

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/inkgo/inkgo.log"
```

Its pages can be drawn on a computer:

```powershell
go run ./cmd/screenshot -out build
```

## Changing the looks

The board and the stones of the wood look are made from numbers alone by a script, which needs Python with numpy and
Pillow:

```powershell
python tools\looks.py
```

It writes the pictures of `internal\ui\look\art`. Put their new checksums into [SOURCES.md](SOURCES.md); a test holds each
file to its line there. The two other looks are drawn by `internal/ui/look` as the app runs.

## Removing it

These delete the app, then everything it kept: games, players and notes included. They cannot
be undone.

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/inkgo"
```

```powershell
ssh root@<tablet address> "rm -r /home/root/.config/inkgo /home/root/.cache/inkgo"
```

## When something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "Cannot reach <address> over SSH." | the tablet is asleep, off the network or the address changed | wake it, check its address |
| "Copying the app failed" | the binary is in use | close InkGo, deploy again |
| "That could not be saved, so nothing was changed." | the file of the game could not be written | the log says why; the game stands as it was before the tap |
| "The clocks stand as they were last saved." | the app was closed or the tablet slept in a timed game | tap Go on |
| "The computer gave no answer." | GNU Go could not be started, took too long or answered what is not legal, twice | tap Try again; the log says why |
| "GNU Go is not packed, so this build would have no computer player." | `cmd/packengine` was not run in this clone | see [The computer player](#the-computer-player) |
| A file whose name ends in `.unread` | it was damaged and was moved aside | the rest goes on without it; the file is kept |
| A test passes having run nothing | the anti-virus quarantined the test binary | see the top of [TESTING.md](TESTING.md) |

## Versioning

`VERSION` holds the only version. `files.go` embeds it for About and the log; the
build writes it into the manifest.

## Cutting a release

1. `.\build.ps1` while `VERSION` still holds the published version; read the exit code. It has to say that GNU Go is built in.
2. Deploy and check the change on the tablet. `deploy.ps1` refuses a version later than the
   published one, so a tablet is never ahead of what is released.
3. Bump `VERSION`. Write the release notes in `NOTES.md` (kept out of git) and add the release
   to the top of `docs/whats-new.html`, with no date.
4. `.\build.ps1` again and read the exit code.
5. Commit, tag and push.
6. Release the tag on GitHub with the app's install package, which InkFoundry's `cmd/package`
   makes from the build. Attach `gnugo-3.8.tar.gz` as well, the archive that GNU Go was built from: its licence asks for its
   source with every copy.

InkFoundry offers the version once it is on
[the published list](https://paperdev.ink/inkfoundry/catalogue.json), which picks up a release by
itself.

## Standing rules

- A rule the app follows is written in [REQUIREMENTS.md](REQUIREMENTS.md)
  first, with a worked example.
- A piece a second app needs moves to `reMarkablePro-common`; it is never
  copied.
- The domain and application layers stay at 100% coverage.
- A golden image is redrawn only for a deliberate change, then looked at.
- The rules decide what is legal and who has won, never the engine program.
- No strength is given a kyu or dan grade; a test looks for them.
- "Go" is the board game; the language is always "the Go language" where the two could be confused.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[TESTING.md](TESTING.md) for the gate.
