package solver

import (
	"log"
	"time"

	"github.com/jtbonhomme/sugoku/internal/sudoku"
)

// SolveWithLogic tente de résoudre la grille par déduction logique pure.
// Retourne true si la grille est complètement résolue, false si bloquée.
func SolveWithLogic(grid *sudoku.Grid, speed int, noCandidates bool) bool {
	for {
		time.Sleep(time.Millisecond * time.Duration(speed))

		if grid.IsComplete() {
			return true
		}

		progress := false

		// Étape 1 : singles nus — cases où une seule valeur est possible
		for row := 0; row < sudoku.Dim; row++ {
			for col := 0; col < sudoku.Dim; col++ {
				if !grid.CellIsEmpty(row, col) {
					continue
				}

				var possible []byte
				for k := 1; k <= sudoku.Dim; k++ {
					if grid.MissingInRow(byte(k), row) &&
						grid.MissingInColumn(byte(k), col) &&
						grid.MissingInBlock(byte(k), row, col) {
						possible = append(possible, byte(k))
					}
				}

				if len(possible) == 0 {
					log.Printf("deadend: cell [%d,%d] has no possible value (row %d, col %d and block constraints eliminate all candidates)", row, col, row, col)
					return false
				}

				if len(possible) == 1 {
					grid.Write(row, col, possible[0])
					log.Printf("naked single [%d,%d] = %d: only value not already present in row %d, col %d and its 3x3 block", row, col, possible[0], row, col)
					progress = true
				}
			}
		}

		// Étape 2 : remplissage des candidats pour l'affichage graphique
		if !noCandidates {
			FillCandidates(grid)
		}

		// Étape 3 : singles cachés — valeur ne pouvant être placée que dans une seule case d'une unité

		// Recherche dans chaque ligne
		for row := 0; row < sudoku.Dim; row++ {
			for k := 1; k <= sudoku.Dim; k++ {
				var positions []int
				for col := 0; col < sudoku.Dim; col++ {
					if !grid.CellIsEmpty(row, col) {
						continue
					}
					if grid.MissingInRow(byte(k), row) &&
						grid.MissingInColumn(byte(k), col) &&
						grid.MissingInBlock(byte(k), row, col) {
						positions = append(positions, col)
					}
				}
				if len(positions) == 1 {
					col := positions[0]
					grid.Write(row, col, byte(k))
					log.Printf("hidden single in row %d at [%d,%d] = %d: only cell in row %d where %d can be placed", row, row, col, k, row, k)
					progress = true
				}
			}
		}

		// Recherche dans chaque colonne
		for col := 0; col < sudoku.Dim; col++ {
			for k := 1; k <= sudoku.Dim; k++ {
				var positions []int
				for row := 0; row < sudoku.Dim; row++ {
					if !grid.CellIsEmpty(row, col) {
						continue
					}
					if grid.MissingInRow(byte(k), row) &&
						grid.MissingInColumn(byte(k), col) &&
						grid.MissingInBlock(byte(k), row, col) {
						positions = append(positions, row)
					}
				}
				if len(positions) == 1 {
					row := positions[0]
					grid.Write(row, col, byte(k))
					log.Printf("hidden single in col %d at [%d,%d] = %d: only cell in col %d where %d can be placed", col, row, col, k, col, k)
					progress = true
				}
			}
		}

		// Recherche dans chaque bloc 3×3
		for blockRow := 0; blockRow < 3; blockRow++ {
			for blockCol := 0; blockCol < 3; blockCol++ {
				for k := 1; k <= sudoku.Dim; k++ {
					type pos struct{ row, col int }
					var positions []pos
					for r := blockRow * 3; r < blockRow*3+3; r++ {
						for c := blockCol * 3; c < blockCol*3+3; c++ {
							if !grid.CellIsEmpty(r, c) {
								continue
							}
							if grid.MissingInRow(byte(k), r) &&
								grid.MissingInColumn(byte(k), c) &&
								grid.MissingInBlock(byte(k), r, c) {
								positions = append(positions, pos{r, c})
							}
						}
					}
					if len(positions) == 1 {
						p := positions[0]
						grid.Write(p.row, p.col, byte(k))
						log.Printf("hidden single in block [%d,%d] at [%d,%d] = %d: only cell in that block where %d can be placed", blockRow, blockCol, p.row, p.col, k, k)
						progress = true
					}
				}
			}
		}

		if !progress {
			count := emptyCellCount(grid)
			log.Printf("deadend: no logical deduction possible with naked/hidden singles, %d cells remain empty", count)
			log.Printf("this puzzle requires advanced techniques (e.g. backtracking) to solve further")
			return false
		}
	}
}

func emptyCellCount(grid *sudoku.Grid) int {
	count := 0
	for r := 0; r < sudoku.Dim; r++ {
		for c := 0; c < sudoku.Dim; c++ {
			if grid.CellIsEmpty(r, c) {
				count++
			}
		}
	}
	return count
}
