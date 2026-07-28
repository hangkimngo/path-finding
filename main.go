package main

import (
	"flag"
	"fmt"
	"os"
	"pathfinder/internal/cli"
	"pathfinder/internal/graph"
	"pathfinder/internal/parser"
	"pathfinder/internal/scheduler"
	"pathfinder/internal/visualizer"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run() error {
	flag.Parse()
	userInput := flag.Args()

	if len(userInput) == 0 {
		return fmt.Errorf("no arguments provided")
	}

	args, err := cli.Parse(userInput)
	if err != nil {
		return err
	}
	network, err := parser.ParseFile(args.MapPath)
	if err != nil {
		return err
	}
	paths, err := graph.FindPaths(network, args.Start, args.End, args.Trains)
	if err != nil {
		return err
	}
	// fmt.Println(paths)
	moves := scheduler.Schedule(paths, args.Trains)

	visualizer.Visualize(network, args.Start, args.Trains, moves)
	fmt.Println()
	for _, move := range moves {
		for _, train := range move {
			fmt.Printf("T%d-%s ", train.TrainID, train.Station)
		}
		fmt.Println()

	}

	return nil
}
