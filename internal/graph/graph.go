package graph

import "pathfinder/internal/parser"

func FindPaths(n *parser.Network, start, end string, maxPaths int) ([][]string, error) {
	var paths [][]string
	blocked := make(map[string]bool)

	for len(paths) < maxPaths {
		path := BFS(n, start, end, blocked)
		if path == nil {
			break
		}
		paths = append(paths, path)
		for _, station := range path[1 : len(path)-1] {
			blocked[station] = true
		}
	}

	return paths, nil
}

func BFS(n *parser.Network, start, end string, blocked map[string]bool) []string {
	if start == end {
		return []string{}
	}

}
