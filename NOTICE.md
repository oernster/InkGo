# What each licence covers

InkGo's own code, its boards, its stones and its icon are © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). [SOURCES.md](SOURCES.md) lists every picture with its checksum.

## GNU Go

The computer's moves come from GNU Go 3.8, a program of its own that InkGo carries inside it, writes out and starts. It is © 1999 to
2009 the Free Software Foundation, under the GNU General Public License, version 3 or any later version at your option. The text of
version 3 is in [LICENSE](LICENSE). Two of its files, `interface/gmp.c` and `interface/gmp.h`, are © 1995 to 1997 William Shubert, who
lets anyone use them in any way that keeps that notice.

**Its source goes with it.** `gnugo-3.8.tar.gz`, the archive the program is built from, is attached to every release of InkGo:

| | |
|---|---|
| From | <https://ftp.gnu.org/gnu/gnugo/gnugo-3.8.tar.gz> |
| Size | 3,200,454 bytes |
| SHA-256 | `da68d7a65f44dcf6ce6e4e630b6f6dd9897249d34425920bfdd4e07ff1866a72` |

Nothing in it is changed. `cmd/packengine` in this repository builds the program from that archive with Zig 0.17.1. The program also
holds the C library musl and small routines of Zig, both under the MIT licence:

> musl: Copyright © 2005-2020 Rich Felker, et al.
>
> Zig: Copyright (c) Zig contributors
>
> Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the
> "Software"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish,
> distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to
> the following conditions:
>
> The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.
>
> THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
> MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY
> CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE
> SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

## Facts of others

The rules are those that John Tromp and Bill Taylor wrote down. [RULES.md](RULES.md) says where each was read; the words there and in the
app are InkGo's own.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it, as well as what this page says of GNU Go.

InkGo is not connected with the GNU project, the Free Software Foundation or any Go association.
