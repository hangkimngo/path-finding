package graph

import (
	"testing"

	"pathfinder/internal/parser"
)

func newNetwork(stationNames []string, edges [][2]string) *parser.Network {
	n := &parser.Network{
		Stations:  make(map[string]*parser.Station),
		Adjacency: make(map[string][]string),
	}
	for i, name := range stationNames {
		n.Stations[name] = &parser.Station{Name: name, X: i + 1, Y: 1}
	}
	for _, e := range edges {
		n.Adjacency[e[0]] = append(n.Adjacency[e[0]], e[1])
		n.Adjacency[e[1]] = append(n.Adjacency[e[1]], e[0])
	}
	return n
}

func TestFindPaths_Valid(t *testing.T) {
	n := newNetwork([]string{"a", "b", "c"}, [][2]string{{"a", "b"}, {"b", "c"}})
	paths, err := FindPaths(n, "a", "c", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(paths) == 0 {
		t.Fatalf("expected at least one path")
	}
}

func TestFindPaths_StartMissing(t *testing.T) {
	n := newNetwork([]string{"a", "b"}, [][2]string{{"a", "b"}})
	if _, err := FindPaths(n, "nowhere", "b", 1); err == nil {
		t.Fatalf("expected an error for missing start station")
	}
}

func TestFindPaths_EndMissing(t *testing.T) {
	n := newNetwork([]string{"a", "b"}, [][2]string{{"a", "b"}})
	if _, err := FindPaths(n, "a", "nowhere", 1); err == nil {
		t.Fatalf("expected an error for missing end station")
	}
}

func TestFindPaths_StartEqualsEnd(t *testing.T) {
	n := newNetwork([]string{"a", "b"}, [][2]string{{"a", "b"}})
	if _, err := FindPaths(n, "a", "a", 1); err == nil {
		t.Fatalf("expected an error when start equals end")
	}
}

func TestFindPaths_NoPathExists(t *testing.T) {
	// Two disconnected stations - no edges between them.
	n := newNetwork([]string{"a", "b"}, nil)
	if _, err := FindPaths(n, "a", "b", 1); err == nil {
		t.Fatalf("expected an error when no path exists")
	}
}
