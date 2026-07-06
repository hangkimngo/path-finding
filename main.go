package main

import (
	"fmt"
	"log"
)

func main() {
	fmt.Println("its pathfinder")
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error
