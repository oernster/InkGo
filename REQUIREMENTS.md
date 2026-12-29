# InkGo: Requirements

What InkGo does, rule by rule. Phase 1 is built: Appendix B names the test behind each of its rules. Phases 2 and 3 are
written down but not built, so nothing in the app does what they say.

**Two things called Go.** InkGo is an app for **Go the board game**, also known as Weiqi, Baduk and Igo. It is written
in **the Go language**. In this document "Go" alone always means the board game; the programming language is always
"the Go language". The app's own screens speak of the board game only.

## 1. Introduction

### 1.1 Purpose

A Go board for the reMarkable Paper Pro: two people play on one tablet or one plays against the computer, on 9 x 9, 13 x 13
or 19 x 19, with the rules kept, the score counted and the game saved at every step. Later releases add review of a finished
game, positions set up by hand, SGF files and study.

### 1.2 Intended audience

Whoever plays on the tablet and whoever builds and maintains the app.

### 1.3 Scope

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | The whole game under one ruleset: three board sizes, handicap, komi, placing a stone exactly, scoring agreed by both, players, clocks, taking back, trying a move, the computer as opponent, saved games, results and local ratings, three looks, how to play |
| 2 | 1.1.0 | A finished game replayed and reviewed, branches with marks and comments, positions set up by hand, overlays worked out from the rules, analysis by an engine program, SGF in and out, a full copy |
| 3 | 1.2.0 | Puzzles, lessons, reference, collections, more looks, AGA rules, New Zealand rules, Japanese rules once they can be specified |

Won't this time:

- Chinese rules: the texts read contradict themselves on repetition and on disputes (`RULES.md`, section 2).
- Korean and Ing rules: no text of theirs has been read.
- Custom rules put together by the player: a mixture has no text that says how it ends.
- Boards of other sizes than 9, 13 and 19.
- Games between two tablets.
- Kyu and dan grades worked out from local results: nothing here can calibrate them.
- Advice on influence, ladders, nets, cuts or capturing races from rules of thumb.
- Exact placing with nudging arrows: Closer (FR-043) serves that.
- A strip drawn upside down for a player on the far side of the table: the whole page can turn instead (FR-034).

Out of scope (decided, not deferred):

- Any server, account, telemetry or cloud engine; training a network on the tablet.
- An engine program of this project's own: GNU Go is built in.
- Settling a disputed group by an engine's estimate.
- Offering a draw, as chess has it: under these rules a tie comes from the score alone.
- Official grades or claims to them.
- Animation, sound and stones drawn in three dimensions as the app runs.
- Choosing the layout by hand: it follows the way the tablet is held (FR-005).
- Text written by AI in the lessons and the reference: they quote named sources.
- Betting and prizes.

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Go | The board game, never the programming language |
| Tablet | The reMarkable Paper Pro this runs on |
| Point | A crossing of two lines, where a stone may stand; named as Q16, a letter without I and a number from the bottom |
| Pitch | The distance between two neighbouring lines, in pixels |
| String | Stones of one colour joined side by side. "Group" is used only of what players call alive or dead |
| Liberty | An empty point beside a string |
| Position | The colour of every point; who is to move is not part of it |
| Repetition rule | No move may bring back an earlier position of the game: positional superko |
| Self-capture | A move that takes off the mover's own string |
| Prisoner | A stone taken off the board. It changes no score under the rules of 1.0.0 |
| Komi | Points added to White's score, held in half points |
| Handicap | Stones that Black puts down before White's first move |
| Dead | Agreed by both players to be taken off before counting |
| Neutral | An empty point that counts for nobody |
| Seki | Strings of both colours that neither player can attack without loss; their shared points are neutral |
| Marking | One set of strings proposed as dead. Any change makes a new marking |
| Preview | A stone shown where it would go; the move is not made |
| Rated game | A game between two named people that changes their local ratings (FR-095) |
| Assisted | A game in which something was taken back or tried; never rated |
| Engine program | A separate program that plays or analyses, spoken to over the Go Text Protocol |
| GTP | The Go Text Protocol, version 2. Here "Go" is the board game again |
| SGF | Smart Game Format, FF[4] |
| P-1 to P-11, R-1 to R-21, H-1 to H-7, L-1 to L-10 | Worked positions, rules and sources in `RULES.md` |

### 1.5 References

- `RULES.md` beside this file: every rule with the page it was read on, plus the worked positions
- ISO/IEC/IEEE 29148:2018
- Go Text Protocol version 2, draft 2: <https://www.lysator.liu.se/~gunnar/gtp/gtp2-spec-draft2/gtp2-spec.html>
- SGF FF[4]: <https://www.red-bean.com/sgf/>
- InkBoard: REQUIREMENTS.md section 2.3 (facts of the tablet), NFR-COLOUR-002
- reMarkablePro-common: ARCHITECTURE.md section 2 (what is shared already)

## 2. Overall description

### 2.1 Product perspective

An AppLoad application beside the other eInk apps, one of five board games. It uses the shared pieces of
`reMarkablePro-common`: players, results and the local rating with its ledger, game clocks, taking back with the other
player's agreement, trying a move in a branch, saved games with their list, the new game page, the notebook, the corner
menu, About and Licence. This document says only what Go asks of them.

### 2.2 User classes

| Who | Needs |
|---|---|
| Two people at one tablet | To take turns, read their own side, agree on the score and trust it |
| One person against the computer | An opponent near their strength, moves taken back, a game that waits |
| A learner | The rules in plain words, why a move is refused, small boards |

Both people are trusted: agreeing on a shared tablet is a tap, not proof of who tapped.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: four Cortex-A53 cores at 1.8 GHz, 2 GB of memory with
about 1.4 GB free, aarch64, one surface of 1620 x 2160 px, about half a second for a full redraw. It falls asleep seconds
after the last touch and every program on it stands still.

**The panel.** reMarkable's page for the Paper Pro gives 11.8 inches (4:3), 2160 x 1620 and 229 pixels to an inch.
Checked: the diagonal of 1620 x 2160 px is 2700 px, which over 11.8 inches is 228.8. So 1 px is
0.111 mm; the panel is 180 mm by 240 mm.

**The board on it:**

| Board | Pitch | Pitch | Half a pitch | First and last line | Band outside the stones | Stone | Against 90 px |
|---|---|---|---|---|---|---|---|
| 9 x 9 | 168 px | 18.6 mm | 9.3 mm | 138 and 1482 | 54 px | 160 px | Met |
| 13 x 13 | 116 px | 12.9 mm | 6.4 mm | 114 and 1506 | 56 px | 110 px | Met |
| 19 x 19 | 80 px | 8.9 mm | 4.4 mm | 90 and 1530 | 50 px | 76 px | **Not met: 10 px short** |

