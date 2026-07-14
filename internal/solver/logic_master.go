package solver

import (
	"fmt"
	"log"

	"github.com/jtbonhomme/sugoku/internal/sudoku"
)

// ── Technique 11 — Nishio ────────────────────────────────────────────────────
// Pour chaque candidat k d'une case vide : supposer que k est placé là,
// propager les éliminations aux voisins et enchaîner les naked singles.
// Si une case se retrouve sans candidat → contradiction → k est éliminé.

func (s *logicSolver) applyNishio() bool {
	progress := false
	for row := 0; row < sudoku.Dim; row++ {
		for col := 0; col < sudoku.Dim; col++ {
			if !s.grid.CellIsEmpty(row, col) {
				continue
			}
			for k := 1; k <= sudoku.Dim; k++ {
				if !s.cands[row][col][k] {
					continue
				}
				if s.nishioProbe(row, col, k) {
					log.Printf("%s: placing %d at [%d,%d] leads to contradiction → eliminated",
						techNishio, k, row, col)
					if s.eliminate(row, col, k) {
						s.elims[techNishio]++
						progress = true
					}
				}
			}
		}
	}
	return progress
}

// nishioProbe teste si forcer k en (row,col) mène à une contradiction.
// Opère exclusivement sur s.cands (pas de modification de la grille) et
// restaure l'état avant de retourner.
func (s *logicSolver) nishioProbe(row, col, k int) bool {
	savedCands := s.cands
	savedDead := s.dead
	s.dead = false

	// Forcer k : supprimer tous les autres candidats de la case
	for v := 1; v <= sudoku.Dim; v++ {
		s.cands[row][col][v] = (v == k)
	}

	// Propager : éliminer k de tous les voisins
	for r := 0; r < sudoku.Dim; r++ {
		for c := 0; c < sudoku.Dim; c++ {
			if r == row && c == col {
				continue
			}
			if !s.grid.CellIsEmpty(r, c) {
				continue
			}
			if sees(cell{row, col}, cell{r, c}) && s.cands[r][c][k] {
				s.cands[r][c][k] = false
				if s.candidateCount(r, c) == 0 {
					s.dead = true
				}
			}
		}
	}

	// Enchaîner les naked singles tant que possible
	for !s.dead {
		changed := false
		for r := 0; r < sudoku.Dim; r++ {
			for c := 0; c < sudoku.Dim; c++ {
				if !s.grid.CellIsEmpty(r, c) {
					continue
				}
				if s.candidateCount(r, c) != 1 {
					continue
				}
				var single int
				for v := 1; v <= sudoku.Dim; v++ {
					if s.cands[r][c][v] {
						single = v
						break
					}
				}
				for r2 := 0; r2 < sudoku.Dim; r2++ {
					for c2 := 0; c2 < sudoku.Dim; c2++ {
						if r2 == r && c2 == c {
							continue
						}
						if !s.grid.CellIsEmpty(r2, c2) {
							continue
						}
						if sees(cell{r, c}, cell{r2, c2}) && s.cands[r2][c2][single] {
							s.cands[r2][c2][single] = false
							changed = true
							if s.candidateCount(r2, c2) == 0 {
								s.dead = true
							}
						}
					}
				}
			}
		}
		if !changed {
			break
		}
	}

	contradiction := s.dead
	s.cands = savedCands
	s.dead = savedDead
	return contradiction
}

// ── Technique 12 — Guessing ──────────────────────────────────────────────────
// Dernier recours : choisir la case vide avec le moins de candidats (MRV),
// essayer chaque valeur en clonant l'état complet du solveur, puis résoudre
// récursivement. Si la tentative aboutit, copier la solution ; sinon restaurer.

