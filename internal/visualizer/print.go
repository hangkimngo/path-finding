package visualizer

import (
	"fmt"
	"pathfinder/internal/scheduler"
)

func (v *Visualizer) PrintCanvas(canvas [][]rune, occupancy map[string][]int) {
	// X coordinate
	v.PrintHeader()
	//Draw each row
	for y := 1; y <= v.MaxY; y++ {
		//Draw background row and station symbol at its cordinate
		v.PrintRow(y, canvas)
		//Draw station name trains below stations on  this row
		v.PrintStationInfo(y, occupancy)
	}
}

func (v *Visualizer) PrintHeader() {
	fmt.Printf("%3d", 0)
	for x := 1; x <= v.MaxX; x++ {
		fmt.Printf("%s%3d%s", Gray, x, Reset)
	}
	fmt.Println()
}

func (v *Visualizer) PrintRow(y int, canvas [][]rune) {
	fmt.Printf("%3d", y)
	for x := 1; x <= v.MaxX; x++ {
		switch cell := canvas[y][x]; {
		case cell >= 'A' && cell <= 'Z':
			fmt.Printf("%s%3c%s", Green, cell, Reset)
		default:
			fmt.Printf("%3c", cell)
		}
	}
	fmt.Println()
}

func (v *Visualizer) PrintStationInfo(y int, occupancy map[string][]int) {
	stations, ok := v.StationsByRow[y]
	if !ok {
		return
	}

	//Station names
	fmt.Printf("%3s", "")
	currentX := 1

	for _, s := range stations {
		for currentX < s.X {
			fmt.Printf("%3s", "")
			currentX++
		}

		fmt.Printf("%s%s%s", Gray, s.Name, Reset)
		currentX = s.X + 1
	}

	fmt.Println()

	// Trains
	hasTrain := false
	for _, s := range stations {
		if len(occupancy[s.Name]) > 0 {
			hasTrain = true
			break
		}
	}

	if !hasTrain {
		return
	}

	fmt.Printf("%3s", "")
	currentX = 1

	for _, s := range stations {
		for currentX < s.X {
			fmt.Printf("%3s", "")
			currentX++
		}

		for _, id := range occupancy[s.Name] {
			fmt.Printf("%sT%d %s", Red, id, Reset)
		}

		currentX = s.X + 1
	}

	fmt.Println()
}
func (v *Visualizer) PrintTurn(turn, total int, moves []scheduler.Move) {
	fmt.Printf("%s==================================================%s\n", Blue, Reset)
	fmt.Printf("%s               TRAIN SIMULATION%s\n", Blue, Reset)
	fmt.Printf("%s==================================================%s\n\n", Blue, Reset)

	fmt.Printf("%sTurn %d/%d%s\n\n", Yellow, turn, total, Reset)

	// Build a lookup of trains that move this turn
	moveMap := make(map[int]string)
	for _, move := range moves {
		moveMap[move.TrainID] = move.Station
	}

	// Print every train
	for trainID := 1; trainID <= len(v.TrainPositions); trainID++ {
		current := v.TrainPositions[trainID]

		if destination, ok := moveMap[trainID]; ok {
			fmt.Printf("%sT%-2d%s : %-12s -----> %s\n",
				Red,
				trainID,
				Reset,
				current,
				destination,
			)
		}
	}

	fmt.Println("\n--------------------------------------------------")
	fmt.Println()
}

func (v *Visualizer) PrintSummary(turns int, trains int, stations int) {
	fmt.Printf("%s==================================================%s\n", Blue, Reset)
	fmt.Printf("%s              Simulation completed!%s\n", Blue, Reset)
	fmt.Printf("%s==================================================%s\n\n", Blue, Reset)
	fmt.Printf("Turns   : %d\n", turns)
	fmt.Printf("Trains  : %d\n", trains)
	fmt.Printf("Stations: %d\n", stations)
}
