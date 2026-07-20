package visualizer

import (
	"fmt"
	"pathfinder/internal/parser"
	"pathfinder/internal/scheduler"
	"sort"
	"time"
)

type Visualizer struct {
	Width, Height, MaxX, MaxY int
	// TrainPositions maps a train ID to its current station.
	TrainPositions map[int]string
	// StationsByRow groups stations by Y coordinate for printing occupancy.
	StationsByRow map[int][]*parser.Station
}

func Visualize(network *parser.Network, start string, trainCount int, moves [][]scheduler.Move) {
	v := NewVisualizer(network)

	canvas := v.NewCanvas()
	v.DrawStations(canvas, network)

	v.InitTrainPositions(start, trainCount)

	v.PrintCanvas(canvas, v.GetOccupancy())
	time.Sleep(time.Second)

	for i, turn := range moves {
		ClearScreen()
		v.PrintTurn(i+1, len(moves), turn)
		v.UpdateTrainPositions(turn)
		v.PrintCanvas(canvas, v.GetOccupancy())
		time.Sleep(1500 * time.Millisecond)
	}

	v.PrintSummary(len(moves), trainCount, len(network.Stations))
}

func (v *Visualizer) Init(network *parser.Network) {
	for _, station := range network.Stations {
		v.StationsByRow[station.Y] = append(v.StationsByRow[station.Y], station)
		if station.X > v.MaxX {
			v.MaxX = station.X
		}
		if station.Y > v.MaxY {
			v.MaxY = station.Y
		}
	}

	for y := range v.StationsByRow {
		sort.Slice(v.StationsByRow[y], func(i, j int) bool {
			return v.StationsByRow[y][i].X < v.StationsByRow[y][j].X
		})
	}

	v.Width = v.MaxX + 1
	v.Height = v.MaxY + 2
}

func ClearScreen() {
	fmt.Print("\033[H\033[2J")
}

func NewVisualizer(network *parser.Network) *Visualizer {
	v := &Visualizer{
		TrainPositions: make(map[int]string),
		StationsByRow:  make(map[int][]*parser.Station),
	}
	v.Init(network)
	return v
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
		} else {
			fmt.Printf("%sT%-2d%s : %-12s (waiting)\n",
				Red,
				trainID,
				Reset,
				current,
			)
		}
	}

	fmt.Println("\n--------------------------------------------------")
	fmt.Println()
}

func (v *Visualizer) PrintSummary(turns, trains, stations int) {
	fmt.Printf("%s==================================================%s\n", Blue, Reset)
	fmt.Printf("%s              Simulation completed!%s\n", Blue, Reset)
	fmt.Printf("%s==================================================%s\n\n", Blue, Reset)
	fmt.Printf("Turns   : %d\n", turns)
	fmt.Printf("Trains  : %d\n", trains)
	fmt.Printf("Stations: %d\n", stations)
}