func (s *logicSolver) applyGuessing() bool {
	// Trouver la case vide avec le moins de candidats (heuristique MRV)
	minCount := sudoku.Dim + 1
	bestRow, bestCol := -1, -1
	for r := 0; r < sudoku.Dim; r++ {
		for c := 0; c < sudoku.Dim; c++ {
			if !s.grid.CellIsEmpty(r, c) {
				continue
			}
			n := s.candidateCount(r, c)
			if n > 0 && n < minCount {
				minCount = n
				bestRow, bestCol = r, c
			}
		}
	}
	if bestRow == -1 {
		return false
	}

	for k := 1; k <= sudoku.Dim; k++ {
		if !s.cands[bestRow][bestCol][k] {
			continue
		}
		log.Printf("%s: trying %d at [%d,%d] (%d candidates remaining in cell)",
			techGuessing, k, bestRow, bestCol, minCount)

		clone := s.cloneSolver()
		clone.placeValue(bestRow, bestCol, byte(k))
		if !clone.dead {
			clone.solveLoop()
		}

		if clone.grid.IsComplete() {
			log.Printf("%s: guess %d at [%d,%d] succeeded → adopting solution",
				techGuessing, k, bestRow, bestCol)
			vals := clone.grid.Values()
			for r := 0; r < sudoku.Dim; r++ {
				for c := 0; c < sudoku.Dim; c++ {
					if s.grid.CellIsEmpty(r, c) {
						s.placeValue(r, c, vals[r][c])
					}
				}
			}
			for tech, n := range clone.fills {
				s.fills[tech] += n
			}
			for tech, n := range clone.elims {
				s.elims[tech] += n
			}
			s.fills[techGuessing]++
			return true
		}

		log.Printf("%s: guess %d at [%d,%d] failed, trying next candidate",
			techGuessing, k, bestRow, bestCol)
	}
	return false
}

// cloneSolver crée un solveur indépendant avec le même état (grille + candidats).
// Le clone n'affiche pas les statistiques et n'a pas de délai.
func (s *logicSolver) cloneSolver() *logicSolver {
	newGrid := sudoku.New()
	vals := s.grid.Values()
	for r := 0; r < sudoku.Dim; r++ {
		for c := 0; c < sudoku.Dim; c++ {
			if vals[r][c] != 0 {
				newGrid.Write(r, c, vals[r][c])
			}
		}
	}
	return &logicSolver{
		grid:          newGrid,
		cands:         s.cands,
		speed:         0,
		noCandidates:  true,
		limit:         s.limit,
		fills:         make(map[string]int),
		elims:         make(map[string]int),
		suppressStats: true,
	}
}

// sees reports whether two distinct cells share a row, column, or 3×3 box.
func sees(a, b cell) bool {
	if a == b {
		return false
	}
	return a.row == b.row || a.col == b.col ||
		(a.row/3 == b.row/3 && a.col/3 == b.col/3)
}

func formatCell(c cell) string {
	return fmt.Sprintf("[%d,%d]", c.row, c.col)
}

// ── Technique 8 — X-Wing ─────────────────────────────────────────────────────
// Pour chaque chiffre k : si exactement 2 lignes ont k-candidats dans exactement
// les mêmes 2 colonnes, alors k peut être éliminé de ces 2 colonnes dans toutes
// les autres lignes. Symétrique lignes↔colonnes.

func (s *logicSolver) applyXWing() bool {
	progress := false
	for k := 1; k <= sudoku.Dim; k++ {
		// row-based X-Wing
		type rowInfo struct {
			row  int
			cols []int
		}
		var rowCands []rowInfo
		for r := 0; r < sudoku.Dim; r++ {
			var cols []int
			for c := 0; c < sudoku.Dim; c++ {
				if s.cands[r][c][k] {
					cols = append(cols, c)
				}
			}
			if len(cols) == 2 {
				rowCands = append(rowCands, rowInfo{r, cols})
			}
		}
		for i := 0; i < len(rowCands); i++ {
			for j := i + 1; j < len(rowCands); j++ {
				a, b := rowCands[i], rowCands[j]
				if a.cols[0] != b.cols[0] || a.cols[1] != b.cols[1] {
					continue
				}
				c0, c1 := a.cols[0], a.cols[1]
				for r := 0; r < sudoku.Dim; r++ {
					if r == a.row || r == b.row {
						continue
					}
					for _, c := range []int{c0, c1} {
						if s.cands[r][c][k] {
							log.Printf("%s: digit %d — X-Wing on rows %d,%d cols %d,%d eliminates %d from [%d,%d]",
								techXWing, k, a.row, b.row, c0, c1, k, r, c)
							if s.eliminate(r, c, k) {
								progress = true
							}
						}
					}
				}
			}
		}

		// col-based X-Wing
		type colInfo struct {
			col  int
			rows []int
		}
		var colCands []colInfo
		for c := 0; c < sudoku.Dim; c++ {
			var rows []int
			for r := 0; r < sudoku.Dim; r++ {
				if s.cands[r][c][k] {
					rows = append(rows, r)
				}
			}
			if len(rows) == 2 {
				colCands = append(colCands, colInfo{c, rows})
			}
		}
		for i := 0; i < len(colCands); i++ {
			for j := i + 1; j < len(colCands); j++ {
				a, b := colCands[i], colCands[j]
				if a.rows[0] != b.rows[0] || a.rows[1] != b.rows[1] {
					continue
				}
				r0, r1 := a.rows[0], a.rows[1]
				for c := 0; c < sudoku.Dim; c++ {
					if c == a.col || c == b.col {
						continue
					}
					for _, r := range []int{r0, r1} {
						if s.cands[r][c][k] {
							log.Printf("%s: digit %d — X-Wing on cols %d,%d rows %d,%d eliminates %d from [%d,%d]",
								techXWing, k, a.col, b.col, r0, r1, k, r, c)
							if s.eliminate(r, c, k) {
								progress = true
							}
						}
					}
				}
			}
		}
	}
	return progress
}

