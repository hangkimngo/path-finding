package graph

import (
	"fmt"
	"pathfinder/internal/parser"
)

func FindPaths(n *parser.Network, start, end string, maxTrains int) ([][]string, error) {
	if _, ok := n.Stations[start]; !ok {
		return nil, fmt.Errorf("start station %q does not exist", start)
	}
	if _, ok := n.Stations[end]; !ok {
		return nil, fmt.Errorf("end station %q does not exist", end)
	}
	if start == end {
		return nil, fmt.Errorf("start and end station are the same: %q", start)
	}

	var paths [][]string
	blocked := make(map[string]bool)

	for len(paths) < maxTrains {
		//path := BFS(n, start, end, blocked)
		path := BFS2(n, start, end, blocked)
		if path == nil {
			break
		}
		paths = append(paths, path)
		for _, station := range path[1 : len(path)-1] {
			blocked[station] = true
		}
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no path exists between %s and %s", start, end)
	}
	return paths, nil
}

func BFS2(n *parser.Network, start, end string, blocked map[string]bool) []string {
	if start == end {
		return []string{}
	}

	parent := map[string]string{start: ""}
	queue := []string{start}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, neighbour := range n.Adjacency[current] {
			if blocked[neighbour] {
				continue
			}
			if _, seen := parent[neighbour]; seen {
				continue
			}
			parent[neighbour] = current
			if neighbour == end {
				path := []string{end}
				for curr := end; curr != start; {
					curr = parent[curr]
					path = append(path, curr)
				}
				return path
			}

			queue = append(queue, neighbour)
		}
	}
	return nil
}

func BFS(n *parser.Network, start, end string, blocked map[string]bool) []string {
	if start == end {
		return []string{}
	}
	parent := map[string]string{start: ""}
	queue := []string{start}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, neighbour := range n.Adjacency[current] {
			if blocked[neighbour] {
				continue
			}
			if _, seen := parent[neighbour]; seen {
				continue
			}

			parent[neighbour] = current
			if neighbour == end {
				return reconstruct(parent, start, end)
			}
			queue = append(queue, neighbour)
		}
	}
	return nil

}

func reconstruct(parent map[string]string, start, end string) []string {
	path := []string{end}
	for current := end; current != start; {
		current = parent[current]
		path = append(path, current)
	}

	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}
