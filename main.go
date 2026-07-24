package main

import (
	"flag"
	"fmt"
	"log"
	"pathfinder/internal/cli"
	"pathfinder/internal/graph"
	"pathfinder/internal/parser"
	"pathfinder/internal/scheduler"
<<<<<<< HEAD
	"pathfinder/internal/visualizer"
=======
>>>>>>> 68725bd (started scheduler)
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
<<<<<<< HEAD

	moves := [][]scheduler.Move{
		{
			{TrainID: 1, Station: "victoria"},
			{TrainID: 2, Station: "euston"},
		},
		{
			{TrainID: 1, Station: "st_pancras"},
			{TrainID: 2, Station: "st_pancras"},
			{TrainID: 3, Station: "victoria"},
			{TrainID: 4, Station: "euston"},
		},
		{
			{TrainID: 3, Station: "st_pancras"},
			{TrainID: 4, Station: "st_pancras"},
		},
	}
	visualizer.Visualize(network, args.Start, args.Trains, moves)
=======
	paths, err := graph.FindPaths(network, args.Start, args.End, args.Trains)
	if err != nil {
		return err
	}
	assigns := scheduler.Assigner(paths, args.Trains)

	fmt.Println(scheduler.Scheduler(paths, assigns))

>>>>>>> 68725bd (started scheduler)
	return nil
}