// ── Technique 9 — Swordfish ───────────────────────────────────────────────────
// Généralisation de X-Wing à 3 lignes/colonnes. Pour chaque chiffre k : si
// 3 lignes ont chacune 2 ou 3 k-candidats et que l'union de leurs colonnes
// forme exactement 3 colonnes, alors k peut être éliminé de ces 3 colonnes
// dans toutes les autres lignes. Symétrique lignes↔colonnes.

func (s *logicSolver) applySwordfish() bool {
	progress := false
	for k := 1; k <= sudoku.Dim; k++ {
		// row-based Swordfish
		type rowInfo struct {
			row  int
			cols []int
		}
		var rowCands []rowInfo
		for r := 0; r < sudoku.Dim; r++ {
			var cols []int
			for c := 0; c < sudoku.Dim; c++ {
				if s.cands[r][c][k] {
					cols = append(cols, c)
				}
			}
			if len(cols) >= 2 && len(cols) <= 3 {
				rowCands = append(rowCands, rowInfo{r, cols})
			}
		}
		for _, combo := range combinations(len(rowCands), 3) {
			a, b, c := rowCands[combo[0]], rowCands[combo[1]], rowCands[combo[2]]
			colSet := map[int]bool{}
			for _, col := range a.cols {
				colSet[col] = true
			}
			for _, col := range b.cols {
				colSet[col] = true
			}
			for _, col := range c.cols {
				colSet[col] = true
			}
			if len(colSet) != 3 {
				continue
			}
			rows := map[int]bool{a.row: true, b.row: true, c.row: true}
			for r := 0; r < sudoku.Dim; r++ {
				if rows[r] {
					continue
				}
				for col := range colSet {
					if s.cands[r][col][k] {
						log.Printf("%s: digit %d — Swordfish on rows %d,%d,%d cols %v eliminates %d from [%d,%d]",
							techSwordfish, k, a.row, b.row, c.row, sortedInts(colSet), k, r, col)
						if s.eliminate(r, col, k) {
							progress = true
						}
					}
				}
			}
		}

		// col-based Swordfish
		type colInfo struct {
			col  int
			rows []int
		}
		var colCands []colInfo
		for c := 0; c < sudoku.Dim; c++ {
			var rows []int
			for r := 0; r < sudoku.Dim; r++ {
				if s.cands[r][c][k] {
					rows = append(rows, r)
				}
			}
			if len(rows) >= 2 && len(rows) <= 3 {
				colCands = append(colCands, colInfo{c, rows})
			}
		}
		for _, combo := range combinations(len(colCands), 3) {
			a, b, c := colCands[combo[0]], colCands[combo[1]], colCands[combo[2]]
			rowSet := map[int]bool{}
			for _, row := range a.rows {
				rowSet[row] = true
			}
			for _, row := range b.rows {
				rowSet[row] = true
			}
			for _, row := range c.rows {
				rowSet[row] = true
			}
			if len(rowSet) != 3 {
				continue
			}
			cols := map[int]bool{a.col: true, b.col: true, c.col: true}
			for c2 := 0; c2 < sudoku.Dim; c2++ {
				if cols[c2] {
					continue
				}
				for row := range rowSet {
					if s.cands[row][c2][k] {
						log.Printf("%s: digit %d — Swordfish on cols %d,%d,%d rows %v eliminates %d from [%d,%d]",
							techSwordfish, k, a.col, b.col, c.col, sortedInts(rowSet), k, row, c2)
						if s.eliminate(row, c2, k) {
							progress = true
						}
					}
				}
			}
		}
	}
	return progress
}

