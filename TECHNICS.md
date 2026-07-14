# Sudoku Logic Solving Techniques

Reference for all 12 techniques implemented in `internal/solver/logic.go` and
`internal/solver/logic_master.go`. Ordered from simplest to most powerful, each
section covers the principle, a worked example, and a sample log line.

---

## Grid Conventions

Rows and columns are indexed **0–8** (top-to-bottom, left-to-right). The nine
3×3 boxes are identified as `[br, bc]` where `br` is the box-row (0–2) and `bc`
is the box-column (0–2). A cell is referenced as `[row, col]`.

```
      col  0   1   2 │ 3   4   5 │ 6   7   8
          ───────────┼───────────┼───────────
 row 0 │  ·   ·   · │ ·   ·   · │ ·   ·   ·    box [0,0]  box [0,1]  box [0,2]
 row 1 │  ·   ·   · │ ·   ·   · │ ·   ·   ·
 row 2 │  ·   ·   · │ ·   ·   · │ ·   ·   ·
          ───────────┼───────────┼───────────
 row 3 │  ·   ·   · │ ·   ·   · │ ·   ·   ·    box [1,0]  box [1,1]  box [1,2]
 row 4 │  ·   ·   · │ ·   ·   · │ ·   ·   ·
 row 5 │  ·   ·   · │ ·   ·   · │ ·   ·   ·
          ───────────┼───────────┼───────────
 row 6 │  ·   ·   · │ ·   ·   · │ ·   ·   ·    box [2,0]  box [2,1]  box [2,2]
 row 7 │  ·   ·   · │ ·   ·   · │ ·   ·   ·
 row 8 │  ·   ·   · │ ·   ·   · │ ·   ·   ·
```

In examples, `·` denotes an empty cell. Candidate sets are written `{2,5,9}`.
A cell with `[k]` means digit `k` is a candidate there.

---

## Technique Summary

| Level    |  #  | Name                  | Effect         |
|----------|-----|-----------------------|----------------|
| Easy     |   1 | Single Position       | Places a digit |
| Easy     |   2 | Single Candidate      | Places a digit |
| Medium   |   3 | Candidate Lines       | Eliminates     |
| Medium   |   4 | Double Pairs          | Eliminates     |
| Medium   |   5 | Multiple Lines        | Eliminates     |
| Advanced |   6 | Naked Pairs/Triples   | Eliminates     |
| Advanced |   7 | Hidden Pairs/Triples  | Eliminates     |
| Master   |   8 | X-Wing                | Eliminates     |
| Master   |   9 | Swordfish             | Eliminates     |
| Master   |  10 | Forcing Chains        | Eliminates     |
| Samurai  |  11 | Nishio                | Eliminates     |
| Samurai  |  12 | Guessing              | Places a digit |

Techniques 3–11 do not directly place a digit; they narrow the candidate sets
until Techniques 1 or 2 can make the placement. Technique 12 is a principled
last resort when every other technique has exhausted its reach.

---

## Easy Techniques

### Technique 1 — Single Position  *(Hidden Single)*

**Principle.** Scan a unit (row, column, or box). If digit `k` can fit in only
one empty cell of that unit — because the digit already appears in the row,
column, or box of every other empty cell in the unit — it must go there.

**Example — row.** In row 4, digit 6 is a candidate only in `[4,5]`. Every
other empty cell in the row is blocked: column 0 already has a 6 elsewhere,
column 1's box already has 6, and so on:

```
 row 4:  2  [·]  1 │ 9  [·]  · │ 3   4   8
         ↑          ↑   ↑
         blocked    blocked by col or box
```

Only `[4,5]` remains → place 6.

**Example — box.** In box `[0,2]` (rows 0–2, cols 6–8), digit 4 can only go in
`[0,8]` because row 1 already has 4, row 2 already has 4, column 6 already has
4, and column 7 already has 4. Only cell `[0,8]` is unconstrained → place 4.

**Log line:**
```
[EasyTechnique 1 - Single Position] [4,5] = 6: digit 6 has only one valid position in row 4 (all other cells in row already have conflicting values)
[EasyTechnique 1 - Single Position] [0,8] = 4: digit 4 has only one valid position in box [0,2] (all other cells in box already have conflicting values)
```

---

### Technique 2 — Single Candidate  *(Naked Single)*

**Principle.** An empty cell has only one remaining candidate after all peer
constraints have been applied. Every other digit 1–9 already appears somewhere
in the same row, column, or box.

