package solver

import (
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/jtbonhomme/sugoku/internal/sudoku"
)

const (
	techSinglePosition  = "EasyTechnique 1 - Single Position"
	techSingleCandidate = "EasyTechnique 2 - Single Candidate"
	techCandidateLines  = "Medium Technique 3 - Candidate Lines"
	techDoublePairs     = "Medium Technique 4 - Double Pairs"
	techMultipleLines   = "Medium Technique 5 - Multiple Lines"
	techNakedPairs      = "Advanced Technique 6 - Naked Pairs/Triples"
	techHiddenPairs     = "Advanced Technique 7 - Hidden Pairs/Triples"
	techXWing          = "Master Technique 8 - X-Wing"
	techSwordfish      = "Master Technique 9 - Swordfish"
	techForcingChains  = "Master Technique 10 - Forcing Chains"
	techNishio         = "Samurai Technique 11 - Nishio"
	techGuessing       = "Samurai Technique 12 - Guessing"
)

var techOrder = []string{
	techSinglePosition,
	techSingleCandidate,
	techCandidateLines,
	techDoublePairs,
	techMultipleLines,
	techNakedPairs,
	techHiddenPairs,
	techXWing,
	techSwordfish,
	techForcingChains,
	techNishio,
	techGuessing,
}

type cell struct{ row, col int }

// logicSolver maintient un ensemble de candidats séparé de la grille pour permettre
// les éliminations sans modifier les valeurs. L'état de la grille est la source de vérité.
type logicSolver struct {
	grid          *sudoku.Grid
	cands         [sudoku.Dim][sudoku.Dim][sudoku.Dim + 1]bool // cands[r][c][v] vrai si v (1-9) est candidat
	speed         int
	noCandidates  bool
	limit         int            // niveau maximum de technique autorisé (1-12)
	fills         map[string]int // cellules remplies par technique
	elims         map[string]int // candidats éliminés par technique
	dead          bool
	suppressStats bool           // vrai pour les solveurs clonés (Guessing)
}

// SolveWithLogic résout la grille par déduction logique pure.
// limit indique le niveau maximum de technique à utiliser (1-12, 12 = toutes).
func SolveWithLogic(grid *sudoku.Grid, speed int, noCandidates bool, limit int) bool {
	if limit < 1 {
		limit = 1
	}
	if limit > 12 {
		limit = 12
	}
	s := &logicSolver{
		grid:         grid,
		speed:        speed,
		noCandidates: noCandidates,
		limit:        limit,
		fills:        make(map[string]int),
		elims:        make(map[string]int),
	}
	return s.solve()
}

// ── helpers ─────────────────────────────────────────────────────────────────

func (s *logicSolver) initCandidates() {
	for row := 0; row < sudoku.Dim; row++ {
		for col := 0; col < sudoku.Dim; col++ {
			if !s.grid.CellIsEmpty(row, col) {
				continue
			}
			for k := 1; k <= sudoku.Dim; k++ {
				if s.grid.MissingInRow(byte(k), row) &&
					s.grid.MissingInColumn(byte(k), col) &&
					s.grid.MissingInBlock(byte(k), row, col) {
					s.cands[row][col][k] = true
				}
			}
		}
	}
}

// placeValue écrit une valeur dans la grille et propage l'élimination aux voisins.
func (s *logicSolver) placeValue(row, col int, val byte) {
	s.grid.Write(row, col, val)
	v := int(val)
	for k := 1; k <= sudoku.Dim; k++ {
		s.cands[row][col][k] = false
	}
	for c := 0; c < sudoku.Dim; c++ {
		s.cands[row][c][v] = false
	}
	for r := 0; r < sudoku.Dim; r++ {
		s.cands[r][col][v] = false
	}
	br, bc := (row/3)*3, (col/3)*3
	for r := br; r < br+3; r++ {
		for c := bc; c < bc+3; c++ {
			s.cands[r][c][v] = false
		}
	}
}