// ── Technique 10 — Forcing Chains (Simple Coloring) ──────────────────────────
// Pour chaque chiffre k : construire un graphe de paires conjuguées (unités où
// k n'a que 2 candidats). Bipartir chaque composante connexe (couleur 0/1).
// Règle 1 : si deux cellules de même couleur se voient → éliminer k de toutes
// les cellules de cette couleur.
// Règle 2 : si une cellule externe voit des cellules des deux couleurs → éliminer
// k de cette cellule externe.

func (s *logicSolver) applyForcingChains() bool {
	progress := false
	for k := 1; k <= sudoku.Dim; k++ {
		// Build conjugate-pair adjacency (cells in same unit with exactly 2 k-candidates).
		adj := map[cell]map[cell]bool{}
		addEdge := func(a, b cell) {
			if adj[a] == nil {
				adj[a] = map[cell]bool{}
			}
			if adj[b] == nil {
				adj[b] = map[cell]bool{}
			}
			adj[a][b] = true
			adj[b][a] = true
		}
		// rows
		for r := 0; r < sudoku.Dim; r++ {
			var cells []cell
			for c := 0; c < sudoku.Dim; c++ {
				if s.cands[r][c][k] {
					cells = append(cells, cell{r, c})
				}
			}
			if len(cells) == 2 {
				addEdge(cells[0], cells[1])
			}
		}
		// cols
		for c := 0; c < sudoku.Dim; c++ {
			var cells []cell
			for r := 0; r < sudoku.Dim; r++ {
				if s.cands[r][c][k] {
					cells = append(cells, cell{r, c})
				}
			}
			if len(cells) == 2 {
				addEdge(cells[0], cells[1])
			}
		}
		// boxes
		for br := 0; br < 3; br++ {
			for bc := 0; bc < 3; bc++ {
				var cells []cell
				for r := br * 3; r < br*3+3; r++ {
					for c := bc * 3; c < bc*3+3; c++ {
						if s.cands[r][c][k] {
							cells = append(cells, cell{r, c})
						}
					}
				}
				if len(cells) == 2 {
					addEdge(cells[0], cells[1])
				}
			}
		}

		// BFS 2-coloring of each connected component.
		color := map[cell]int{}
		for start := range adj {
			if _, visited := color[start]; visited {
				continue
			}
			// BFS
			queue := []cell{start}
			color[start] = 0
			component := map[cell]bool{start: true}
			for len(queue) > 0 {
				cur := queue[0]
				queue = queue[1:]
				for nb := range adj[cur] {
					if _, vis := color[nb]; !vis {
						color[nb] = 1 - color[cur]
						component[nb] = true
						queue = append(queue, nb)
					}
				}
			}

			// Rule 1: two same-color cells see each other → eliminate that color.
			sameColorConflict := [2]bool{}
		outer:
			for ca := range component {
				for cb := range component {
					if ca == cb {
						continue
					}
					if color[ca] == color[cb] && sees(ca, cb) {
						sameColorConflict[color[ca]] = true
						if sameColorConflict[0] && sameColorConflict[1] {
							break outer
						}
					}
				}
			}
			for c := range component {
				col := color[c]
				if sameColorConflict[col] {
					log.Printf("%s: digit %d — coloring conflict: color %d at %s → eliminate",
						techForcingChains, k, col, formatCell(c))
					if s.eliminate(c.row, c.col, k) {
						progress = true
					}
				}
			}

			// Rule 2: external cell sees both colors → eliminate k from it.
			for r := 0; r < sudoku.Dim; r++ {
				for c := 0; c < sudoku.Dim; c++ {
					if !s.cands[r][c][k] {
						continue
					}
					ext := cell{r, c}
					if component[ext] {
						continue
					}
					seesColor := [2]bool{}
					for comp := range component {
						if sees(ext, comp) {
							seesColor[color[comp]] = true
						}
					}
					if seesColor[0] && seesColor[1] {
						log.Printf("%s: digit %d — %s sees both colors → eliminate",
							techForcingChains, k, formatCell(ext))
						if s.eliminate(r, c, k) {
							progress = true
						}
					}
				}
			}
		}
	}
	return progress
}