**Example.** Cell `[5,2]` sits in:
- Row 5, which already contains: 6, 3, 8, 1, 2, 5, 9, 7
- Column 2 and box `[1,0]` together cover the remaining digit: 4

All digits except 4 are accounted for → `[5,2]` = 4.

```
 box [1,0]:   {row 3}  9  ·   7      ← 7 present
              {row 4}  2  ·   ·
              {row 5}  6  3  [·]  ← only 4 left
```

**Log line:**
```
[EasyTechnique 2 - Single Candidate] [5,2] = 4: only candidate remaining in this cell after all eliminations
```

---

## Medium Techniques

These techniques eliminate candidates without placing a digit. They tighten the
candidate sets until an Easy technique can resolve a cell.

---

### Technique 3 — Candidate Lines  *(Pointing Pairs / Triples)*

**Principle.** Within a single box, look at where digit `k` can go. If all
those positions share the same row (or the same column), the box's placement of
`k` will happen on that row (or column). No other cell on that row (or column)
outside the box can hold `k`.

**Example — column.** Box `[2,1]` (rows 6–8, cols 3–5). Digit 8 has candidates
only in `[6,4]` and `[7,4]`, both in column 4:

```
 box [2,1]:
              col 3  col 4  col 5
   row 6:       ·    [8]     ·
   row 7:       ·    [8]     ·
   row 8:       8     ·      ·     ← already filled, col 3 claimed
```

All box `[2,1]` candidates for 8 are in column 4 → digit 8 cannot appear in
column 4 outside this box.

→ Eliminate 8 from `[0,4]`, `[1,4]`, `[2,4]`, `[3,4]`, `[4,4]`, `[5,4]`.

**Log line:**
```
[Medium Technique 3 - Candidate Lines] digit 8 in box [2,1] is confined to col 4 (cells [6,4],[7,4]) → eliminated from [0,4] outside the box
```

---

### Technique 4 — Double Pairs

**Principle.** Consider a horizontal band of three boxes sharing the same three
rows. If digit `k` is a candidate in exactly the same two rows in two of those
three boxes, then in the third box `k` cannot appear in those two rows — the
third row of the band must provide the remaining placement. Eliminate `k` from
those two rows in the third box.

The same logic applies to vertical stacks (three boxes sharing three columns).

**Example — horizontal band.** Band 0 (rows 0–2), digit 6:

```
 band 0, digit 6 candidates:
              box [0,0]          box [0,1]          box [0,2]
 row 0:   [6]  ·    ·    │    ·   [6]   ·    │   [6]  ·    ·
 row 1:    ·   ·    ·    │    ·    ·    ·    │    ·   ·    ·   ← no 6 possible
 row 2:   [6]  ·    ·    │    ·   [6]   ·    │   [6]  ·   [6]
```

Box `[0,0]`: digit 6 appears only in rows 0 and 2.
Box `[0,1]`: digit 6 appears only in rows 0 and 2 — same pair.

→ In box `[0,2]`, digit 6 cannot be in rows 0 or 2 (those rows' contributions
are claimed by boxes `[0,0]` and `[0,1]`). Digit 6 in box `[0,2]` must be in
row 1.

→ Eliminate 6 from `[0,6]`, `[0,7]`, `[0,8]`, `[2,6]`, `[2,7]`, `[2,8]`.

**Log line:**
```
[Medium Technique 4 - Double Pairs] digit 6 confined to rows [0 2] in boxes [0,0] and [0,1] → digit must be on row 1 in box [0,2], eliminated from rows [0 2]: [0,6],[2,7]
```

---

### Technique 5 — Multiple Lines  *(Box–Line Reduction)*

**Principle.** This is the reverse of Technique 3. If, in a given row, all
candidates for digit `k` fall within the same box, then the row's `k` placement
will occur inside that box. No other row of the same box can hold `k`.

The same logic applies column-wise.

**Example — row → box.** In row 2, digit 5 has candidates only at `[2,3]` and
`[2,5]`, both in box `[0,1]` (cols 3–5):

```
 row 2:   7   9   2 │ [5]  4  [5]│  8   3   1
                       ↑        ↑
                       both inside box [0,1]
```

Digit 5 in row 2 is confined to box `[0,1]`. Therefore rows 0 and 1 within
box `[0,1]` cannot contain 5 (row 2 already "owns" 5 for that box).

→ Eliminate 5 from `[0,3]`, `[0,4]`, `[0,5]`, `[1,3]`, `[1,4]`, `[1,5]`.

**Log line:**
```
[Medium Technique 5 - Multiple Lines] digit 5 in row 2 is confined to box [0,1] (cells [2,3],[2,5]) → eliminated from other rows of that box: [0,4],[1,3]
```