// eliminate supprime un candidat. Retourne true si réellement supprimé, détecte l'impasse.
func (s *logicSolver) eliminate(row, col, val int) bool {
	if !s.grid.CellIsEmpty(row, col) || !s.cands[row][col][val] {
		return false
	}
	s.cands[row][col][val] = false
	if s.candidateCount(row, col) == 0 {
		log.Printf("deadend: cell [%d,%d] has no candidates left after eliminating %d", row, col, val)
		s.dead = true
	}
	return true
}

func (s *logicSolver) candidateList(row, col int) []int {
	var list []int
	for k := 1; k <= sudoku.Dim; k++ {
		if s.cands[row][col][k] {
			list = append(list, k)
		}
	}
	return list
}

func (s *logicSolver) candidateCount(row, col int) int {
	n := 0
	for k := 1; k <= sudoku.Dim; k++ {
		if s.cands[row][col][k] {
			n++
		}
	}
	return n
}

func (s *logicSolver) syncCandidatesToGrid() {
	for row := 0; row < sudoku.Dim; row++ {
		for col := 0; col < sudoku.Dim; col++ {
			s.grid.ResetCandidates(row, col)
			for k := 1; k <= sudoku.Dim; k++ {
				if s.cands[row][col][k] {
					s.grid.SetCandidate(row, col, byte(k))
				}
			}
		}
	}
}

func (s *logicSolver) sync() {
	if !s.noCandidates {
		s.syncCandidatesToGrid()
	}
}

func (s *logicSolver) countEmpty() int {
	n := 0
	for row := 0; row < sudoku.Dim; row++ {
		for col := 0; col < sudoku.Dim; col++ {
			if s.grid.CellIsEmpty(row, col) {
				n++
			}
		}
	}
	return n
}

// getAllUnits retourne les 27 unités (9 lignes + 9 colonnes + 9 blocs).
func (s *logicSolver) getAllUnits() [][]cell {
	units := make([][]cell, 0, 27)
	for row := 0; row < sudoku.Dim; row++ {
		u := make([]cell, sudoku.Dim)
		for col := 0; col < sudoku.Dim; col++ {
			u[col] = cell{row, col}
		}
		units = append(units, u)
	}
	for col := 0; col < sudoku.Dim; col++ {
		u := make([]cell, sudoku.Dim)
		for row := 0; row < sudoku.Dim; row++ {
			u[row] = cell{row, col}
		}
		units = append(units, u)
	}
	for br := 0; br < 3; br++ {
		for bc := 0; bc < 3; bc++ {
			var u []cell
			for r := br * 3; r < br*3+3; r++ {
				for c := bc * 3; c < bc*3+3; c++ {
					u = append(u, cell{r, c})
				}
			}
			units = append(units, u)
		}
	}
	return units
}

func formatCells(cells []cell) string {
	parts := make([]string, len(cells))
	for i, c := range cells {
		parts[i] = fmt.Sprintf("[%d,%d]", c.row, c.col)
	}
	return strings.Join(parts, ",")
}

func sortedInts(m map[int]bool) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}

func sortedCells(m map[cell]bool) []cell {
	cells := make([]cell, 0, len(m))
	for c := range m {
		cells = append(cells, c)
	}
	sort.Slice(cells, func(i, j int) bool {
		if cells[i].row != cells[j].row {
			return cells[i].row < cells[j].row
		}
		return cells[i].col < cells[j].col
	})
	return cells
}

func intSetsEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// combinations génère toutes les combinaisons de `size` indices parmi n.
func combinations(n, size int) [][]int {
	var result [][]int
	var gen func(start int, cur []int)
	gen = func(start int, cur []int) {
		if len(cur) == size {
			cp := make([]int, size)
			copy(cp, cur)
			result = append(result, cp)
			return
		}
		for i := start; i < n; i++ {
			// cur[:len(cur):len(cur)] force un nouvel array à chaque append
			gen(i+1, append(cur[:len(cur):len(cur)], i))
		}
	}
	gen(0, nil)
	return result
}

