package visualizer

import (
	"pathfinder/internal/parser"
	"unicode"
)

func (v *Visualizer) NewCanvas() [][]rune {
	canvas := make([][]rune, v.Height)
	for y := range canvas {
		canvas[y] = make([]rune, v.Width)
		for x := range canvas[y] {
			canvas[y][x] = ' '
		}
	}
	return canvas
}

func (v *Visualizer) DrawStations(canvas [][]rune, network *parser.Network) {
	for _, s := range network.Stations {
		canvas[s.Y][s.X] = unicode.ToUpper(rune(s.Name[0]))
	}
}

