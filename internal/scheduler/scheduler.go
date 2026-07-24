package scheduler

import "sort"

type train struct {
	id   int
	path int
	pos  int
}

type Move struct {
	TrainID int
	Station string
}

func Schedule(paths [][]string, trains int) [][]Move {
	trainToPath := assigner(paths, trains)
	return scheduler(paths, trainToPath)
}

func assigner(paths [][]string, trains int) []int {
	trainToPath := make([]int, trains)
	trainsPerPath := make([]int, len(paths))

	for trainIndex := range trains {
		bestPath, bestFinishTime := 0, (len(paths[0])-1)+trainsPerPath[0]
		for pathIndex := 1; pathIndex < len(paths); pathIndex++ {
			if finish := (len(paths[pathIndex]) - 1) + trainsPerPath[pathIndex]; finish < bestFinishTime {
				bestFinishTime, bestPath = finish, pathIndex
			}
		}
		trainToPath[trainIndex] = bestPath
		trainsPerPath[bestPath]++
	}
	return trainToPath
}

// canMove reports whether the train may advance one station this turn.
func (tr *train) canMove(path []string, occupied map[string]bool, departed bool) bool {
	end := len(path) - 1
	if tr.pos == end {
		return false
	}
	if tr.pos == 0 && departed {
		return false
	}
	next := tr.pos + 1
	if next != end && occupied[path[next]] {
		return false
	}
	return true
}

// moveTrain advances the train one station, updates station occupancy, and
// returns the resulting Move plus whether the train just arrived at the end.
func (tr *train) moveTrain(path []string, occupied map[string]bool) (Move, bool) {
	end := len(path) - 1
	next := tr.pos + 1
	if tr.pos > 0 {
		occupied[path[tr.pos]] = false
	}
	arrived := next == end
	if !arrived {
		occupied[path[next]] = true
	}
	tr.pos = next
	return Move{tr.id, path[next]}, arrived
}

func scheduler(paths [][]string, trainToPath []int) [][]Move {
	byPath := make([][]*train, len(paths))
	for t, p := range trainToPath {
		trainref := &train{id: t + 1, path: p, pos: 0}
		byPath[p] = append(byPath[p], trainref)
	}

	occupied := make(map[string]bool)

	var turns [][]Move

	remainingTrains := len(trainToPath)

	for remainingTrains > 0 {
		var turnMoves []Move

		for p, trainsOnPath := range byPath {
			path := paths[p]
			departed := false

			for _, tr := range trainsOnPath {
				if !tr.canMove(path, occupied, departed) {
					continue
				}
				if tr.pos == 0 {
					departed = true
				}
				move, arrived := tr.moveTrain(path, occupied)
				if arrived {
					remainingTrains--
				}
				turnMoves = append(turnMoves, move)
			}
		}
		sort.Slice(turnMoves, func(i, j int) bool {
			return turnMoves[i].TrainID < turnMoves[j].TrainID
		})
		turns = append(turns, turnMoves)
	}
	return turns
}