func (s *logicSolver) printStats() {
	log.Println("=== Logic Solver Statistics ===")
	for _, tech := range techOrder {
		f, e := s.fills[tech], s.elims[tech]
		switch {
		case f > 0 && e > 0:
			log.Printf("  %-54s : %d cells filled, %d candidates eliminated", tech, f, e)
		case f > 0:
			log.Printf("  %-54s : %d cells filled", tech, f)
		case e > 0:
			log.Printf("  %-54s : %d candidates eliminated", tech, e)
		default:
			log.Printf("  %-54s : not used", tech)
		}
	}
}

// ── main loop ────────────────────────────────────────────────────────────────

func (s *logicSolver) solve() bool {
	s.initCandidates()
	s.sync()
	return s.solveLoop()
}

// solveLoop exécute la boucle principale sans réinitialiser les candidats.
// Appelé directement par les solveurs clonés (Guessing) dont les candidats
// ont déjà été initialisés et copiés depuis le solveur parent.
func (s *logicSolver) solveLoop() bool {
	for {
		time.Sleep(time.Millisecond * time.Duration(s.speed))

		if s.dead {
			break
		}
		if s.grid.IsComplete() {
			if !s.suppressStats {
				s.printStats()
			}
			return true
		}

		if s.limit >= 2 {
			if s.applySingleCandidate() {
				s.sync()
				continue
			}
			if s.dead {
				break
			}
		}

		if s.limit >= 1 {
			if s.applySinglePosition() {
				s.sync()
				continue
			}
			if s.dead {
				break
			}
		}

		if s.limit >= 3 {
			if s.applyCandidateLines() {
				s.sync()
				continue
			}
			if s.dead {
				break
			}
		}

		if s.limit >= 4 {
			if s.applyDoublePairs() {
				s.sync()
				continue
			}
			if s.dead {
				break
			}
		}

		if s.limit >= 5 {
			if s.applyMultipleLines() {
				s.sync()
				continue
			}
			if s.dead {
				break
			}
		}

		if s.limit >= 6 {
			if s.applyNakedPairsTriples() {
				s.sync()
				continue
			}
			if s.dead {
				break
			}
		}

		if s.limit >= 7 {
			if s.applyHiddenPairsTriples() {
				s.sync()
				continue
			}
			if s.dead {
				break
			}
		}

		if s.limit >= 8 {
			if s.applyXWing() {
				s.sync()
				continue
			}
			if s.dead {
				break
			}
		}

		if s.limit >= 9 {
			if s.applySwordfish() {
				s.sync()
				continue
			}
			if s.dead {
				break
			}
		}

		if s.limit >= 10 {
			if s.applyForcingChains() {
				s.sync()
				continue
			}
			if s.dead {
				break
			}
		}

		if s.limit >= 11 {
			if s.applyNishio() {
				s.sync()
				continue
			}
			if s.dead {
				break
			}
		}

		if s.limit >= 12 {
			if s.applyGuessing() {
				s.sync()
				continue
			}
			if s.dead {
				break
			}
		}

		if !s.suppressStats {
			log.Printf("deadend: no technique at level ≤ %d made progress, %d cells remain empty",
				s.limit, s.countEmpty())
			if s.limit < 12 {
				log.Printf("hint: try increasing the technique limit (current: %d, max: 12)", s.limit)
			} else {
				log.Printf("this puzzle cannot be solved by any of the implemented techniques; consider using backtracking")
			}
		}
		break
	}

	if !s.suppressStats {
		s.printStats()
	}
	return s.grid.IsComplete()
}

// ── Technique 2 — Single Candidate (naked single) ────────────────────────────
// Une case n'a qu'un seul candidat possible.

