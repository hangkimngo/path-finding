package visualizer

import "pathfinder/internal/parser"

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
		canvas[s.Y][s.X] = rune(s.Name[0])
	}
}

// func (v *Visualizer) DrawConnections(canvas [][]rune, network *parser.Network) {
// 	drawn := make(map[string]bool)
// 	for from, neighbors := range network.Adjacency {
// 		fromStation := network.Stations[from]

// 		for _, to := range neighbors {
// 			key := parser.ConnectionKey(from, to)
// 			if drawn[key] {
// 				continue
// 			}
// 			drawn[key] = true
// 			toStation := network.Stations[to]
// 			v.DrawLine(
// 				canvas,
// 				fromStation.X, fromStation.Y,
// 				toStation.X, toStation.Y,
// 			)
// 		}
// 	}
// }

// func (v *Visualizer) DrawLine(canvas [][]rune, x0, y0, x1, y1 int) {
// 	dx := abs(x1 - x0)
// 	dy := abs(y1 - y0)

// 	sx := 1
// 	if x0 > x1 {
// 		sx = -1
// 	}

// 	sy := 1
// 	if y0 > y1 {
// 		sy = -1
// 	}

// 	err := dx - dy

// 	for {
// 		track := '*'
// 		canvas[y0][x0] = track

// 		if x0 == x1 && y0 == y1 {
// 			break
// 		}

// 		e2 := 2 * err
// 		if e2 > -dy {
// 			err -= dy
// 			x0 += sx
// 		}
// 		if e2 < dx {
// 			err += dx
// 			y0 += sy
// 		}
// 	}
// }

// func abs(x int) int {
// 	if x < 0 {
// 		return -x
// 	}
// 	return x
// }
