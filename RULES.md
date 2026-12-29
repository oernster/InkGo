# InkGo: the rules of play and where each was read

"Go" here is the board game, also called Weiqi, Baduk and Igo. The programming
language is always written "the Go language".

Each paraphrase is one line in words of this project; no source text is copied. **R** numbers are used by
`REQUIREMENTS.md`.

## 1. The rules of 1.0.0: Tromp-Taylor

Source of R-1 to R-15: John Tromp and Bill Taylor, "The Logical Rules" with their comments,
<https://tromp.github.io/go.html>.

| ID | Rule, paraphrased | Where on the page |
|---|---|---|
| R-1 | Two players, Black and White, play on a grid of 19 x 19 points; by agreement a grid of another size may be used | Rule 1, first comment |
| R-2 | Each point is black, white or empty | Rule 2 |
| R-3 | A point reaches a colour when a path of points of its own colour, joined side by side, leads from it to that colour | Rule 3 |
| R-4 | Clearing a colour empties every point of that colour that does not reach an empty point | Rule 4 |
| R-5 | The grid starts empty; the players take turns and Black starts | Rule 5 |
| R-6 | A turn is a pass or a move that does not bring back any earlier colouring of the grid, whoever is to move (positional superko) | Rule 6, comment on superko |
| R-7 | A move colours an empty point, then clears the other colour, then clears the mover's own colour | Rule 7 |
| R-8 | At most one of the two clearings has an effect: the first is capture, the second self-capture; self-capture is allowed | Comment on clearing |
| R-9 | Two passes in a row end the game | Rule 8 |
| R-10 | A score is the points of one's colour plus the empty points that reach only one's colour (area scoring) | Rule 9 |
| R-11 | The higher score wins; equal scores are a tie | Rule 10 |
| R-12 | By the authors' amendment, after two passes in a row the players may end the game by agreeing which points to empty (removal of dead stones) | Comment on dead stones |
| R-13 | By the same amendment, after four passes in a row the game ends as it stands | The same |
| R-14 | A handicap of n stones is n moves in a row by Black before White's first move | Comment on handicap |
| R-15 | By agreement a fixed number is added to White's score (komi); a number with a half avoids a tie | Comment on komi |

What follows from these and is **worked out here**, not written on the page:

| ID | Consequence | From |
|---|---|---|
| R-16 | A pass is always legal | R-6 holds for a move only |
| R-17 | Self-capture of a single stone always leaves the board as it was before the turn, so it is never legal | R-6, R-7. KataGo's rules page says the same of its own rules |
| R-18 | After two passes with no agreement the turn goes on in order: the player who did not pass last is to move | R-5, R-12, R-13 |
| R-19 | An empty point that reaches no colour (an empty board) or both colours counts for nobody | R-3, R-10 |
| R-20 | The empty grid and the grid after each handicap stone are earlier colourings too | R-6, R-14 |
| R-21 | Prisoners change no score | R-10 names none |

## 2. Why Tromp-Taylor

| Question | Tromp-Taylor | AGA, 1991 | Chinese, 1988 and 2002 |
|---|---|---|---|
| Can the text alone decide every position? | Yes | Yes | No |
| Repetition | One rule, no exception | One rule (same player to move), no exception | Forbidden in one section; in another a referee may declare a draw or a replay. The 1988 text's editor marks the conflict |
| Self-capture | Allowed | Illegal | Illegal |
| Players disagree over dead stones | Two more passes end it as it stands | Play resumes; two more passes end it as it stands | 1988: unsettled stones are alive in one clause, to be played out in the next; the editor marks the conflict. The 2002 commentary adds hypothetical local play |
| Extra machinery | None | Pass stones, White passes last, one more point for each handicap stone after the first when counting area | Half counting, half a point each for shared points, compensation for handicap that the commentator could not establish |
| Edition | One page, kept by its author | The 1991 text was read; the association's own site refused the reader, so whether it is the text in force is not known | 1988 in an edited translation; 2002 only as quoted in a commentary, which reports a 2008 edition nobody quoted |
| Engine programs | KataGo's own example configuration uses it; GNU Go names it for its area scoring | KataGo gives a closest match | KataGo gives closest matches, one with another ko rule |

Tromp-Taylor is therefore the one ruleset that can be specified completely today from its own text. AGA rules with
area counting come next: also complete, with more to build. Two things a player used to other rules will notice are
self-capture and that dead stones may be taken off by agreement or by playing on at no cost; the app explains both.