func (s *logicSolver) applySingleCandidate() bool {
	for row := 0; row < sudoku.Dim; row++ {
		for col := 0; col < sudoku.Dim; col++ {
			if !s.grid.CellIsEmpty(row, col) {
				continue
			}
			cands := s.candidateList(row, col)
			if len(cands) == 0 {
				log.Printf("deadend: cell [%d,%d] has no candidates", row, col)
				s.dead = true
				return false
			}
			if len(cands) == 1 {
				log.Printf("[%s] [%d,%d] = %d: only candidate remaining in this cell after all eliminations",
					techSingleCandidate, row, col, cands[0])
				s.placeValue(row, col, byte(cands[0]))
				s.fills[techSingleCandidate]++
				return true
			}
		}
	}
	return false
}

// ── Technique 1 — Single Position (hidden single) ───────────────────────────
// Dans une unité (ligne/colonne/bloc), un chiffre n'a qu'une seule case possible.

func (s *logicSolver) applySinglePosition() bool {
	// Lignes
	for row := 0; row < sudoku.Dim; row++ {
		for k := 1; k <= sudoku.Dim; k++ {
			if !s.grid.MissingInRow(byte(k), row) {
				continue
			}
			var positions []cell
			for col := 0; col < sudoku.Dim; col++ {
				if s.grid.CellIsEmpty(row, col) && s.cands[row][col][k] {
					positions = append(positions, cell{row, col})
				}
			}
			if len(positions) == 0 {
				log.Printf("deadend: digit %d has no valid position in row %d", k, row)
				s.dead = true
				return false
			}
			if len(positions) == 1 {
				c := positions[0]
				log.Printf("[%s] [%d,%d] = %d: digit %d has only one valid position in row %d (all other cells in row already have conflicting values)",
					techSinglePosition, c.row, c.col, k, k, row)
				s.placeValue(c.row, c.col, byte(k))
				s.fills[techSinglePosition]++
				return true
			}
		}
	}
	// Colonnes
	for col := 0; col < sudoku.Dim; col++ {
		for k := 1; k <= sudoku.Dim; k++ {
			if !s.grid.MissingInColumn(byte(k), col) {
				continue
			}
			var positions []cell
			for row := 0; row < sudoku.Dim; row++ {
				if s.grid.CellIsEmpty(row, col) && s.cands[row][col][k] {
					positions = append(positions, cell{row, col})
				}
			}
			if len(positions) == 0 {
				log.Printf("deadend: digit %d has no valid position in col %d", k, col)
				s.dead = true
				return false
			}
			if len(positions) == 1 {
				c := positions[0]
				log.Printf("[%s] [%d,%d] = %d: digit %d has only one valid position in col %d (all other cells in column already have conflicting values)",
					techSinglePosition, c.row, c.col, k, k, col)
				s.placeValue(c.row, c.col, byte(k))
				s.fills[techSinglePosition]++
				return true
			}
		}
	}
	// Blocs 3×3
	for br := 0; br < 3; br++ {
		for bc := 0; bc < 3; bc++ {
			for k := 1; k <= sudoku.Dim; k++ {
				if !s.grid.MissingInBlock(byte(k), br*3, bc*3) {
					continue
				}
				var positions []cell
				for r := br * 3; r < br*3+3; r++ {
					for c := bc * 3; c < bc*3+3; c++ {
						if s.grid.CellIsEmpty(r, c) && s.cands[r][c][k] {
							positions = append(positions, cell{r, c})
						}
					}
				}
				if len(positions) == 0 {
					log.Printf("deadend: digit %d has no valid position in box [%d,%d]", k, br, bc)
					s.dead = true
					return false
				}
				if len(positions) == 1 {
					c := positions[0]
					log.Printf("[%s] [%d,%d] = %d: digit %d has only one valid position in box [%d,%d] (all other cells in box already have conflicting values)",
						techSinglePosition, c.row, c.col, k, k, br, bc)
					s.placeValue(c.row, c.col, byte(k))
					s.fills[techSinglePosition]++
					return true
				}
			}
		}
	}
	return false
}

