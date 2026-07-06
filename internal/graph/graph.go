package graph

import "pathfinder/internal/parser"

func FindPaths(n *parser.Network, start, end string, maxPaths int) ([][]string, error) {
	var paths [][]string
	blocked := make(map[string]bool)

	for len(paths) < maxPaths {
		path := BFS(path, start, end)
	}

	return paths, nil
}
