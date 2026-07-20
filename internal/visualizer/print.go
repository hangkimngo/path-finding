package visualizer

import (
	"fmt"
	"pathfinder/internal/parser"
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
		fmt.Printf("%s%3d%s", Gray, x, Reset)
	}
	fmt.Println()
}

func (v *Visualizer) PrintRow(y int, canvas [][]rune) {
	fmt.Printf("%3d", y)
	for x := 1; x <= v.MaxX; x++ {
		switch cell := canvas[y][x]; {
		case cell >= 'a' && cell <= 'z':
			fmt.Printf("%s%3c%s", Green, cell, Reset)
		default:
			fmt.Printf("%3c", cell)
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
				fmt.Printf("%3s", "")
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