// ── Technique 3 — Candidate Lines (pointing pairs/triples) ──────────────────
// Dans un bloc, si tous les candidats d'un chiffre se trouvent sur la même ligne ou
// colonne, ce chiffre peut être éliminé des autres cases de cette ligne/colonne hors du bloc.

func (s *logicSolver) applyCandidateLines() bool {
	eliminated := false
	for br := 0; br < 3; br++ {
		for bc := 0; bc < 3; bc++ {
			for k := 1; k <= sudoku.Dim; k++ {
				var boxCells []cell
				for r := br * 3; r < br*3+3; r++ {
					for c := bc * 3; c < bc*3+3; c++ {
						if s.grid.CellIsEmpty(r, c) && s.cands[r][c][k] {
							boxCells = append(boxCells, cell{r, c})
						}
					}
				}
				if len(boxCells) < 2 {
					continue
				}

				// Tous dans la même ligne ?
				sameRow := true
				for _, c := range boxCells[1:] {
					if c.row != boxCells[0].row {
						sameRow = false
						break
					}
				}
				if sameRow {
					row := boxCells[0].row
					var elimCells []cell
					for col := 0; col < sudoku.Dim; col++ {
						if col/3 == bc {
							continue
						}
						if s.eliminate(row, col, k) {
							elimCells = append(elimCells, cell{row, col})
						}
					}
					if len(elimCells) > 0 {
						log.Printf("[%s] digit %d in box [%d,%d] is confined to row %d (cells %s) → eliminated from %s outside the box",
							techCandidateLines, k, br, bc, row, formatCells(boxCells), formatCells(elimCells))
						s.elims[techCandidateLines] += len(elimCells)
						eliminated = true
					}
					if s.dead {
						return false
					}
				}

				// Tous dans la même colonne ?
				sameCol := true
				for _, c := range boxCells[1:] {
					if c.col != boxCells[0].col {
						sameCol = false
						break
					}
				}
				if sameCol {
					col := boxCells[0].col
					var elimCells []cell
					for row := 0; row < sudoku.Dim; row++ {
						if row/3 == br {
							continue
						}
						if s.eliminate(row, col, k) {
							elimCells = append(elimCells, cell{row, col})
						}
					}
					if len(elimCells) > 0 {
						log.Printf("[%s] digit %d in box [%d,%d] is confined to col %d (cells %s) → eliminated from %s outside the box",
							techCandidateLines, k, br, bc, col, formatCells(boxCells), formatCells(elimCells))
						s.elims[techCandidateLines] += len(elimCells)
						eliminated = true
					}
					if s.dead {
						return false
					}
				}
			}
		}
	}
	return eliminated
}

// ── Technique 4 — Double Pairs ───────────────────────────────────────────────
// Dans une bande (3 blocs alignés), si un chiffre est confiné aux mêmes 2 lignes (ou colonnes)
// dans 2 des 3 blocs, alors dans le 3ème bloc ce chiffre ne peut être que sur la 3ème ligne
// (ou colonne), donc on l'élimine des 2 premières lignes (ou colonnes) dans ce 3ème bloc.

