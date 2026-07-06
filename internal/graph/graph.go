package graph

import "pathfinder/internal/parser"

func FindPaths(n *parser.Network, start, end string, maxPaths int) ([][]string, error)