---

## Advanced Techniques

### Technique 6 — Naked Pairs / Triples

**Principle.** Within a unit (row, column, or box), if `N` empty cells
collectively hold exactly `N` distinct candidates — and each cell has at most
`N` candidates — those `N` digits are reserved for those cells. Every other
cell in the unit can be stripped of those candidates.

**Naked Pair example.** In column 7, cells `[2,7]` and `[6,7]` each have
exactly `{3, 9}`:

```
 col 7 candidates:
   row 0:  {1,5,7}
   row 1:  {1,5}
   row 2:  {3,9}    ←─┐ naked pair
   row 3:  {1,5,7}    │ {3,9} is locked to
   row 4:  {5,7}      │ these two cells
   row 5:  {1,5}      │
   row 6:  {3,9}    ←─┘
   row 7:  {1,7}
   row 8:  {5,7}
```

Since `[2,7]` and `[6,7]` must hold 3 and 9, no other cell in column 7 can
contain either digit.

→ Eliminate 3 from `[0,7]` and any other cells in column 7 that hold 3.

**Naked Triple example.** Three cells in a box have candidates `{1,4}`,
`{4,8}`, and `{1,8}`. Together they cover exactly `{1,4,8}` → no other cell
in that box can contain 1, 4, or 8.

**Log line:**
```
[Advanced Technique 6 - Naked Pairs/Triples] naked pair: cells [2,7],[6,7] share candidates [3 9] → eliminated 2 candidates from [0,7],[3,7]
```

---

### Technique 7 — Hidden Pairs / Triples

**Principle.** Within a unit, if `N` candidates appear in a combined total of
exactly `N` cells (and nowhere else in the unit), those cells must hold those
`N` values. All other candidates can be removed from those cells.

This is the dual of Technique 6: instead of cells that share candidates, you
look for candidates that share cells.

**Hidden Pair example.** In row 3, digits 2 and 7 are candidates only in
`[3,1]` and `[3,6]` — no other cell in row 3 has either:

```
 row 3 candidates:
   [3,0]: {5,8,9}
   [3,1]: {2,5,7}   ←─┐ hidden pair
   [3,2]: {5,8,9}     │ only cells in row 3
   [3,3]: {5,8,9}     │ that can hold 2 or 7
   [3,4]: {3,5,8}     │
   [3,5]: {4,5,9}     │
   [3,6]: {2,5,7}   ←─┘
   [3,7]: {6,8}
   [3,8]: {4,6}
```

Cells `[3,1]` and `[3,6]` must hold 2 and 7 between them.

→ Eliminate 5 from `[3,1]`, eliminate 5 from `[3,6]`.

**Hidden Triple example.** In a column, digits 1, 4, 6 each appear only in the
same three cells `[r1,c]`, `[r2,c]`, `[r3,c]`. Those cells must hold 1, 4, 6.
→ Remove every other candidate from those three cells.

**Log line:**
```
[Advanced Technique 7 - Hidden Pairs/Triples] hidden pair: candidates [2 7] are confined to cells [3,1],[3,6] → eliminated 2 other candidates from those cells
```

---

## Master Techniques

### Technique 8 — X-Wing

**Principle.** For digit `k`, scan every row. If exactly two rows each have
`k` as a candidate in exactly two columns, and both rows share the same two
columns, then `k` is confined to the four corner cells of that rectangle. No
other row can place `k` in either of those two columns.

A symmetric check is also done column-wise.

**Example — row-based.** Digit 5 appears in exactly two columns in two rows:

```
      col: 0   1   2   3   4   5   6   7   8
 row 1:    ·   ·  [5]  ·   ·   ·   ·  [5]  ·     ← exactly cols 2 and 7
 row 5:    ·   ·  [5]  ·   ·   ·   ·  [5]  ·     ← exactly cols 2 and 7
```

Columns 2 and 7 must receive digit 5 from rows 1 and 5. No other row can
supply 5 to those columns.

→ Eliminate 5 from column 2 in rows 0, 2, 3, 4, 6, 7, 8 (same for column 7).

**Log line:**
```
[Master Technique 8 - X-Wing] digit 5 — X-Wing on rows 1,5 cols 2,7 eliminates 5 from [3,2]
```

---

### Technique 9 — Swordfish

**Principle.** A generalisation of X-Wing to three rows. If digit `k` appears
in 2 or 3 cells in each of three different rows, and the union of all those
column positions is exactly three columns, then `k` in those three columns is
locked to those three rows. Eliminate `k` from those columns in every other row.