A wooden Japanese board has about 22 mm between its lines (<https://senseis.xmp.net/?EquipmentDimensions>), so 19 x 19 here is 0.4 of that. With no
letters round it the pitch could be 85 px (9.4 mm) at most; those 5 px do not reach 90 either, so the letters stay.
90 px across 19 points would need 1710 px. The answer is not a larger target but a second tap (FR-040 to FR-044).

**The engine program on it.** GNU Go 3.8 was measured there alone, two copies at once. The whole app was not timed there yet.

At its level 10, the strongest offered, a move took at most about 3 s on 9 x 9 and 5.8 s on 19 x 19. At its level 1, which
the other strengths use, it took at most 1.2 s on 19 x 19. Its search by chance (`--monte-carlo`) took 4 to 8 s for a move on
9 x 9 and played hardly better, so it is not used. Each copy used less than 20 MB of memory.

Those are the longest of the moves timed there, not a bound: a rare position takes longer. FR-083 says what happens then.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "InkGo"; its folder is
  `/home/root/xovi/exthome/appload/inkgo`.
- C-2: All application files live under `/home`.
- C-3: Written in the Go language alone. An engine program is a separate program with its own licence, started by the app.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Shared code comes from `reMarkablePro-common` through a `replace` directive to the sibling folder.
- C-6: ui -> application -> domain <- infrastructure, held by structural tests; domain and application at 100% coverage.
- C-7: The rules are pure domain code: no input, no output, no clock. No engine program decides what is legal or who won.
- C-8: Scores, komi and margins are held as whole numbers of half points, never as fractions of a floating kind.
- C-9: No picture or program is released until its terms allow it to be passed on, commercially as well.
- C-10: No trade name, artwork or screen design of another Go program or server is copied.

### 2.5 Assumptions and dependencies

| ID | Assumption, a hypothesis until it was tried | Checked by |
|---|---|---|
| A-1 | A person can put a preview on the point meant at 80 px, by pen and by finger | On the tablet, with the count of NFR-TAP-001 |
| A-2 | Stones of 76 px and lines of 2 px read well on wood on this panel | On the tablet |
| A-5 | In landscape a tap on the top row of points (90 px from the edge) is not taken for AppLoad's own pull down, which begins in the top 100 px. In portrait the strip above the board keeps clear of it | On the tablet |

### 2.6 What the game offers with no engine program

GNU Go is built into every release. A copy built from source without it offers everything but an opponent:

- games for two people on all three boards, with handicap, komi, clocks, taking back and trying a move;
- every rule kept, with the reason for each refused move;
- the score worked out exactly from what the players agree is dead;
- players, results, ratings between people, saved games, notes and how to play;
- from 1.1.0 branches, positions set up by hand, overlays worked out from the rules and SGF files;
- from 1.2.0 puzzles, lessons and reference.

It then offers no game against the computer and no computer view of dead stones. It shows no button for these (FR-084) and
no weaker opponent of its own.

### 2.7 What is asked of the engine program

GNU Go 3.8 plays for the computer. The app speaks to it over GTP through one interface: a move, its view of dead stones and
an end. It starts the program when it is first needed, with the rules, the level and a number for its chance as options.

| Needed for | What is sent |
|---|---|
| The rules | `--chinese-rules --positional-superko --allow-suicide` when it is started: area counting, no board twice, one's own stones may be taken off |
| Following the game | `boardsize`, `clear_board`, `komi`, `set_free_handicap`, then `play` for every move, passes included, before each question |
| Its best move | `genmove`: a point, `pass` or `resign` |
| One of its best moves | `reg_genmove`, then `top_moves_black` or `top_moves_white`: moves with their weights, of which the app draws one by chance |
| Dead stones | `final_status_list dead` |
| Playing on after a dispute | `kgs-genmove_cleanup` |
| Stopping a search | GTP has no word for it: the program is ended and started again when it is next needed |

GNU Go's reading of the rules was held against the app's own (FR-082). It allows two things that the app refuses:

- a move that takes off one's own stones and so brings back an earlier board. P-4's Black A2 after Black A1 and a pass of
  White's is one;
- in a game of more than 500 moves, now and then another move that brings back an earlier board.

It plays neither in the app, since the app's own rules decide (FR-081).

| | GNU Go 3.8 |
|---|---|
| Board sizes | 1 to 19 |
| Licence | GPL version 3 or later, which agrees with this app's GPL-3.0. Its source goes with each release |
| Build for the tablet | `cmd/packengine`, from its own source |
| Network | None needed |
| Strength against people | Not measured. The strengths were held against each other (FR-085) |

For the analysis of 1.1.0 it gives weights of moves alone, no chance of winning and no ownership. KataGo gives both. It has not
been built for the tablet or timed there.

## 3. Requirements

Priorities use MoSCoW. "Must" means the release is not made without it. IDs are never used again for something else.

### 3.1 Functional requirements: everywhere (1.0.0)

**FR-001 Front page** (Must, 1.0.0)
InkGo shall show a front page with one tile for each part of that release: New game, Games, Players, Boards and stones, How
to play; while an unfinished game is held, a tile Continue stands first with its board drawn small.
Acceptance: with nothing saved there are five tiles; with one unfinished game there are six and Continue shows its last position.

**FR-002 Corner menu** (Must, 1.0.0)
InkGo shall offer in the shared corner menu Back, About, Licence and Close InkGo; during a game also what is asked of that game:
making a rated one casual, deleting it, leaving it unfinished for good.
Acceptance: Close returns to the tablet's interface from every page.

**FR-003 Saved at once** (Must, 1.0.0)
When a move, a pass, a marking, an agreement, a taking back, a pause, a resignation or a result is accepted, InkGo shall save
the game before it shows the new state.
Acceptance: a run killed after each action opens each time with that action done, once and no more.

**FR-004 A game that cannot be saved** (Must, 1.0.0; the failure path of FR-003)
If a game cannot be saved, then InkGo shall say so on the board's page and keep the position as it was before the action.
Acceptance: with a store that fails, a move at E5 shows the words and E5 stays empty.

**FR-005 Layout follows the tablet** (Must, 1.0.0)
When AppLoad reports a rotation, InkGo shall draw what is showing again in the layout of that rotation, keeping the preview,
the marking and the side a player sits on.
Acceptance: a preview at Q16 is still at Q16 after a turn; a tap on Q16 in the new layout plays it.

**FR-006 Opens where it was** (Must, 1.0.0)
When InkGo starts while an unfinished game was showing at its last end, it shall show that game's page, its clocks paused.
Acceptance: a run killed in the scoring phase opens in the scoring phase with the same marking.

**FR-007 A damaged game** (Must, 1.0.0; the failure path of FR-006)
If a saved game cannot be read or breaks a rule when it is played through, then InkGo shall set the file aside, say so on the
front page and open the rest.
Acceptance: a file cut short leaves the other games listed, a line of words and the file under another name.

**FR-008 Notes by hand** (Should, 1.0.0)
When a reader taps Notes on the page of a finished game, InkGo shall open the shared notebook for that game.
Acceptance: strokes are there after a restart; the list of games has no Notes.

**FR-009 Notes and rated games** (Should, 1.0.0)
While a game is being played, rated or not, InkGo shall show no Notes button on it.
Acceptance: the button appears once the result is saved.

### 3.2 A new game (1.0.0)

**FR-010 What is chosen** (Must, 1.0.0)
The new game page shall offer who plays which colour, the board, the handicap, the komi, the clock, rated or casual
and how a stone is placed; each shows its present choice, so that Start is one tap for the same kind of game again.
Acceptance: the first game ever starts at 9 x 9, casual, untimed, komi 7.5, no handicap; the next page shows what was last played.

**FR-011 Boards** (Must, 1.0.0)
InkGo shall offer 9 x 9, 13 x 13 and 19 x 19.
Acceptance: the points number 81, 169 and 361.

**FR-012 Colours** (Should, 1.0.0)
The new game page shall offer who has which colour as it is set or by lot.
Acceptance: with the drawing of lots fixed in a test, each outcome gives Black the first move of a game with no handicap.

**FR-013 Handicap** (Should, 1.0.0)
Where a handicap of 2 to 9 is chosen, InkGo shall put the stones on the points of H-1 and H-2 as moves of Black in a row and
give White the next move.
Acceptance: 3 on 19 x 19 gives D4, Q16 and D16; 9 on 9 x 9 gives C3 G7 C7 G3 C5 G5 E3 E7 E5; White moves next; the empty board and each
board on the way are earlier positions (R-20).

**FR-014 Handicap placed freely** (Could, 1.0.0)
Where free handicap is chosen, InkGo shall let Black put down the chosen number of stones one after another before White's first
move.
Acceptance: after the third of 3 free stones White is to move.

**FR-015 Komi** (Must, 1.0.0)
The new game page shall let the players set komi from 0 to 20 in steps of half a point: 7.5 unless changed, 0.5 with a
handicap.
Acceptance: 7 is accepted and can end in a tie; 7.25 cannot be set.

**FR-016 The rules are named** (Should, 1.0.0)
The new game page shall name the rules as "area counting, Tromp-Taylor rules" and say that How to play explains them.
Acceptance: inspection of the golden images; no other rules are offered in 1.0.0.

**FR-017 A new game keeps the old one** (Must, 1.0.0)
When a new game starts while another is unfinished, InkGo shall keep the other in Games as unfinished.
Acceptance: two started games are both listed and both open at their last position.

### 3.3 Rules of play (1.0.0)

The rules are R-1 to R-21; this section says how they show themselves. All positions are those of `RULES.md`.

**FR-020 Capture** (Must, 1.0.0)
When a stone is played, the rules shall take off every string of the other colour that has no liberty, then the mover's own
string if it has none.
Acceptance: P-6 takes two strings; P-7 takes one, then three.

**FR-021 Repetition** (Must, 1.0.0)
If a move would bring back any earlier position of the game, then the rules shall refuse it, whoever is to move after it.
Acceptance: P-1 refuses W B1 and allows it two stones later; P-2 refuses B B1; P-3 refuses the sixth capture.

**FR-022 Positions compared whole** (Must, 1.0.0)
The rules shall compare positions point by point; a short key may only pick which ones to compare.
Acceptance: with a key that is the same for every position, P-1 to P-3 give the same answers.

**FR-023 Self-capture** (Must, 1.0.0)
The rules shall allow a move that takes off two or more of the mover's own stones unless FR-021 refuses it.
Acceptance: P-4 is legal after a stone elsewhere and refused straight after; P-5 is refused.

**FR-024 Ask before self-capture** (Should, 1.0.0)
When a tap would take off the player's own stones, InkGo shall show the preview with how many they are, in every way of placing.
Acceptance: in P-4 with placing at once, A2 says "takes off 2 of your own stones" and plays only on the second tap.

**FR-025 Why a move is refused** (Must, 1.0.0)
If a tap asks for a move that is not legal, then InkGo shall leave the board, the turn and the preview as they were and say
why: a stone is there already; the board would be as it was after move N; a single stone cannot take itself off.
Acceptance: P-1 says "as it was at the start"; P-2 says "after move 6"; P-5 has the third words.

**FR-026 See the earlier board** (Should, 1.0.0)
When a player taps "See that board" beside a refusal for repetition, InkGo shall show the earlier position with its move number
until "Back to the game".
Acceptance: P-2 shows the board after move 6; no tap on it plays anything.

**FR-027 The point that is closed now** (Could, 1.0.0)
While a single stone just taken could be won back but for FR-021, InkGo shall mark that empty point with a small square and
name the mark beneath the board.
Acceptance: after B C1 in P-1 the square is on B1; after W J9 it is gone.

**FR-028 A turn that is not the computer's to give** (Must, 1.0.0)
If a move arrives from anyone but the player whose turn it is, then the rules shall refuse it.
Acceptance: a move by White while Black is to move changes nothing.

### 3.4 The board and placing a stone (1.0.0)

**FR-030 Where the board is** (Must, 1.0.0)
InkGo shall draw the board as a square of 1620 px across the whole short side of the panel with the pitch, lines and stones of
section 2.3: in portrait from 200 px to 1820 px down, in landscape at the left.
Acceptance: on 19 x 19 in portrait A1 is at 90, 1730; T19 is at 1530, 290.

**FR-031 What stands beside it** (Must, 1.0.0)
InkGo shall put names, colours, stones taken, clocks, whose turn it is and the buttons in what the board leaves: 200 px above
and 340 px below in portrait, 540 px by 1620 px at the right in landscape.
Acceptance: no text or button lies on the board's square; every button is at least 90 px high.

**FR-032 Coordinates** (Should, 1.0.0)
Where coordinates are on, InkGo shall letter the columns A to T without I and number the rows from the bottom, in 30 px, in the
band outside the stones.
Acceptance: "19" is 42 px wide in the shared bold type and stands in a band of 50 px; no label touches a stone on the edge.

**FR-033 The last move** (Must, 1.0.0)
InkGo shall mark the last stone played with a ring in the opposite of its colour; a pass is told in words instead.
Acceptance: after a pass no stone has a ring and the words read "White passed".

**FR-034 Turned for the other player** (Should, 1.0.0)
Where two people sit facing each other, InkGo shall turn the whole page to whoever is to move, if Boards and stones says so.
Acceptance: with Turning chosen, the page is half a turn round for the second player; the points keep their names.

**FR-040 Placing in two taps** (Must, 1.0.0)
While a stone is placed in two taps, when a player taps the board, InkGo shall show a preview on the nearest point: a ring in the
stone's shape, a line along its column and its row to the edge and the button "Play Q16" with its name.
Acceptance: on 19 x 19 a tap 39 px right of Q16 gives Q16; one 41 px right gives R16; the move is not made.

**FR-041 The second tap** (Must, 1.0.0)
When a player taps the point of the preview again or its button, InkGo shall play it; a tap on another point only moves the
preview there.
Acceptance: Q16, then R16, then R16 plays R16; Q16 is never played.

**FR-042 Placing at once** (Should, 1.0.0)
Where placing at once is chosen, when a tap falls within three eighths of the pitch of a point both across and down,
InkGo shall play it there; a tap farther off shows the preview instead.
Acceptance: on 19 x 19, 30 px off plays and 31 px off asks.

**FR-043 Closer** (Should, 1.0.0)
Where the board is larger than 9 x 9, when a player taps Closer, InkGo shall show the nine by nine points round the preview at
168 px, moved so as to stay on the board, until a stone is played or Closer is tapped again.
Acceptance: with a preview at T19 it shows L11 to T19; a tap there on R17 previews R17.

**FR-044 Which way of placing** (Must, 1.0.0)
InkGo shall place in two taps on 19 x 19 and at once on 9 x 9 and 13 x 13 until the players choose otherwise; it keeps the
choice for each board size.
Acceptance: choosing at once for 19 x 19 leaves 13 x 13 as it was.

**FR-045 A tap beside the board** (Must, 1.0.0; the failure path of FR-040)
If a tap falls more than half a pitch outside the outer lines, then InkGo shall take it as no point.
Acceptance: on 19 x 19 a tap at 49 px from the board's left edge gives nothing; one at 50 px gives column A.

**FR-046 Only what changed** (Should, 1.0.0)
When a stone is played, InkGo shall ask the panel to redraw only the parts of the page that changed.
Acceptance: a stone and the computer's answer show no whole frame.

### 3.5 Passing, the score and the end (1.0.0)

**FR-050 Pass** (Must, 1.0.0)
When the player to move taps Pass and confirms it, InkGo shall give the turn to the other player.
Acceptance: a pass is always taken, even where every move is refused; it adds no position to those of FR-021.

**FR-051 Two passes** (Must, 1.0.0)
When two passes follow each other, InkGo shall stop the clocks and open the scoring phase, with no winner named yet.
Acceptance: pass, stone, pass opens nothing; pass, pass opens it.

**FR-052 Marking dead stones** (Must, 1.0.0)
While the scoring phase is open, when a player taps a stone, InkGo shall mark its whole string as dead; a tap on a marked string
unmarks it.
Acceptance: in P-8 a tap on C2 crosses it and changes the score from 30 and 31 to 51 and 30; a second tap changes it back; the
position itself never changes.

**FR-053 Mark what goes with it** (Should, 1.0.0)
When a player taps "Those beside it too", InkGo shall mark every string of that colour that can be reached from the last one
marked without crossing a stone of the other colour.
Acceptance: three black stones apart in one white area are marked together; a string beyond a white wall is not.

**FR-054 The score is shown in full** (Must, 1.0.0)
While the scoring phase is open, InkGo shall show for each colour its stones on the board, its empty points, komi and the
total, then the neutral points and who leads by how much. Stones taken stand beside the names and are in no sum.
Acceptance: P-8 with C2 dead and komi 7.5 shows Black 19 + 32 = 51, White 15 + 15 + 7.5 = 37.5, neutral 0, Black by 13.5.

**FR-055 The score on the board** (Must, 1.0.0)
While the scoring phase is open, InkGo shall mark each empty point that counts with a small square in its owner's colour with an
outline, each neutral point with a yellow dot in a black ring and each dead stone with a cross, with a key.
Acceptance: P-10 shows dots on C1 and C2; the marks are told apart in a greyscale picture.

**FR-056 Both agree** (Must, 1.0.0)
When both named players have tapped Agree on the same marking, InkGo shall end the game with the result of that marking.
Acceptance: Black agrees, White changes C2: Black's Agree is open again; only two taps on one marking end the game.

**FR-057 No agreement** (Must, 1.0.0; the failure path of FR-056)
If a player taps Play on, then InkGo shall take every mark away and give the turn to the player who did not pass last, both
passes still standing.
Acceptance: Black passes, White passes, Play on: Black is to move with the same position and history;
the clocks go on from where they stopped.

**FR-058 Four passes** (Must, 1.0.0)
When four passes follow each other, InkGo shall end the game and count the board as it stands.
Acceptance: P-8 with komi 7.5, Play on, pass, pass: White wins by 8.5; the page before the fourth pass says that no stone will be taken off.

**FR-059 What to do when you disagree** (Should, 1.0.0)
While the scoring phase is open, InkGo shall say in one sentence that whoever thinks a string is dead can play on and take it, which
costs no points under these rules.
Acceptance: the sentence is on the page in both layouts. Where points are still open, FR-065's words stand in its place in landscape.

**FR-060 Seki** (Must, 1.0.0)
The rules shall count no point that reaches both colours.
Acceptance: P-10 gives 24, 55 and two neutral; P-9 gives 51, 29 and one; P-11 gives 0, 0 and 81, then 81, 0 and 0.

**FR-061 A tie** (Must, 1.0.0)
If both totals are equal, then InkGo shall record a tie.
Acceptance: P-9 with a komi of 20 and White's 29 is 51 to 49, no tie; 81 points shared 44 and 37 with a komi of 7 is a tie; it is never "no result".

**FR-062 Resigning** (Must, 1.0.0)
When a player taps Resign and confirms it, InkGo shall end the game as won by the other "by resignation" with no margin.
Acceptance: the saved result has no number.

**FR-063 Left unfinished by agreement** (Should, 1.0.0)
When both players agree to leave a game unfinished for good, InkGo shall record it as abandoned with no winner and no change of
rating.
Acceptance: it counts as neither won, lost nor tied.

**FR-064 Finished is finished** (Must, 1.0.0)
If anything asks to change a finished game, then the rules shall refuse it.
Acceptance: a move, a pass or a taking back leaves the game and its result as they were.

**FR-065 An unsettled board** (Could, 1.0.0)
Where empty points reach both colours while the score is agreed, InkGo shall say how many and that they are worth filling unless
they lie in a seki.
Acceptance: P-9 says "1 open point: worth filling, unless in a seki"; P-8 does not.

### 3.6 Clocks (1.0.0)

The shared game clocks are used; these are the terms Go needs. Times are examples.

**FR-066 Kinds of clock** (Should, 1.0.0)
The new game page shall offer no clock, one fixed time, Japanese overtime, Canadian overtime and time added for each move.
Acceptance: each kind comes with times that can be played at once and changed in steps; no clock is what is offered first.

**FR-067 Japanese overtime** (Should, 1.0.0)
While a player is in Japanese overtime, the clock shall take away one period for each whole period that a move uses and give the
current one back in full.
Acceptance: with 5 periods of 30 s, a move of 29.9 s leaves 5, one of 30.0 s leaves 4, one of 75 s leaves 3; at 150 s with 5 the time is up.

**FR-068 Canadian overtime** (Could, 1.0.0)
While a player is in Canadian overtime, the clock shall start the period afresh when its number of moves is made, whatever time is
left.
Acceptance: with 10 moves in 300 s, the tenth at 299 s gives 300 s for the next ten; 300 s with nine made is time up. A pass is a move.

**FR-069 An increment** (Should, 1.0.0)
When a move or a pass is made with time left, the clock shall add the increment once.
Acceptance: with 10 s, 5 s added and a move of 3 s, 12 s are left; a refused move adds nothing.

**FR-070 The preview costs time** (Should, 1.0.0)
While a preview, a refusal or an earlier board is showing, the clock of the player to move shall go on.
Acceptance: a preview of 8 s takes 8 s; turning the tablet takes and gives nothing.

**FR-071 Time up** (Should, 1.0.0)
If a player's time is up before their move is played, then InkGo shall end the game as won by the other "on time" with no margin.
Acceptance: a move tapped 0.1 s after the end is not played.

**FR-072 Cut short** (Should, 1.0.0)
If InkGo was closed or killed while a clock ran, then it shall open the game paused with the time as last saved and say so.
Acceptance: a run killed 40 s after the last saved move shows the time as it was at that move and the word "Paused"; a
rated game stays rated.

**FR-079 Pause** (Should, 1.0.0)
When a player taps Pause in a timed game, InkGo shall stop the clocks and cover the board until a tap on Go on.
Acceptance: 60 s of pause take nothing from either clock; no point can be read or tapped while covered.

### 3.7 Taking back and trying (1.0.0)

**FR-073 Taking back against the computer** (Must, 1.0.0)
When a person playing the computer taps Take back, InkGo shall return to that person's last turn to move.
Acceptance: after the person's 10th move and the answer, both are gone; while the computer thinks, its search ends first and only
the person's move goes.

**FR-074 Taking back between people** (Should, 1.0.0)
When one player asks to take back, InkGo shall show the position before that player's last move and go back to it only on the
other's yes; asking again before the answer goes a move further. The board takes no move and the clocks stand still meanwhile.
Acceptance: a no gives back the same position, preview and clocks.

**FR-075 What comes back** (Must, 1.0.0)
When something is taken back, the rules shall restore the position, the earlier positions, the stones taken, the passes in a
row, the phase and the clocks of that moment. While the score is agreed Play on (FR-057) serves instead.
Acceptance: in P-1, taking back W J9 makes W B1 refused again.

**FR-076 Trying a move** (Should, 1.0.0)
When a player taps Try, InkGo shall open a branch at the present position in which both colours can be played; the word "Trying"
stands on the page and the clocks stand still until it ends.
Acceptance: 12 stones tried and dropped leave the saved game the same to the byte.

**FR-077 Keeping the first of it** (Could, 1.0.0)
When a player taps "Play J3 in the game", InkGo shall play the first move of the branch in the game and drop the rest.
Acceptance: of three tried moves one is played; it is checked against the rules again.

**FR-078 Rated games** (Should, 1.0.0)
While a rated game is played, InkGo shall offer neither Take back nor Try; the corner menu can make the game casual for good.
Acceptance: the two buttons are not there in a rated game and are there once it is casual.

### 3.8 The computer as opponent (1.0.0)

**FR-080 A game against the computer** (Must, 1.0.0)
Where an engine program is built in, InkGo shall offer the computer as a player of either colour on all three boards, with
handicap and komi as between people.
Acceptance: whole games on each board with the real program hold no move that the app's rules refuse.

**FR-081 The rules decide** (Must, 1.0.0)
When an engine program answers with a move, InkGo shall play it only if FR-020 to FR-028 allow it.
Acceptance: a stand-in that answers with P-2's ninth move, an occupied point, "Z99" or nothing plays none of them.

**FR-082 The same rules on both sides** (Must, 1.0.0)
The engine adapter shall set the board, the rules of `RULES.md` and komi, then play every move of the game's history to the
program, never the stones alone.
Acceptance: the program refuses P-2's ninth move and P-3's sixth and allows P-4's third, as the domain does. Over games by chance
its board and its open points are the app's, save for the two cases of section 2.7.

**FR-083 An engine that disagrees or fails** (Must, 1.0.0; the failure path of FR-081)
If the program answers with a move that is not legal, refuses a legal one, says nothing within NFR-ENGINE-002 or ends, then InkGo
shall start it afresh once with the whole game and have it move at its quickest level; if that fails too, it says so and offers Try
again and "Play on as two people".
Acceptance: a stand-in that fails once is asked again with the same game; one that always fails leaves the game saved with both offers.

**FR-084 No engine, no button** (Must, 1.0.0)
If no engine program is built in, then InkGo shall offer no computer player anywhere and say under About that this copy has none.
Acceptance: without one, the new game page has two people only and every other page works. A program that is there but does not
start is told of by FR-083.

**FR-085 Strength** (Must, 1.0.0)
The new game page shall offer four strengths, numbered from the weakest, with the word "approximate" and no kyu or dan. 1 to 3
play at GNU Go's level 1 and draw by weight from its 10, 3 and 2 best moves; 4 is GNU Go's level 10 with its own move.
Acceptance: on every board, played on a computer, each wins at least 60 of 100 against the one below it. TESTING.md has the figures.

**FR-086 While it thinks** (Must, 1.0.0)
While the engine program searches, InkGo shall show that it is thinking, keep the tablet awake and still answer Take back,
Resign, Home, the menu and a turn of the tablet.
Acceptance: the search runs beside the loop and ends when its answer is no longer wanted; the hold ends with the search.

**FR-087 An answer that is too late** (Must, 1.0.0)
If an answer comes to a position that is no longer the game's, then InkGo shall drop it.
Acceptance: an answer asked at move 20 and given after a taking back to 18 plays nothing.

**FR-088 The computer passes or resigns** (Must, 1.0.0)
When the program answers `pass` or `resign`, InkGo shall treat it as FR-050 and FR-062 treat a person's.
Acceptance: `PASS`, `pass` and `resign` are all understood.

**FR-089 The computer and dead stones** (Must, 1.0.0)
When the scoring phase opens against the computer, InkGo shall mark what the program says is dead as a proposal and take the
computer to agree with that marking only.
Acceptance: a person's Agree on it ends the game; any change leaves only Undo change and Play on.

**FR-090 Playing on against the computer** (Must, 1.0.0; the failure path of FR-089)
If the person taps Play on or the program gives no view of dead stones, then InkGo shall go on by FR-057 and FR-058 with the
program asked to take dead stones off the board.
Acceptance: from P-8 with White the computer's, the game ends either by a new marking or by four passes; never by an estimate.

**FR-091 The clock against the computer** (Should, 1.0.0)
Where a game against the computer has clocks, InkGo shall give the program a tenth of the time it has left, at least 10 s and at
most 60 s. It shall never take that time from the person. With less than 6 s for a move the program plays at its quickest level.
Acceptance: the person's clock stands still while it searches; a computer whose time is up has lost on time.

### 3.9 Players, results and ratings (1.0.0)

The shared players, results and ledger are used.

**FR-092 What a result holds** (Must, 1.0.0)
InkGo shall keep with each finished game both players, colours, the board, handicap, komi, the rules' name and version, the
clock, how it ended and the margin where there is one.
Acceptance: P-8 agreed is "Black by 13.5" on 9 x 9 with komi 7.5.

**FR-093 The list of games** (Must, 1.0.0)
InkGo shall list the saved games, unfinished ones first, then the latest first, each with its players, board and result.
Acceptance: a tap opens an unfinished game to be played and a finished one at its last position.

**FR-094 Deleting a game** (Should, 1.0.0)
When a player asks in the corner menu to delete an unfinished game, InkGo shall delete it with its notes only on a yes. A finished
game stays, since ratings and results are worked out from it.
Acceptance: a no changes nothing; after a yes the game is gone from the list.

**FR-095 Which games are rated** (Should, 1.0.0)
Where both players are named people, there is no handicap and komi is 7.5, the new game page shall offer Rated.
Acceptance: a guest, the computer, a handicap or a komi of 6.5 takes Rated away, with the reason in words.

**FR-096 A rating for each board** (Should, 1.0.0)
InkGo shall work out a rating apart for 9 x 9, 13 x 13 and 19 x 19, each beginning at the shared starting value; the page says that it
is for this tablet only.
Acceptance: two players at 1200 with a factor of 32 stand at 1216 and 1184 on 9 x 9 after one win and at 1200 on 19 x 19; a tie leaves both.

**FR-097 Results against the computer** (Should, 1.0.0)
InkGo shall count games against the computer apart, by strength, with no rating.
Acceptance: three wins against strength 2 change no rating.

**FR-098 A player's page** (Should, 1.0.0)
InkGo shall show for a player the games won, lost and tied against people, on 9 x 9 by colour, on the other boards together, then
the ratings with the number of games behind each.
Acceptance: abandoned games are in no total.

**FR-099 Again** (Could, 1.0.0)
When a game has ended, InkGo shall offer the same game again with the colours changed over.
Acceptance: board, komi, handicap and clocks are the same; Black and White are changed over.

### 3.10 Boards and stones (1.0.0)

**FR-100 Three looks** (Must, 1.0.0)
InkGo shall offer three looks: Wood (golden wood with slate and shell stones), Plain (white paper with flat stones in black and white) and
Colour (the same paper with blue stones for Black, yellow ones for White).
Acceptance: each is drawn in the golden images; the page Boards and stones shows all three.

**FR-101 Flat stones** (Must, 1.0.0)
The looks Plain and Colour shall use pure hues alone: black lines of 3 px on white, each stone filled with one colour in a black edge of .058 of its
square.
Acceptance: a test tells Black, White and an empty point apart by grey alone.

**FR-102 Star points** (Should, 1.0.0)
InkGo shall draw the points of H-1 and H-2 as dots: nine on 19 x 19, five on 13 x 13 and on 9 x 9 (corners and centre).
Acceptance: 13 x 13 has dots on D4, K4, D10, K10 and G7.

**FR-103 Stones never overlap** (Must, 1.0.0)
InkGo shall draw every stone within the sizes of section 2.3, centred on its point.
Acceptance: on a full 19 x 19 board of any look at least 4 px lie between two neighbours.

**FR-104 Seen before it is chosen** (Should, 1.0.0)
Boards and stones shall show each look on the same part of a played board, with the last move marked and a dead stone crossed.
Acceptance: inspection of the golden images.

**FR-105 Where a picture is from** (Must, 1.0.0)
InkGo shall say on the page Boards and stones that every board and stone was drawn for it. `SOURCES.md` lists each picture with
its maker, its licence and its checksum.
Acceptance: a test finds a line for every picture built in.

### 3.11 How to play (1.0.0)

**FR-106 The rules in plain words** (Must, 1.0.0)
How to play shall tell of the board, liberties, capture, repetition, self-capture, passing, dead stones, counting, komi, handicap and
seki, each on a page of its own with a drawn position.
Acceptance: every drawn position is one of `RULES.md` or a game the domain's rules allow.

**FR-107 These rules and others** (Should, 1.0.0)
How to play shall say which rules these are with their source and name three things that other rules do otherwise: self-capture,
prisoners and points in a seki.
Acceptance: each of the three names its source in `RULES.md`.

### 3.12 Phase 2: review, setting up and files (1.1.0)

**FR-110 Replay** (Must, 1.1.0)
When a reader opens a finished game, InkGo shall step to its start, back, on and to its end, with passes and the scoring shown as
steps of their own. The stepping is built in 1.0.0, with the score at the last step.
Acceptance: a game of 200 moves opens at any move with the position the rules give for it.

**FR-111 Branches** (Must, 1.1.0)
When a reader plays another move in a review, InkGo shall keep it as a branch of a study and leave the game itself as it was.
Acceptance: branches can be named, made the main line and deleted; the saved game stays the same to the byte.

**FR-112 Marks and words** (Should, 1.1.0)
InkGo shall let a reader put letters, triangles, squares, circles, crosses and arrows on points and write a comment to a position, by pen
first.
Acceptance: each stands on its point after a restart and after the board is turned.

**FR-113 A position set up by hand** (Must, 1.1.0)
InkGo shall let a reader put down black, white and empty points freely, then choose who is to move, komi and the rules.
Acceptance: P-10 can be set up and played from; the page says that no earlier position is known, so only those from here on count for
repetition.

**FR-114 A position that cannot be** (Must, 1.1.0; the failure path of FR-113)
If a set up position has a string with no liberty, then InkGo shall mark the string and offer no play from it.
Acceptance: a white stone on A1 beside black ones on A2 and B1 is marked.

**FR-115 Overlays from the rules** (Should, 1.1.0)
InkGo shall offer one overlay at a time with its key: liberties of each string, strings with one liberty, points where the player to
move may not play, empty areas with the colours they touch.
Acceptance: the key of the last says "not a judgement of life"; no rated game offers any.

**FR-116 Best moves** (Must, 1.1.0)
Where the engine program can analyse, when a reader taps Analyse, InkGo shall list up to five moves with the visits, the chance of
winning and the lead in points that the program gave, always from Black's side.
Acceptance: a figure the program does not give is left out; the program's name, network and visits stand beneath.

**FR-117 Ownership** (Should, 1.1.0)
Where the engine program gives ownership, InkGo shall draw it in five steps told apart by pattern with a key that calls it the program's
estimate.
Acceptance: it is never on the page together with the score marks of FR-055.

**FR-118 A whole game reviewed** (Should, 1.1.0)
When a reader asks for a review with a chosen time for each move, InkGo shall analyse the game move by move, save each as it comes, show
how far it is and stop within 2 s of being asked.
Acceptance: a review stopped at move 40 goes on at 41 and keeps the 40.

**FR-119 The course of the game** (Should, 1.1.0)
InkGo shall chart the lead in points or Black's chance of winning against the move number; a tap opens that move. A move with no figure
leaves a gap.
Acceptance: it marks the five largest changes and says "estimates of this program".

**FR-120 Reviews change nothing** (Must, 1.1.0)
If a review or an analysis ends, fails or is stopped, then InkGo shall leave results and ratings as they were.
Acceptance: ledger and games are the same to the byte before and after.

**FR-121 SGF read** (Must, 1.1.0)
When a reader chooses an SGF file from the app's import folder, InkGo shall read the Go games in it with their branches, setup, marks,
comments and details and list them as imported, never rated.
Acceptance: a file with two games, passes as `[]` and `[tt]`, an escaped bracket and a name in another script gives all of them back.

**FR-122 A file that is wrong or too large** (Must, 1.1.0; the failure path of FR-121)
If a file is over 4 MB, has over 50,000 positions, is no SGF of Go or holds a move the rules refuse, then InkGo shall say which game and
which move, import nothing wrong in silence and offer the game up to that move.
Acceptance: a stone on an occupied point at move 31 is named; the first 30 can be kept. The two limits are to be tried on the tablet.

**FR-123 Rules of an imported game** (Must, 1.1.0)
Where a file names rules that InkGo does not have or none at all, InkGo shall show the name as written, keep its result and not count its
score again.
Acceptance: `RU[Japanese]` with `RE[W+2.5]` shows both and no score of the app's own.

**FR-124 SGF written** (Must, 1.1.0)
When a reader taps Copy as SGF, InkGo shall write the game or study as FF[4] to the app's export folder and name the file.
Acceptance: a file read, written and read again is the same tree; P-8 agreed has `RE[B+13.5]`, `KM[7.5]`, `SZ[9]`.

**FR-125 What SGF cannot hold** (Should, 1.1.0)
InkGo shall offer a full copy of games, players, ratings and studies in a versioned file of its own beside SGF and say what SGF leaves out.
Acceptance: a full copy read into an empty app gives the same lists, ratings and studies.

**FR-126 A position goes on as a game** (Could, 1.1.0)
When a reader taps "Play from here", InkGo shall start a casual game at that position.
Acceptance: it is listed as begun from a position.

**FR-127 The computer against itself** (Could, 1.1.0)
Where an engine program is there, InkGo shall let a reader watch two strengths play and stop them at any time.
Acceptance: one search runs at a time; Stop ends it within 2 s; no result counts for anyone.

### 3.13 Phase 3: study and more rules (1.2.0)

**FR-130 Puzzles** (Must, 1.2.0)
InkGo shall offer life and death and capturing puzzles, each with its board, who is to move, its goal, its source and a tree of
answers.
Acceptance: every tree is played through the rules in a test; where several first moves are right all are accepted.

**FR-131 Trying a puzzle again** (Should, 1.2.0)
InkGo shall offer a hint, the solution and another try, count what was solved apart from ratings and bring a missed puzzle back on a
later day.
Acceptance: a puzzle missed today is among those offered tomorrow.

**FR-132 One's own puzzles** (Could, 1.2.0)
When a reader keeps a position of a study as a puzzle, InkGo shall keep the moves the reader marks as right and call it unproved.
Acceptance: an engine's choice alone never marks a move as right.

**FR-133 Lessons** (Must, 1.2.0)
InkGo shall offer lessons in steps on a small board in which the reader plays the move that is told of: from capture to counting, then
openings, joining and cutting, invading and the endgame.
Acceptance: every step can be finished by a legal move; every text names its source.

**FR-134 Reference** (Should, 1.2.0)
InkGo shall tell of the history of Go, its schools, players, boards, stones and computer programs in sentences of named sources; a legend
is called a legend.
Acceptance: a test compares every sentence with its source.

**FR-135 Collections** (Should, 1.2.0)
InkGo shall let a reader gather games, studies and puzzles in named collections and find them by player, board, result or label.
Acceptance: one game can be in two collections; deleting a collection deletes no game.

**FR-136 AGA rules** (Should, 1.2.0)
Where AGA rules are chosen, InkGo shall refuse a position repeated with the same player to move and every self-capture, count area
and give White one point more for each handicap stone after the first.
Acceptance: P-2's ninth move is legal, P-4's third is not. Pass stones and White's last pass change no score when
area is counted. The text in force has been read first (Q-7).

**FR-137 New Zealand rules** (Could, 1.2.0)
Where New Zealand rules are chosen, InkGo shall refuse a move that brings back the board as it was after any of the same player's earlier
moves.
Acceptance: P-2's ninth move is legal: only White had made that board before.

**FR-138 Japanese rules** (Could, 1.2.0)
Where Japanese rules are chosen, InkGo shall count territory with prisoners (none of it in a seki) and end a game without result when both
agree after a repeated position.
Acceptance: written only after articles 7 to 9 have a procedure with worked positions; until then the rules are not offered.

**FR-139 More looks** (Could, 1.2.0)
InkGo shall offer further boards (bamboo, maple, walnut) and stones (glass, ceramic, jade).
Acceptance: each passes FR-103 and FR-105 and has been seen on the tablet.

### 3.14 Non-functional requirements

Those measured by hand on the tablet wait for a run of the whole app there. Section 2.3 has what was measured of the engine program alone.

| ID | Phase | Requirement | Measured by |
|---|---|---|---|
| NFR-TAP-001 | 1.0.0 | With placing in two taps on 19 x 19, at most 1 stone in 500 is played on a point other than the one named to the player | 10 runs of 50 named points on the tablet, half by pen and half by finger |
| NFR-TAP-002 | 1.0.0 | Every place that answers a tap is at least 90 px by 90 px and lies on no other. The points of the 19 x 19 board are smaller, 80 px each | A test over every page's places |
| NFR-SPEED-001 | 1.0.0 | From a tap to the preview or the stone handed to AppLoad takes at most 0.3 s at the 95th percentile on 19 x 19; the panel's own redraw is not counted | A timing run of 200 taps on the tablet |
| NFR-SPEED-002 | 1.0.0 | From a tap to a whole page handed to AppLoad takes at most 2 s | The same |
| NFR-RULES-001 | 1.0.0 | Which of the 361 points are legal is worked out in at most 20 ms after 400 moves | A benchmark on the tablet |
| NFR-RULES-002 | 1.0.0 | Every position of `RULES.md` and at least 10,000 games by chance agree with a second referee written apart from the first | A test in the domain, the 10,000 with `-long` |
| NFR-ENGINE-001 | 1.0.0 | At the strength offered first the computer moves within 10 s at the 95th percentile on 19 x 19 and within 5 s on 9 x 9 | 20 games of each on the tablet |
| NFR-ENGINE-002 | 1.0.0 | A search with no answer after 60 s is ended | A test with a stand-in that says nothing |
| NFR-ENGINE-003 | 1.0.0 | App and engine program together use at most 500 MB of memory | The tablet's own count during a whole game |
| NFR-ENGINE-004 | 1.0.0 | At most one search runs at a time and at most 16 KB of an answer is kept | A test with a stand-in that writes without end |
| NFR-START-001 | 1.0.0 | A page shows within 5 s of launch; no engine program is started before it is needed | A stopwatch on the tablet |
| NFR-AWAKE-001 | 1.0.0 | The tablet is held awake only during a search or while a clock runs, for at most 30 s after it ends | The shared `awake` tests |
| NFR-DATA-001 | 1.0.0 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-DATA-002 | 1.0.0 | What each release kept opens in every later one | A test that opens a folder kept by each release |
| NFR-COLOUR-001 | 1.0.0 | Every mark the app draws is black, white or one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff; pictures of boards and stones keep their own | A test over the theme |
| NFR-COLOUR-002 | 1.0.0 | Nothing is told by colour alone; Black and White are also written as words | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | 1.0.0 | Sentences that ask or tell and buttons are at least 34 px, labels, keys and notes at least 30 px | The shared page's sizes; inspection of the golden images |
| NFR-NET-001 | 1.0.0 | The app sends no request over the network | A test that finds no network package among its imports |
| NFR-PRIV-001 | 1.0.0 | Players' names stand in the app's own files and in copies a reader asks for, nowhere else; the log holds none | A test of the log |
| NFR-LOG-001 | 1.0.0 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that a strength equals any grade; that an engine's estimate is the truth of a position; that saved games are encrypted.

### 3.15 External interfaces

- AppLoad's qtfb protocol and the marker's device through the shared module.
- The engine program by GTP version 2 over its standard input and output, started with the options of section 2.7 and no shell.
  It is built into the app and written once to `~/.cache/inkgo`; its checksum is looked at before every start.
- SGF FF[4] files in the app's import and export folders (1.1.0).

### 3.16 Data requirements

- **Game:** a number of its own, players, board, the rules' version, komi in half points, handicap, clock, every move in order (stone,
  pass, marking, agreement, playing on) with the clocks after it and how it ended. Positions are worked out again from the moves, never trusted.
