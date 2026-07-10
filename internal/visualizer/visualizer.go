package visualizer

import (
	"fmt"
	"pathfinder/internal/parser"
	"pathfinder/internal/scheduler"
)

type Visualizer struct {
	Width, Height, MaxX, MaxY int
}

func Visualize(network *parser.Network, moves [][]scheduler.Move) {
	v := &Visualizer{}

	v.Init(network)
	canvas := v.NewCanvas()
	v.DrawStations(canvas, network)
	v.PrintCanvas(canvas)
}

func (v *Visualizer) Init(network *parser.Network) {
	for _, station := range network.Stations {
		if station.X > v.MaxX {
			v.MaxX = station.X
		}
		if station.Y > v.MaxY {
			v.MaxY = station.Y
		}
	}

	v.Width = v.MaxX + 1
	v.Height = v.MaxY + 1
}

func (v *Visualizer) NewCanvas() [][]rune {
	canvas := make([][]rune, v.Height)
	for y := range canvas {
		canvas[y] = make([]rune, v.Width)
		for x := range canvas[y] {
			canvas[y][x] = '.'
		}
	}
	return canvas
}

func (v *Visualizer) DrawStations(canvas [][]rune, network *parser.Network) {
	for _, s := range network.Stations {
		canvas[s.Y][s.X] = rune(s.Name[0])
	}
}

func (v *Visualizer) PrintCanvas(canvas [][]rune) {
	fmt.Printf("%3d", 0)
	for x := 1; x <= v.MaxX; x++ {
		fmt.Printf("%3d", x)
	}
	fmt.Println()
	for y := 1; y <= v.MaxY; y++ {
		fmt.Printf("%3d", y)
		for x := 1; x <= v.MaxX; x++ {
			fmt.Printf("%3c", canvas[y][x])
		}
		fmt.Println()
	}
}