A symmetric version operates on columns.

**Example — row-based.** Digit 4 in three rows, each contributing 2 column
positions, union = exactly `{1, 4, 8}`:

```
      col: 1       4       8
 row 0:   [4]      ·      [4]     cols {1, 8}
 row 3:   [4]     [4]      ·      cols {1, 4}
 row 6:    ·      [4]     [4]     cols {4, 8}
 ──────────────────────────────
 union:  {1}    {1,4}   {1,8} → {1, 4, 8}  (exactly 3)
```

Digit 4 in columns 1, 4, 8 belongs to rows 0, 3, 6.

→ Eliminate 4 from columns 1, 4, 8 in rows 1, 2, 4, 5, 7, 8.

**Log line:**
```
[Master Technique 9 - Swordfish] digit 4 — Swordfish on rows 0,3,6 cols [1 4 8] eliminates 4 from [1,4]
```

---

### Technique 10 — Forcing Chains  *(Simple Coloring)*

**Principle.** For digit `k`, identify every unit (row, column, box) where `k`
appears in exactly two cells — a *conjugate pair* (one cell holds `k`, the
other does not). Build a graph connecting these pairs and assign alternating
colours (0 / 1) via BFS: two adjacent cells always get opposite colours.

Two elimination rules follow:

**Rule 1 — Same-colour conflict.** If two cells of the same colour share a unit
(they *see* each other), they cannot both hold `k`. The entire colour group is
wrong → eliminate `k` from every cell of that colour.

**Rule 2 — External elimination.** If an empty cell outside the chain can see
at least one chain cell of colour 0 *and* at least one of colour 1, then
regardless of which colouring is correct that cell is always covered → eliminate
`k` from it.

**Example.** Digit 7 forms a closed chain:

```
 [0,2] ──── row 0 ──── [0,8]
   │                     │
  col 2                col 8
   │                     │
 [5,2] ──── row 5 ──── [5,8]
```

2-colouring: `[0,2]=A`, `[0,8]=B`, `[5,8]=A`, `[5,2]=B`.

- Cell `[3,2]` (not in chain) sees `[0,2]` (colour A, col 2) and `[5,2]`
  (colour B, col 2). It sees both colours → Rule 2: eliminate 7 from `[3,2]`.
- If `[0,2]` and `[5,8]` (both colour A) happen to share a box,
  that would trigger Rule 1: they cannot both be true → eliminate all colour-A
  cells.

**Log lines:**
```
[Master Technique 10 - Forcing Chains] digit 7 — [3,2] sees both colors → eliminate
[Master Technique 10 - Forcing Chains] digit 7 — coloring conflict: color 0 at [2,5] → eliminate
```

---

## Samurai Techniques

Last-resort techniques that rely on hypothesis and contradiction rather than
direct inference. They are attempted only when every lower-level technique has
exhausted its possibilities.

---

### Technique 11 — Nishio

**Principle.** For each candidate `k` in each empty cell, *assume* `k` is
placed there and propagate the consequences — without touching the actual grid.
Two propagation passes:

1. **Peer elimination.** Remove `k` from every cell that shares a row, column,
   or box with the assumed cell.
2. **Naked-single cascade.** Whenever a cell is left with exactly one candidate,
   treat it as a forced placement and propagate its value to its own peers.
   Repeat until no more singles are forced.

If any cell's candidate set becomes empty, the assumption leads to a
contradiction: digit `k` cannot go in the assumed cell. Eliminate it.

The probe operates *exclusively on the internal candidate array* — no grid
values are written. The candidate snapshot is fully restored before moving on.

**Example.** Current candidates at three cells:

```
 [3,4]: {2, 6}
 [4,3]: {3, 6}    ← shares box [1,1] with [3,4]
 [7,3]: {3, 8}    ← shares column 3 with [4,3]
```

**Probe: assume 6 at `[3,4]`.**

Step 1 — peer elimination: remove 6 from all peers of `[3,4]`:
- `[4,3]` (box [1,1]) loses 6 → `[4,3]` = `{3}`.

Step 2 — single cascade: `[4,3]` now has one candidate, 3. Remove 3 from all
peers of `[4,3]`:
- `[7,3]` (column 3) loses 3 → `[7,3]` = `{}`. **Contradiction.**

6 is impossible at `[3,4]`. Eliminate it.
→ `[3,4]` = `{2}` alone; Technique 2 places it on the next iteration.

**Log line:**
```
[Samurai Technique 11 - Nishio] placing 6 at [3,4] leads to contradiction → eliminated
```

