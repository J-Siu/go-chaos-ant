// A text base version of chaos ant in https://www.youtube.com/watch?v=NHmAdSMNJd8.
package main

import (
	"flag"
	"fmt"

	"github.com/J-Siu/go-chaos-ant/world"
)

const (
	defaultStep = 10000
)

var (
	board = make(world.TypeBoard)
	ant   = new(world.TypeAnt).New(board, world.North())
)

func main() {
	var (
		steps   = flag.Int("s", defaultStep, "steps")
		verbose = flag.Bool("v", false, "verbose")
	)
	flag.Parse()
	printHeader()
	for s := range *steps {
		if *verbose {
			printStep(s)
		}
		ant.Move()
	}
	printStep(*steps)
}

func printHeader() {
	fmt.Println("Step,X,Y,Direction,Color,Distance")
}
func printStep(s int) {
	fmt.Printf("%d,%s\n", s, ant)
}
