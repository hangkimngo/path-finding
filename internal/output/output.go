package output

import (
	"fmt"
	"pathfinder/internal/scheduler"
)

func Print(moves [][]scheduler.Move) {
	for _, move := range moves {
		for _, m := range move {
			fmt.Printf("T%d-%s ", m.TrainID, m.Station)
		}
		fmt.Println()
	}
}