---

### Technique 12 — Guessing

**Principle.** When every other technique has failed, pick the empty cell with
the fewest remaining candidates — the *Minimum Remaining Values* heuristic,
which minimises wasted work when the guess is wrong. For each candidate:

1. **Clone** the entire solver state: a fresh grid copy plus a full copy of the
   current candidate sets.
2. **Place** the candidate in the cloned solver.
3. **Run** the complete solve loop (Techniques 1–12) on the clone.
4. **If the clone succeeds** (complete, valid grid): adopt the solution, copy
   all values back, and merge the clone's statistics into the parent's.
5. **If the clone fails** (deadend): discard and try the next candidate.

The clone runs at zero delay and suppresses its own statistics output. Failed
guesses appear only as brief log messages; the successful guess's inner work is
attributed to the techniques actually used inside the clone.

Because the clone inherits all candidates computed so far, the inner solve loop
often finishes with easy techniques rather than needing further recursion.

**Example.** All Techniques 1–11 have stalled. The minimum-candidate cell is
`[4,7]` = `{3, 8}` (2 candidates).

- Try 3 at `[4,7]`: inner solve reaches a contradiction → discard.
- Try 8 at `[4,7]`: inner solve completes the grid → adopt.

**Log lines:**
```
[Samurai Technique 12 - Guessing] trying 3 at [4,7] (2 candidates remaining in cell)
[Samurai Technique 12 - Guessing] guess 3 at [4,7] failed, trying next candidate
[Samurai Technique 12 - Guessing] trying 8 at [4,7] (2 candidates remaining in cell)
[Samurai Technique 12 - Guessing] guess 8 at [4,7] succeeded → adopting solution
```

---

## The Solve Loop

Techniques are attempted in a fixed priority order. As soon as any technique
makes progress — a placement *or* at least one elimination — the loop restarts
from the top:

```
 ┌──────────────────────────────────────────────────────────────────────┐
 │  T2 → T1 → T3 → T4 → T5 → T6 → T7 → T8 → T9 → T10 → T11 → T12   │
 │  ↑                                                              │   │
 │  └──────────────── restart on any progress ───────────────────-─┘   │
 └──────────────────────────────────────────────────────────────────────┘
```

Note that T2 (Single Candidate) is attempted before T1 (Single Position).
Both are O(n²) scans, but T2 is purely cell-local and tends to run faster.
After any elimination by a medium/advanced/master technique, it is common for
T2 to immediately resolve several cells.

When no technique makes progress, the solver logs a deadend and exits. Use the
`-limit n` flag (1–12) to restrict the solver to Techniques 1–n, making it
possible to observe exactly which techniques a given puzzle requires.

---

## Statistics Output

At the end of each run a summary table is printed:

```
=== Logic Solver Statistics ===
  EasyTechnique 1 - Single Position                      : 7 cells filled
  EasyTechnique 2 - Single Candidate                     : 37 cells filled
  Medium Technique 3 - Candidate Lines                   : 11 candidates eliminated
  Medium Technique 4 - Double Pairs                      : not used
  Medium Technique 5 - Multiple Lines                    : not used
  Advanced Technique 6 - Naked Pairs/Triples             : 2 candidates eliminated
  Advanced Technique 7 - Hidden Pairs/Triples            : not used
  Master Technique 8 - X-Wing                            : not used
  Master Technique 9 - Swordfish                         : not used
  Master Technique 10 - Forcing Chains                   : not used
  Samurai Technique 11 - Nishio                          : not used
  Samurai Technique 12 - Guessing                        : not used
```

- **cells filled** — the technique directly placed a digit.
- **candidates eliminated** — the technique removed a possibility without yet
  placing a digit.
- **not used** — the technique was not the deciding factor for any step.

When Guessing is used, placements and eliminations made by techniques inside
a successful clone are **merged back** into the parent's statistics. The final
table therefore reflects all work done, including inside guessing branches.

---

## Puzzle Difficulty and Technique Requirements

| Puzzle type                          | Techniques typically needed     |
|--------------------------------------|---------------------------------|
| Easy / beginner                      | 1, 2                            |
| Medium                               | 1, 2, 3, possibly 4–5           |
| Hard                                 | 1–6, sometimes 7                |
| Expert                               | 1–10                            |
| Minimal givens / no unique solution  | 1–12 (Guessing required)        |

Puzzles with a unique solution can almost always be solved by pure logic
(Techniques 1–11). Puzzles with insufficient constraints — such as
`_examples/not-unique-solution.json` — require Guessing to pick one valid
completion among several.