- **Position:** a letter a point, 361 bytes on 19 x 19; every earlier one is held whole.
- **Study (1.1.0):** a tree of moves with setup, marks and comments, apart from the game it came from.
- **Analysis (1.1.0):** its figures with program, network, visits, rules, komi and the events it was made for; used again only where all agree.
- **Puzzle (1.2.0):** setup, who is to move, goal, tree of answers, source and licence.
- Finished games stay; an unfinished one stays until a reader deletes it. No update removes any and there is no storage limit.

## 4. Other requirements

### 4.1 Legal

| Part | Terms | What follows |
|---|---|---|
| InkGo itself | GPL-3.0 | As the other apps |
| GNU Go 3.8, a program of its own that InkGo starts | GPL version 3 or later | About and NOTICE.md name it; the archive of its source that it was built from is attached to each release |
| Tromp-Taylor, AGA and other rule texts | No licence was found on their pages | Paraphrased with their address; not copied |
| Boards and stones | Drawn for this project | FR-105 |

InkGo is not connected with any association, program or maker named here.

### 4.2 Localisation

English in British spelling. Go's own words (komi, seki) are explained in How to play.

### 4.3 Risk

A game among friends; FMEA is disproportionate. The three main risks: a stone on the wrong point (FR-040 to FR-045, NFR-TAP-001); a score that a
player does not accept (FR-052 to FR-060); an engine program that turns out too slow (section 2.3).

