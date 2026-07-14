package main

import (
	"flag"
	"log"
	"time"

	"github.com/jtbonhomme/sugoku/internal/solver"
	"github.com/jtbonhomme/sugoku/internal/sudoku"
)

func main() {
	var speed int
	var filename string
	var useLogic bool
	var limit int

	flag.StringVar(&filename, "f", "_examples/empty.json", "initial grid (default is _examples/empty.json)")
	flag.IntVar(&speed, "s", 0, "speed in ms per step (default is 0)")
	flag.BoolVar(&useLogic, "logic", false, "use logic solver instead of backtracking (default is false)")
	flag.IntVar(&limit, "limit", 12, "maximum technique level for logic solver, 1-12 (default is 12)")
	flag.Parse()

	grid := sudoku.NewFromFile(filename)

	start := time.Now()
	var solved bool

	if useLogic {
		log.Println("start logic sudoku solver (headless)")
		solved = solver.SolveWithLogic(grid, speed, true, limit)
	} else {
		log.Println("start backtracking sudoku solver (headless)")
		solver.SolveWithBacktracking(0, grid, speed, true)
		solved = grid.IsComplete()
	}

	log.Printf("solver finished in %s", time.Since(start))
	log.Printf("\n%s\n", grid.ValuesToString())
	log.Printf("is grid correct: %v", grid.IsComplete())
	if !solved {
		log.Println("puzzle could not be fully solved")
	}
	log.Println("Exit")
}