func (s *logicSolver) applyDoublePairs() bool {
	eliminated := false

	// Bandes horizontales (3 blocs partageant les mêmes 3 lignes)
	for band := 0; band < 3; band++ {
		for k := 1; k <= sudoku.Dim; k++ {
			for b1 := 0; b1 < 3; b1++ {
				for b2 := b1 + 1; b2 < 3; b2++ {
					b3 := 3 - b1 - b2
					rows1 := s.rowsWithCandInBox(band, b1, k)
					rows2 := s.rowsWithCandInBox(band, b2, k)
					if len(rows1) != 2 || len(rows2) != 2 || !intSetsEqual(rows1, rows2) {
						continue
					}
					var elimCells []cell
					for _, row := range rows1 {
						for c := b3 * 3; c < b3*3+3; c++ {
							if s.eliminate(row, c, k) {
								elimCells = append(elimCells, cell{row, c})
							}
						}
					}
					if len(elimCells) > 0 {
						log.Printf("[%s] digit %d confined to rows %v in boxes [%d,%d] and [%d,%d] → digit must be on row %d in box [%d,%d], eliminated from rows %v: %s",
							techDoublePairs, k, rows1, band, b1, band, b2,
							(band*3+3)-rows1[0]-rows1[1], band, b3, rows1, formatCells(elimCells))
						s.elims[techDoublePairs] += len(elimCells)
						eliminated = true
					}
					if s.dead {
						return false
					}
				}
			}
		}
	}

	// Bandes verticales (3 blocs partageant les mêmes 3 colonnes)
	for stack := 0; stack < 3; stack++ {
		for k := 1; k <= sudoku.Dim; k++ {
			for b1 := 0; b1 < 3; b1++ {
				for b2 := b1 + 1; b2 < 3; b2++ {
					b3 := 3 - b1 - b2
					cols1 := s.colsWithCandInBox(b1, stack, k)
					cols2 := s.colsWithCandInBox(b2, stack, k)
					if len(cols1) != 2 || len(cols2) != 2 || !intSetsEqual(cols1, cols2) {
						continue
					}
					var elimCells []cell
					for _, col := range cols1 {
						for r := b3 * 3; r < b3*3+3; r++ {
							if s.eliminate(r, col, k) {
								elimCells = append(elimCells, cell{r, col})
							}
						}
					}
					if len(elimCells) > 0 {
						log.Printf("[%s] digit %d confined to cols %v in boxes [%d,%d] and [%d,%d] → digit must be on remaining col in box [%d,%d], eliminated from cols %v: %s",
							techDoublePairs, k, cols1, b1, stack, b2, stack, b3, stack, cols1, formatCells(elimCells))
						s.elims[techDoublePairs] += len(elimCells)
						eliminated = true
					}
					if s.dead {
						return false
					}
				}
			}
		}
	}

	return eliminated
}

func (s *logicSolver) rowsWithCandInBox(band, boxCol, k int) []int {
	rowSet := make(map[int]bool)
	for r := band * 3; r < band*3+3; r++ {
		for c := boxCol * 3; c < boxCol*3+3; c++ {
			if s.grid.CellIsEmpty(r, c) && s.cands[r][c][k] {
				rowSet[r] = true
			}
		}
	}
	rows := make([]int, 0, len(rowSet))
	for r := range rowSet {
		rows = append(rows, r)
	}
	sort.Ints(rows)
	return rows
}

func (s *logicSolver) colsWithCandInBox(boxRow, stack, k int) []int {
	colSet := make(map[int]bool)
	for r := boxRow * 3; r < boxRow*3+3; r++ {
		for c := stack * 3; c < stack*3+3; c++ {
			if s.grid.CellIsEmpty(r, c) && s.cands[r][c][k] {
				colSet[c] = true
			}
		}
	}
	cols := make([]int, 0, len(colSet))
	for c := range colSet {
		cols = append(cols, c)
	}
	sort.Ints(cols)
	return cols
}

// ── Technique 5 — Multiple Lines (Box-Line Reduction) ───────────────────────
// Réciproque de Candidate Lines : dans une ligne ou colonne, si tous les candidats
// d'un chiffre se trouvent dans le même bloc, on l'élimine des autres cases de ce bloc.

