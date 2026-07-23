package visualizer

import (
	"fmt"
	"pathfinder/internal/parser"
	"pathfinder/internal/scheduler"
)

func (v *Visualizer) PrintCanvas(canvas [][]rune, occupancy map[string][]int) {
	// X coordinate
	v.PrintHeader()
	//Draw each row
	for y := 1; y <= v.MaxY; y++ {
		//Draw background row
		v.PrintRow(y, canvas)
		//Draw trains below stations on  this row
		v.PrintOccupancyRow(y, v.StationsByRow, occupancy)
	}
}

func (v *Visualizer) PrintHeader() {
	fmt.Printf("%3d", 0)
	for x := 1; x <= v.MaxX; x++ {
		fmt.Printf("%s%2d%s", Gray, x, Reset)
	}
	fmt.Println()
}

func (v *Visualizer) PrintRow(y int, canvas [][]rune) {
	fmt.Printf("%3d", y)
	for x := 1; x <= v.MaxX; x++ {
		switch cell := canvas[y][x]; {
		case cell >= 'a' && cell <= 'z':
			fmt.Printf("%s%2c%s", Green, cell, Reset)
		default:
			fmt.Printf("%2c", cell)
		}
	}
	fmt.Println()
}

func (v *Visualizer) PrintOccupancyRow(y int, stationsByRow map[int][]*parser.Station, occupancy map[string][]int) {
	if stations, ok := stationsByRow[y]; ok {
		fmt.Printf("%3s", "")
		currentX := 1

		for _, s := range stations {
			//Move to station column
			for currentX < s.X {
				fmt.Printf("%2s", "")
				currentX++
			}
			//Print trains
			if trains, ok := occupancy[s.Name]; ok {
				for _, id := range trains {
					fmt.Printf("%s[%d]%s", Red, id, Reset)
				}
			}
			currentX = s.X + 1
		}
		fmt.Println()
	}
}

func (v *Visualizer) PrintTurn(turn, total int, moves []scheduler.Move) {
	fmt.Printf("%s==================================================%s\n", Blue, Reset)
	fmt.Printf("%s               TRAIN SIMULATION%s\n", Blue, Reset)
	fmt.Printf("%s==================================================%s\n\n", Blue, Reset)

	fmt.Printf("%sTurn %d/%d%s\n\n", Yellow, turn, total, Reset)

	// Build a lookup of trains that move this turn.
	moveMap := make(map[int]string)
	for _, move := range moves {
		moveMap[move.TrainID] = move.Station
	}

	// Print every train.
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