## 3. Rules kept for later phases

| ID | Rules | What was read | Address | What still has to be read |
|---|---|---|---|---|
| L-1 | AGA: no repeated position with the same player to move; no self-capture | Official AGA Rules of Go, 1991-09-01, rules 5 and 6 | <https://www.cs.cmu.edu/~wjh/go/rules/AGA.html> | The text in force, from the association |
| L-2 | AGA: each pass hands over a stone; White passes last; both players have played or passed as many stones | The same, rules 7 and 11 | The same | The same |
| L-3 | AGA: play resumes with the opponent of the last player to pass; two more passes leave all stones alive | The same, rule 10 | The same | The same |
| L-4 | AGA: komi of 5 1/2 in 1991, 1/2 in a handicap game; one more point to White for each handicap stone after the first when area is counted | The same, rules 3 and 4 | The same | The komi in force. The British Go Association's comparison gives 7 1/2 |
| L-5 | AGA in plain words, with pass stones, resumption and White's last pass | British Go Association's summary | <https://www.britgo.org/rules/agasummary.html> | Nothing; a summary is not the rules |
| L-6 | New Zealand: a move may not bring back the board as it was after any of that player's own earlier moves; self-capture allowed; komi of 7; dead stones by agreement, else play on | New Zealand Rules of Go | <https://www.go.org.nz/index.php/about-go/new-zealand-rules-of-go> | Who moves when play goes on: the text foresees that the players may not agree |
| L-7 | Chinese: the same board may not reappear; forbidden points; area counting; half of shared points each | Chinese Weiqi Association, 1988, translated and edited | <https://www.cs.cmu.edu/~wjh/go/rules/Chinese.html> | The edition in force in Chinese, with a translation |
| L-8 | Chinese 2002: extracts with comments; "tie" is used for repetition in professional play | R. Jasiek's commentary of 2015-08-13 | <http://home.snafu.de/jasiek/c2002com.pdf> | The same |
| L-9 | Japanese: territory and prisoners, simple ko, life and death confirmed after play stops, no territory in seki, "no result", "both players lose" | Nihon Kiin and Kansai Kiin, 1989-04-10, translated by J. Davies, articles 1 to 14 | <https://www.cs.cmu.edu/~wjh/go/rules/Japanese.html> | The whole commentary, since articles 7 to 9 cannot be applied without it |
| L-10 | How the rules differ in scoring, seki, self-capture, repetition, komi and handicap | British Go Association, Comparison of Some Go Rules | <https://www.britgo.org/rules/compare.html> | Nothing; it is for finding differences only |

Korean and Ing rules were not read, so nothing is claimed of them.

## 4. Handicap points, coordinates and clocks

| ID | Used | Source |
|---|---|---|
| H-1 | On 19 x 19: 2 stones D4 Q16; 3 add D16; 4 add Q4; 5 add K10 to 4; 6 add D10 Q10 to 4; 7 add K10 to 6; 8 add K4 K16 to 6; 9 add K10 to 8 | Go Text Protocol version 2, draft 2, section 4.1.1, <https://www.lysator.liu.se/~gunnar/gtp/gtp2-spec-draft2/gtp2-spec.html> |
| H-2 | At most 9 stones on 9 x 9 and on 13 x 13 as well; corner points stand on the third line on 9 x 9 and on the fourth on 13 x 13 | The same table |
| H-3 | The AGA's 1991 text puts the third stone on Q4, not D16; it says that handicaps on smaller boards are not standardised | AGA 1991, rule 4 |
| H-4 | Columns are lettered from the left, A to T without I; rows are numbered from the bottom | Go Text Protocol, section 2.11 |
| H-5 | In SGF a point is two small letters, column then row, counted from the top left; a pass is an empty value, on boards of up to 19 x 19 also `tt` | SGF, Go, <https://www.red-bean.com/sgf/go.html> |
| H-6 | Canadian overtime: a number of stones in a period; when they are played the period starts afresh | Go Text Protocol, section 4.2 |
| H-7 | Japanese overtime: a number of equal periods; a move uses up only the whole periods that fit in its time | Sensei's Library, Byo-Yomi, <https://senseis.xmp.net/?ByoYomi>. A page anyone may edit, not a rule text |

