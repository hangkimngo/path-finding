package main

import (
	"flag"
	"fmt"
	"log"
	"pathfinder/internal/cli"
	"pathfinder/internal/graph"
	"pathfinder/internal/parser"
	"pathfinder/internal/scheduler"
	"pathfinder/internal/visualizer"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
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
	fmt.Println(paths)
	moves := scheduler.Schedule(paths, args.Trains)
	fmt.Println(moves)
	visualizer.Visualize(network, args.Start, args.Trains, moves)
	return nil
}
