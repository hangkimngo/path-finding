package main

import (
	"flag"
	"fmt"
	"log"
	"pathfinder/internal/cli"
	"pathfinder/internal/parser"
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

	fmt.Println(network)

	return nil
}