H-2 worked out in letters. 9 x 9: C3 G7, C7, G3, centre E5, sides C5 G5, E3 E7. 13 x 13: D4 K10, D10, K4, centre G7,
sides D7 K7, G4 G10. They are added in the order of H-1.

## 5. Engine programs

The computer player is GNU Go 3.8, built from its own source. REQUIREMENTS.md has what was measured of it (section 2.3) and where its
reading of these rules differs (section 2.7).

| Read | Address |
|---|---|
| GNU Go 3.8 itself: its options, its commands, its rules and its licence | <https://ftp.gnu.org/gnu/gnugo/gnugo-3.8.tar.gz> |
| KataGo's commands | <https://github.com/lightvector/KataGo/blob/master/docs/GTP_Extensions.md> with the command table in `cpp/command/gtp.cpp` |
| KataGo's rules, among them Tromp-Taylor | <https://lightvector.github.io/KataGo/rules.html> |
| KataGo 1.19.0 and its files | <https://github.com/lightvector/KataGo/releases> |
| KataGo's licence | <https://github.com/lightvector/KataGo/blob/master/LICENSE> |
| The networks' licence | <https://katagotraining.org/network_license/> |
| Small networks | <https://katagoarchive.org/g170/neuralnets/index.html>, <https://katagotraining.org/extra_networks/> |

## 6. Worked positions

X is Black, O is White, a dot is empty. The bottom row is 1, the left column is A; J follows H. Each was played through
a small referee written from R-1 to R-15 before the app and gave the result stated.

**P-1 Ko.** Black to move. C1 takes B1. White B1 at once is illegal (it brings back position 0). After White J9, Black A9,
White B1 is legal and takes one.

```
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
. X O . . . . . .
X O . O . . . . .
```

**P-2 Positional, not situational.** From an empty 9 x 9 board: B D1, W A2, B C2, W J9, B B1, W B2, B A1, W C1 (takes two).
Black B1 would now take C1 and bring back the board after move 6. It is illegal under R-6. Black was to move after
move 6 and White would be now, so a rule that looks at the player to move as well (AGA) would allow it.

**P-3 Three kos.** Black to move. B C1, W B9, B H1, W B1, B C9 are legal, each taking one. White G1 is then illegal: it would
bring back position 0.

```
X . X O . . . . .
. X O . . . . . .
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
. X O . . . X O .
X O . O . X O . O
```

**P-4 Self-capture.** Black A1, White J9, Black A2: legal, Black's two stones come off. Black A1 with Black A2 as the very
next stone (White passing between) is illegal: it brings back position 0.

```
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
O O . . . . . . .
. O . . . . . . .
. O . . . . . . .
```

**P-5 One stone cannot capture itself.** With White on A2 and B1 alone, Black A1 is illegal: it leaves the board unchanged.

**P-6 Capture comes first.** With Black on A3, B2, C1 and White on A2, B1: Black A1 is legal and takes two strings of one
stone each, though A1 had no liberty when it was put down.

**P-7 Snapback.** Black A1; White A2 takes one; Black A1 takes three. All legal.

```
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
. . . . . . . . .
X X . . . . . . .
. O X . . . . . .
. O X . . . . . .
```

**P-8 The score with a dead stone.** As it stands: Black 30, White 31, 20 points neutral. With C2 agreed dead: Black 51,
White 30, none neutral. Komi of 7.5 makes that Black by 13.5; as it stands it is White by 8.5.

```
. . X O . . . . .
. X X O . . O . .
. . X O O O . . .
. . X X X O . . .
. . . . X O O O O
X X X X X X X X O
. . . . . . . X O
. . O . . . . X O
. . . . . . . X O
```

**P-9 A neutral point.** P-8 with D7 empty and C2 agreed dead: Black 51, White 29, one neutral.

**P-10 Seki.** C1 and C2 are shared: the first to play there loses the stones beside it (Black C1, White C2 takes four; White
C1, Black C2 takes five). With nothing agreed dead: Black 24, White 55, two neutral.

```
. . X O . . . . .
. . X O . . . . .
. . X O . . . . .
. . X O . . . . .
. . X O . . . . .
X X X O O . . . .
X O O X O . . . .
X O . X O . . . .
X O . X O . . . .
```

**P-11 Next to nothing.** An empty 9 x 9 board: 0 to 0, 81 neutral. One black stone on E5: Black 81, White 0.