func (s *logicSolver) applyMultipleLines() bool {
	eliminated := false

	// Ligne → bloc
	for row := 0; row < sudoku.Dim; row++ {
		for k := 1; k <= sudoku.Dim; k++ {
			if !s.grid.MissingInRow(byte(k), row) {
				continue
			}
			var rowCells []cell
			for col := 0; col < sudoku.Dim; col++ {
				if s.grid.CellIsEmpty(row, col) && s.cands[row][col][k] {
					rowCells = append(rowCells, cell{row, col})
				}
			}
			if len(rowCells) < 2 {
				continue
			}
			allSameBox := true
			for _, c := range rowCells[1:] {
				if c.col/3 != rowCells[0].col/3 {
					allSameBox = false
					break
				}
			}
			if !allSameBox {
				continue
			}
			bc := rowCells[0].col / 3
			br := row / 3
			var elimCells []cell
			for r := br * 3; r < br*3+3; r++ {
				if r == row {
					continue
				}
				for c := bc * 3; c < bc*3+3; c++ {
					if s.eliminate(r, c, k) {
						elimCells = append(elimCells, cell{r, c})
					}
				}
			}
			if len(elimCells) > 0 {
				log.Printf("[%s] digit %d in row %d is confined to box [%d,%d] (cells %s) → eliminated from other rows of that box: %s",
					techMultipleLines, k, row, br, bc, formatCells(rowCells), formatCells(elimCells))
				s.elims[techMultipleLines] += len(elimCells)
				eliminated = true
			}
			if s.dead {
				return false
			}
		}
	}

	// Colonne → bloc
	for col := 0; col < sudoku.Dim; col++ {
		for k := 1; k <= sudoku.Dim; k++ {
			if !s.grid.MissingInColumn(byte(k), col) {
				continue
			}
			var colCells []cell
			for row := 0; row < sudoku.Dim; row++ {
				if s.grid.CellIsEmpty(row, col) && s.cands[row][col][k] {
					colCells = append(colCells, cell{row, col})
				}
			}
			if len(colCells) < 2 {
				continue
			}
			allSameBox := true
			for _, c := range colCells[1:] {
				if c.row/3 != colCells[0].row/3 {
					allSameBox = false
					break
				}
			}
			if !allSameBox {
				continue
			}
			br := colCells[0].row / 3
			bc := col / 3
			var elimCells []cell
			for r := br * 3; r < br*3+3; r++ {
				for c := bc * 3; c < bc*3+3; c++ {
					if c == col {
						continue
					}
					if s.eliminate(r, c, k) {
						elimCells = append(elimCells, cell{r, c})
					}
				}
			}
			if len(elimCells) > 0 {
				log.Printf("[%s] digit %d in col %d is confined to box [%d,%d] (cells %s) → eliminated from other cols of that box: %s",
					techMultipleLines, k, col, br, bc, formatCells(colCells), formatCells(elimCells))
				s.elims[techMultipleLines] += len(elimCells)
				eliminated = true
			}
			if s.dead {
				return false
			}
		}
	}

	return eliminated
}

// ── Technique 6 — Naked Pairs/Triples ───────────────────────────────────────
// Dans une unité, si N cases ont exactement les mêmes N candidats (N=2 ou 3),
// ces candidats peuvent être éliminés de toutes les autres cases de l'unité.

func (s *logicSolver) applyNakedPairsTriples() bool {
	eliminated := false
	for _, unit := range s.getAllUnits() {
		for size := 2; size <= 3; size++ {
			if s.applyNakedSubset(unit, size) {
				eliminated = true
			}
			if s.dead {
				return false
			}
		}
	}
	return eliminated
}

