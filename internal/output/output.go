package output

import (
	"fmt"
	"pathfinder/internal/scheduler"
)

func Print(moves [][]scheduler.Move) {
	for _, move := range moves {
		for _, m := range move {
<<<<<<< HEAD
			fmt.Printf("T%d-%s ", m.TrainID, m.Station)
=======
			fmt.Printf("T%d-%s ", m.Train, m.To)
>>>>>>> 3c70afe (update and create visualizer)
		}
		fmt.Println()
	}
}
