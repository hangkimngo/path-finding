package scheduler

import "sort"

type train struct {
	id   int
	path int
	pos  int
	done bool
}

type Move struct {
	trainID int
	station string
}

func Schedule(paths [][]string, trains int) [][]Move {
	trainAssignments := assigner(paths, trains)
	return scheduler(paths, trainAssignments)
}

func assigner(paths [][]string, trains int) []int {
	assigns := make([]int, trains)
	counts := make([]int, len(paths))

	for t := range trains {
		best, bestFinish := 0, (len(paths[0])-1)+counts[0]
		for i := 1; i < len(paths); i++ {
			if finish := (len(paths[i]) - 1) + counts[i]; finish < bestFinish {
				bestFinish, best = finish, i
			}
		}
		assigns[t] = best
		counts[best]++
	}
	return assigns
}

func scheduler(paths [][]string, assigns []int) [][]Move {
	byPath := make([][]*train, len(paths))
	for t, p := range assigns {
		trainref := &train{id: t + 1, path: p, pos: 0}
		byPath[p] = append(byPath[p], trainref)
	}

	occupied := make(map[string]bool)

	var turns [][]Move

	remaining := len(assigns)

	for remaining > 0 {
		var this []Move

		for p, trainsOnPath := range byPath {
			path := paths[p]
			end := len(path) - 1
			departed := false

			for _, tr := range trainsOnPath {
				if tr.done {
					continue
				}
				next := tr.pos + 1
				nextStation := path[next]

				if tr.pos == 0 && departed {
					continue
				}

				if next != end && occupied[nextStation] {
					continue
				}

				if tr.pos > 0 {
					occupied[path[tr.pos]] = false
				}
				if next != end {
					occupied[nextStation] = true
				} else {
					tr.done = true
					remaining--
				}
				if tr.pos == 0 {
					departed = true
				}
				tr.pos = next
				this = append(this, Move{tr.id, nextStation})
			}
		}
		sort.Slice(this, func(i, j int) bool {
			return this[i].trainID < this[j].trainID
		})
		turns = append(turns, this)
	}
	return turns
}
