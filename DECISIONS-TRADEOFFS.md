# Decisions and trade-offs

The deliberate choices InkGo rests on: what was chosen, over what and what it costs. The detail is in
[ARCHITECTURE.md](ARCHITECTURE.md). What every reMarkablePro app shares is recorded once, in
reMarkablePro-common's
[DECISIONS-TRADEOFFS.md](https://github.com/oernster/reMarkablePro-common/blob/main/DECISIONS-TRADEOFFS.md).

## What it is and is not

**Two people sit at one tablet.** Playing somebody elsewhere would need a network, accounts and a server. The app stays private
and simple; a friend in another town cannot join.

**No sound and no stone in flight.** The panel takes half a second to change, so movement would be a smear. A move shows as the board
before and the board after, with a ring round what is new.

**Playing came first, study comes later.** Analysis, puzzles, lessons and files from other programs are written down in the requirements.
A player who wants to study a game has to wait.

## The rules

**One set of rules, whole.** Tromp-Taylor rules settle every position from their own short text. Other rules leave some disputes to a
referee or need a judgement of life and death that no app can prove. Players used to Japanese or AGA rules meet two things they do not
expect: taking off one's own stones is allowed and stones taken do not count.

**The players decide what is dead.** The app proposes nothing between two people and never settles a dispute by an estimate. Whoever
disagrees plays on and takes the stones, which costs no points. It asks more of beginners than a verdict would.

**No earlier board may come back, ever.** The rule has no exception and no draw. The app keeps every board of a game to hold it, which
costs a little memory in a long one.

**Warn before a player takes off their own stones.** It is legal and almost always a slip. A player who means it taps once more.

## Placing a stone

**Two taps on the full board.** Its points lie closer together than a finger is wide. The first tap shows the stone and the second
plays it, so a wrong tap costs nothing. Every move takes two taps; whoever is sure can choose one.

**Closer rather than arrows.** A part of the board at twice the size serves the finger better than nudging a stone point by point. It
hides the rest of the board for that moment.

**The board has the whole short side of the page.** Everything else shares what is left. Names, score and buttons are close together
so that the stones can be large.

## The computer

**An engine of others, not one of our own.** A good Go program takes years to write. GNU Go is old, small and free, answers within
seconds on this tablet and needs nothing but its own file. Newer programs built on neural networks play far better; they need more
arithmetic than the tablet is likely to have.

**It is a separate program inside the app.** It is started when it is needed and spoken to in the protocol such programs share. The app
stays free of C and an engine that fails cannot take the game with it. The app has to build a second program and carry its source along.

**The app's own rules have the last word.** Every move the engine makes is checked and it is told the whole game each time. The engine
reads the rule on earlier boards a little more loosely in rare positions; the player never sees it. A long game takes a moment longer to
tell.

**The engine's search by chance is left out.** It was much slower on the tablet and hardly stronger.

**The lower strengths choose among good moves by chance.** Each draws from the engine's own list of best moves, a longer list for a weaker
one. It plays differently each time and rarely plays nonsense. It does not make the mistakes a person of that strength would make.

**Strength is measured between the strengths alone.** Each was held against the one below it. How any of them does against people is not
known, so there are no grades and its games change no rating.

**A copy without the engine offers no computer at all.** Anyone can build the app from its source without the second program. They see two
people to choose from, never a button that leads nowhere.

## Playing

**Between two people a move is taken back only by agreement.** The tablet cannot tell who tapped. It rests on the good faith of both.

**A rated game allows no help.** Taking back and trying a move are gone from it. A player who wants them has to make the game casual,
which cannot be undone.

**A clock is shown at the panel's pace.** Drawing every second would wear on the eye and the battery. The figure on the page lags; the
time that counts does not.

**A timed game pauses when nobody is there.** Holding the tablet awake for an absent player would empty the battery. Someone who thinks
for more than five minutes without a touch finds the game paused.

## Players and results

**Everything is worked out from the games kept.** A rating cannot disagree with the games behind it. A finished
game therefore stays: the app offers no way to delete one.

**A rating for each size of board.** The small board is a different game from the full one. Each figure rests on fewer games.

**The rating is local and says so.** It uses a well known formula on the games of one tablet. It cannot be compared with a rating
from anywhere else.

**Names are written by hand first.** The pen is why people own this tablet. A name in handwriting cannot be put in a sentence,
so such a player is called by the colour of their stones there.

## Looks

**A board that looks like wood, beside two that are plain.** Golden wood pleases the eye and reads well on this panel. One plain look
is there for whoever wants the lines alone. One has blue stones and yellow ones. Its colours are not those the sides are named after, so the
page where a look is chosen says which is which.

**The wood look is made beforehand.** The tablet would take too long to work out its grain. One picture serves every size of board, so
the grain is finer on a small one.