## Appendix A: Open questions

| ID | Question | Who | By |
|---|---|---|---|
| Q-7 | Which text and which komi of the AGA are in force? Its site refused the reader | The lead, in a browser | Before 1.2.0 is drawn |
| Q-8 | How is a file brought to the import folder and fetched from the export folder? Recommended: by InkFoundry | The lead | Before 1.1.0 is drawn |
| Q-9 | Which collection of puzzles may be passed on commercially? None has been looked for yet | The lead | Before 1.2.0 is drawn |

## Appendix B: Traceability

The packages are under `internal/` but for those of `tests/`. Phases 2 and 3 have no tests yet.

| Requirement | The test that fails when it breaks |
|---|---|
| FR-001 | `application` `TestWhatANewInstallOffers` |
| FR-002 | the shared `ui/gameloop` `TestTheMenu`; `application` `TestGivingUpLeavingAndAgain`; `tests/fit` `TestEveryPageFits`, by its golden images |
| FR-003 | `application` `TestKilledAfterEveryMove`; `infrastructure/kept` `TestEndedAfterEveryAction`; `domain/game` `TestReplayAndTakingBack` |
| FR-004 | `application` `TestAMoveThatIsNotSaved` |
| FR-005 | `tests/fit` `TestEveryPointAnswers`, which draws each desk in both layouts; the shared `ui/gameloop` tests |
| FR-006 | `application` `TestTheMarkingIsKept`; `application` `TestWhatIsKept`; `application` `TestKilledAfterEveryMove`; `infrastructure/kept` `TestEndedAfterEveryAction`; `domain/game` `TestReplayAndTakingBack` |
| FR-007 | `application` `TestWhatIsKept`; `application` `TestGamesTheRulesDoNotKnow`; `infrastructure/kept` `TestADamagedFile`; `domain/game` `TestReplayAndTakingBack` |
| FR-008 | `application` `TestWhatIsKept` |
| FR-009 | `tests/fit` `TestEveryPageFits`, by its golden images |
| FR-010 | `application` `TestWhatANewInstallOffers`; `domain/game` `TestSetups` |
| FR-011 | `domain/goban` `TestSizes` |
| FR-012 | `application` `TestColoursByLot` |
| FR-013 | `application` `TestWhatANewInstallOffers`; `application` `TestHandicapAndKomi`; `domain/game` `TestSetups`; `domain/game` `TestHandicap`; `domain/goban` `TestHandicapsAndStars` |
| FR-014 | `application` `TestHandicapAndKomi`; `domain/game` `TestFreeHandicap` |
| FR-015 | `application` `TestWhatANewInstallOffers`; `application` `TestHandicapAndKomi`; `domain/game` `TestSetups` |
| FR-016 | `tests/fit` `TestEveryPageFits`, by its golden images |
| FR-017 | `application` `TestTwoGamesAndANameByHand` |
| FR-020 | `tests/rules` `TestTheGamesOfAnotherProgram`; `domain/game` `TestAStoneWithoutLiberty`; `domain/game` `TestSnapback` |
| FR-021 | `tests/rules` `TestTheGamesOfAnotherProgram`; `application` `TestAMoveThatIsRefused`; `domain/game` `TestKo`; `domain/game` `TestPositionalRepetition` |
| FR-022 | `tests/rules` `TestTheGamesOfAnotherProgram` |
| FR-023 | `tests/rules` `TestTheGamesOfAnotherProgram`; `domain/game` `TestSelfCapture`; `domain/game` `TestAStoneWithoutLiberty` |
| FR-024 | `application` `TestTakingOffOnesOwnIsAsked`; `domain/game` `TestSelfCapture` |
| FR-025 | `application` `TestAMoveThatIsRefused`; `domain/game` `TestKo`; `domain/game` `TestPositionalRepetition`; `domain/game` `TestWhyAStoneIsRefused` |
| FR-026 | `application` `TestAMoveThatIsRefused` |
| FR-027 | `application` `TestAMoveThatIsRefused`; `domain/game` `TestKo` |
| FR-028 | `domain/game` `TestWhyAStoneIsRefused` |
| FR-030 | `tests/fit` `TestWhereThePointsAre` |
| FR-031 | `tests/fit` `TestEveryPointAnswers` |
| FR-032 | `application` `TestLooks` |
| FR-033 | `application` `TestPassing`; `tests/fit` `TestEveryPageFits`, by its golden images |
| FR-034 | `application` `TestLooks`; `application` `TestThePageTurns` |
| FR-040 | `tests/fit` `TestEveryPointAnswers`; `tests/run` `TestTwoTapsOnTheFullBoard`; `application` `TestPlacingInTwoTapsAndCloser` |
| FR-041 | `tests/fit` `TestEveryPointAnswers`; `tests/run` `TestTwoTapsOnTheFullBoard`; `application` `TestPlacingAtOnce`; `application` `TestPlacingInTwoTapsAndCloser` |
| FR-042 | `application` `TestPlacingAtOnce` |
| FR-043 | `application` `TestPlacingInTwoTapsAndCloser` |
| FR-044 | `application` `TestTheWayOfPlacingIsKeptForEachBoard`; `application` `TestPlacingInTwoTapsAndCloser` |
| FR-045 | `tests/fit` `TestWhereThePointsAre` |
| FR-046 | `tests/run` `TestAStoneIsAnswered` |
| FR-050 | `tests/rules` `TestTheGamesOfAnotherProgram`; `application` `TestPassing`; `domain/game` `TestPasses` |
| FR-051 | `application` `TestTheScoreIsAgreed`; `application` `TestPassing`; `domain/game` `TestPasses` |
| FR-052 | `application` `TestTheScoreIsAgreed`; `domain/game` `TestMarking` |
| FR-053 | `application` `TestWhatGoesWithAStone`; `domain/game` `TestMarkWhatIsBeside` |
| FR-054 | `tests/rules` `TestTheGamesOfAnotherProgram`; `application` `TestTheScoreIsAgreed`; `domain/area` `TestWorkedScores`; `domain/game` `TestMarking` |
| FR-055 | `application` `TestTheScoreIsAgreed`; `domain/area` `TestOwners` |
| FR-056 | `application` `TestTheScoreIsAgreed`; `domain/game` `TestBothAgree` |
| FR-057 | `application` `TestNotAgreed`; `domain/game` `TestNoAgreement` |
| FR-058 | `application` `TestNotAgreed`; `domain/game` `TestNoAgreement` |
| FR-059 | `application` `TestTheScoreIsAgreed` |
| FR-060 | `tests/rules` `TestTheGamesOfAnotherProgram`; `application` `TestOpenPointsAndATie`; `domain/area` `TestWorkedScores` |
| FR-061 | `application` `TestOpenPointsAndATie`; `domain/area` `TestWorkedScores`; `domain/game` `TestTie` |
| FR-062 | `application` `TestGivingUpLeavingAndAgain` |
| FR-063 | `application` `TestListsPlayersAndFigures`; `application` `TestGivingUpLeavingAndAgain` |
| FR-064 | `application` `TestGivingUpLeavingAndAgain`; `domain/game` `TestFinishedIsFinished` |
| FR-065 | `application` `TestOpenPointsAndATie` |
| FR-066 | `application` `TestChoosingAClock`; `application` `TestNoClockRunsWhileCounting` |
| FR-067 | `application` `TestWhatAClockShows` |
| FR-068 | `application` `TestWhatAClockShows` |
| FR-069 | `application` `TestWhatAClockShows` |
| FR-070 | `application` `TestTimeUpBeforeTheTap` |
| FR-071 | `application` `TestPausedAndOver`; `application` `TestTimeUpBeforeTheTap` |
| FR-072 | `application` `TestPausedAndOver` |
| FR-079 | `application` `TestPausedAndOver` |
| FR-073 | `application` `TestTakingBackAgainstTheComputer` |
| FR-074 | `application` `TestTakingBackBetweenPeople` |
| FR-075 | `domain/game` `TestReplayAndTakingBack`; `domain/game` `TestKo` |
| FR-076 | `application` `TestClocksWhileTryingAndAsking`; `application` `TestTryingMoves`; `domain/game` `TestAGameIsNeverChanged` |
| FR-077 | `application` `TestTryingMoves` |
| FR-078 | `application` `TestClocksWhileTryingAndAsking`; the shared `application/gamedesk` `TestWhatIsAskedAbout` |
| FR-080 | `tests/run` `TestAStoneIsAnswered`; `application` `TestTheComputerMoves` |
| FR-081 | `application` `TestAnswersThatAreNoMoves` |
| FR-082 | `tests/engine` `TestThePositionsOfTheRules`; `tests/engine` `TestGamesByChance`; `application` `TestTheComputerMoves`; `infrastructure/gtp` `TestTheWholeGameIsTold` |
| FR-083 | `application` `TestAnswersThatAreNoMoves`; `application` `TestPlayingOnAsTwo`; `infrastructure/gtp` `TestAProgramThatFails` |
| FR-084 | `application` `TestNoEngineNoComputer`; `ui/look` `TestCredits`; `infrastructure/gnugo` `TestBuiltIn` |
| FR-085 | `tests/engine` `TestStrengths`; `tests/structural` `TestNoGrades`; `application` `TestTheComputerMoves`; `infrastructure/gtp` `TestOneOfTheBest` |
| FR-086 | `application` `TestTheComputerMoves` |
| FR-087 | `application` `TestTakingBackAgainstTheComputer` |
| FR-088 | `application` `TestTheComputerPassesAndResigns`; `infrastructure/gtp` `TestPassAndResign` |
| FR-089 | `application` `TestTheComputerMarksDeadStones`; `infrastructure/gtp` `TestDeadStones` |
| FR-090 | `application` `TestPlayingOnAgainstTheComputer`; `infrastructure/gtp` `TestDeadStones` |
| FR-091 | `application` `TestTheComputersTime`; `infrastructure/gtp` `TestInAHurry` |
| FR-092 | `application` `TestTheScoreIsAgreed` |
| FR-093 | `application` `TestListsPlayersAndFigures`; `application` `TestPlayingThrough` |
| FR-094 | the shared `application/gamedesk` `TestWhatIsAskedAbout` |
| FR-095 | `application` `TestHandicapAndKomi` |
| FR-096 | `application` `TestListsPlayersAndFigures` |
| FR-097 | `application` `TestTheComputerMarksDeadStones`; `application` `TestListsPlayersAndFigures` |
| FR-098 | `application` `TestListsPlayersAndFigures` |
| FR-099 | `application` `TestGivingUpLeavingAndAgain` |
| FR-100 | `application` `TestLooks` |
| FR-101 | `ui/look` `TestToldApartWithoutColour` |
| FR-102 | `domain/goban` `TestHandicapsAndStars` |
| FR-103 | `ui/look` `TestStonesNeverTouch` |
| FR-104 | `tests/fit` `TestEveryPageFits`, by its golden images |
| FR-105 | `ui/look` `TestEveryPictureHasItsMaker` |
| FR-106 | `application` `TestLessons` |
| FR-107 | `application` `TestLessons` |
| NFR-TAP-001, NFR-ENGINE-001, NFR-ENGINE-003, NFR-START-001 | by hand on the tablet |
| NFR-TAP-002 | `tests/fit` `TestEveryPageFits`, `TestEveryPointAnswers` |
| NFR-SPEED-001, NFR-SPEED-002, NFR-RULES-001 | `tests/speed`, run on the tablet |
| NFR-RULES-002 | `domain/game` `TestBothRulesAgreeOnEveryOpening`, `TestBothRulesAgreeOnChanceGames`; `tests/rules` `TestTheGamesOfAnotherProgram` |
| NFR-ENGINE-002 | `infrastructure/gtp` `TestAProgramThatSaysNothing` |
| NFR-ENGINE-004 | `infrastructure/gtp` `TestAProgramThatFails`; the shared `ui/gameloop` `TestASearchIsHalted` |
| NFR-AWAKE-001 | the shared `infrastructure/awake` tests; the shared `ui/gameloop` `TestThePaceOfAClock` |
| NFR-DATA-001 | the shared `infrastructure/atomic` tests |
| NFR-DATA-002 | `infrastructure/kept` `TestFilesOfEveryRelease` |
| NFR-COLOUR-001, NFR-COLOUR-002 | `tests/structural` `TestTheTreeKeepsEveryInvariant`; `ui/look` `TestToldApartWithoutColour` |
| NFR-LEGIBLE-001 | the shared `ui/gamepage` holds the sizes |
| NFR-NET-001 | `tests/structural` `TestNoNetwork` |
| NFR-PRIV-001, NFR-LOG-001 | `infrastructure/kept` `TestTheLogNamesNobody`; the shared `infrastructure/runtime` tests |