func (s *logicSolver) applyNakedSubset(unit []cell, size int) bool {
	var candidates []cell
	for _, c := range unit {
		if s.grid.CellIsEmpty(c.row, c.col) && s.candidateCount(c.row, c.col) <= size {
			candidates = append(candidates, c)
		}
	}
	if len(candidates) < size {
		return false
	}

	eliminated := false
	for _, combo := range combinations(len(candidates), size) {
		union := make(map[int]bool)
		for _, idx := range combo {
			c := candidates[idx]
			for k := 1; k <= sudoku.Dim; k++ {
				if s.cands[c.row][c.col][k] {
					union[k] = true
				}
			}
		}
		if len(union) != size {
			continue
		}

		subsetCells := make([]cell, size)
		for i, idx := range combo {
			subsetCells[i] = candidates[idx]
		}
		subsetSet := make(map[cell]bool, size)
		for _, c := range subsetCells {
			subsetSet[c] = true
		}

		elimCellSet := make(map[cell]bool)
		var elimCount int
		for _, c := range unit {
			if subsetSet[c] || !s.grid.CellIsEmpty(c.row, c.col) {
				continue
			}
			for k := range union {
				if s.eliminate(c.row, c.col, k) {
					elimCount++
					elimCellSet[c] = true
				}
			}
		}
		if elimCount > 0 {
			typeName := "pair"
			if size == 3 {
				typeName = "triple"
			}
			log.Printf("[%s] naked %s: cells %s share candidates %v → eliminated %d candidates from %s",
				techNakedPairs, typeName, formatCells(subsetCells), sortedInts(union),
				elimCount, formatCells(sortedCells(elimCellSet)))
			s.elims[techNakedPairs] += elimCount
			eliminated = true
		}
		if s.dead {
			return false
		}
	}
	return eliminated
}

// ── Technique 7 — Hidden Pairs/Triples ──────────────────────────────────────
// Dans une unité, si N candidats n'apparaissent que dans les mêmes N cases (N=2 ou 3),
// tous les autres candidats de ces N cases peuvent être éliminés.

func (s *logicSolver) applyHiddenPairsTriples() bool {
	eliminated := false
	for _, unit := range s.getAllUnits() {
		for size := 2; size <= 3; size++ {
			if s.applyHiddenSubset(unit, size) {
				eliminated = true
			}
			if s.dead {
				return false
			}
		}
	}
	return eliminated
}

func (s *logicSolver) applyHiddenSubset(unit []cell, size int) bool {
	// Pour chaque candidat, lister les cases de l'unité où il apparaît
	candCells := make(map[int][]cell)
	for _, c := range unit {
		if !s.grid.CellIsEmpty(c.row, c.col) {
			continue
		}
		for k := 1; k <= sudoku.Dim; k++ {
			if s.cands[c.row][c.col][k] {
				candCells[k] = append(candCells[k], c)
			}
		}
	}

	// Candidats présents dans exactement 2..size cases
	var restricted []int
	for k, cells := range candCells {
		if len(cells) >= 2 && len(cells) <= size {
			restricted = append(restricted, k)
		}
	}
	sort.Ints(restricted)
	if len(restricted) < size {
		return false
	}

	eliminated := false
	for _, combo := range combinations(len(restricted), size) {
		cellSet := make(map[cell]bool)
		for _, idx := range combo {
			for _, c := range candCells[restricted[idx]] {
				cellSet[c] = true
			}
		}
		if len(cellSet) != size {
			continue
		}

		comboSet := make(map[int]bool, size)
		for _, idx := range combo {
			comboSet[restricted[idx]] = true
		}

		subsetCells := sortedCells(cellSet)
		var elimCount int
		for _, c := range subsetCells {
			for k := 1; k <= sudoku.Dim; k++ {
				if !comboSet[k] {
					if s.eliminate(c.row, c.col, k) {
						elimCount++
					}
				}
			}
		}
		if elimCount > 0 {
			typeName := "pair"
			if size == 3 {
				typeName = "triple"
			}
			log.Printf("[%s] hidden %s: candidates %v are confined to cells %s → eliminated %d other candidates from those cells",
				techHiddenPairs, typeName, sortedInts(comboSet), formatCells(subsetCells), elimCount)
			s.elims[techHiddenPairs] += elimCount
			eliminated = true
		}
		if s.dead {
			return false
		}
	}
	return eliminated
}
