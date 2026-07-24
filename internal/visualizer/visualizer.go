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
	// v.DrawConnections(canvas, network)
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
	v.Height = v.MaxY + 3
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
