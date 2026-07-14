package main

import (
	"flag"
	"log"
	"sync"
	"time"

	"github.com/jtbonhomme/sugoku/internal/game"
	"github.com/jtbonhomme/sugoku/internal/solver"
	"github.com/jtbonhomme/sugoku/internal/sudoku"
)

func main() {
	var err error
	var filename string
	var speed int
	var noCandidates bool
	var headless bool
	var limit int

	flag.StringVar(&filename, "f", "_examples/unique-solution.json", "initial grid (default is _examples/unique-solution.json)")
	flag.IntVar(&speed, "s", 1, "speed in ms per step (default is 1)")
	flag.BoolVar(&noCandidates, "n", false, "do not display candidates (default is false)")
	flag.BoolVar(&headless, "headless", false, "skip graphical window, run in CLI mode (default is false)")
	flag.IntVar(&limit, "limit", 12, "maximum technique level to use, 1-12 (default is 12)")
	flag.Parse()

	grid := sudoku.NewFromFile(filename)

	if headless {
		start := time.Now()
		log.Println("start logic sudoku solver (headless)")
		solved := solver.SolveWithLogic(grid, speed, true, limit)
		log.Printf("logic solver finished in %s", time.Since(start))
		log.Printf("\n%s\n", grid.ValuesToString())
		log.Printf("is grid correct: %v", grid.IsComplete())
		if !solved {
			log.Println("puzzle could not be fully solved by logic alone")
		}
		return
	}

	var wg sync.WaitGroup

	g := game.New(grid, &wg)

	go func() {
		wg.Wait()
		start := time.Now()
		log.Println("start logic sudoku solver")
		solved := solver.SolveWithLogic(grid, speed, noCandidates, limit)
		log.Printf("logic solver finished in %s", time.Since(start))
		if solved {
			log.Println("puzzle solved! press ESC to quit")
		} else {
			log.Println("puzzle could not be fully solved by logic alone, press ESC to quit")
		}
	}()

	log.Println("Start game")
	err = g.Run()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Exit")
}
