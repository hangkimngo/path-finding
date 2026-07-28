package visualizer

import (
	"fmt"
	"pathfinder/internal/scheduler"
	"unicode"
)

func (v *Visualizer) PrintCanvas(canvas [][]rune, occupancy map[string][]int) {
	// X coordinate
	v.PrintHeader()
	//Draw each row
	for y := 0; y <= v.MaxY; y++ {
		//Draw background row and station symbol at its cordinate
		v.PrintRow(y, canvas)
		//Draw station name trains below stations on  this row
		v.PrintStationInfo(y, occupancy)
	}
}

func (v *Visualizer) PrintHeader() {
	fmt.Printf("%3s", "")
	for x := 0; x <= v.MaxX; x++ {
		fmt.Printf("%3d", x)
	}
	fmt.Println()
}

func (v *Visualizer) PrintRow(y int, canvas [][]rune) {
	fmt.Printf("%3d", y)

	for x := 0; x <= v.MaxX; x++ {
		cell := canvas[y][x]
		if unicode.IsUpper(cell) {
			fmt.Printf("%s%3c%s", Green, cell, Reset)
		} else {
			fmt.Printf("%3c", cell)
		}
	}
	if stations, ok := v.StationsByRow[y]; ok {
		for _, s := range stations {
			fmt.Printf("   %s%c = %s%s",
				Gray,
				unicode.ToUpper(rune(s.Name[0])),
				s.Name,
				Reset,
			)
		}
	}
	fmt.Println()
}

func (v *Visualizer) PrintStationInfo(y int, occupancy map[string][]int) {
	stations, ok := v.StationsByRow[y]
	if !ok {
		return
	}

	const trainsPerLine = 3

	// Skip rows that have no trains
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

	// Find the maximum number of train lines needed on this row
	maxLines := 0
	for _, s := range stations {
		lines := (len(occupancy[s.Name]) + trainsPerLine - 1) / trainsPerLine
		if lines > maxLines {
			maxLines = lines
		}
	}

	// Print train lines
	for line := 0; line < maxLines; line++ {
		fmt.Printf("%3s", "")

		currentCol := 1

		for _, s := range stations {
			// Move the cursor to the station column.
			targetCol := (s.X-1)*3 + 1
			for currentCol < targetCol {
				fmt.Print(" ")
				currentCol++
			}

			// Print up to trainsPerLine trains for this line.
			start := line * trainsPerLine
			end := start + trainsPerLine
			trains := occupancy[s.Name]

			if start < len(trains) {
				if end > len(trains) {
					end = len(trains)
				}

				for _, id := range trains[start:end] {
					text := fmt.Sprintf("T%d ", id)
					fmt.Printf("%s%s%s", Red, text, Reset)
					currentCol += len(text)
				}
			}
		}

		fmt.Println()
	}

}

func (v *Visualizer) PrintTurn(turn, total int, moves []scheduler.Move) {
	fmt.Println()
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
			fmt.Printf("%sT%-2d%s : %-12s -----> %s%s%s\n",
				Red,
				trainID,
				Reset,
				current,
				Green,
				destination,
				Reset,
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
