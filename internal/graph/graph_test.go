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

func TestFindPaths_SingleTrainTakesShortestPath(t *testing.T) {
	// a-b-d is 2 edges, a-c-e-d is 3 edges; one train should take the
	// shorter route.
	n := newNetwork(
		[]string{"a", "b", "c", "d", "e"},
		[][2]string{{"a", "b"}, {"b", "d"}, {"a", "c"}, {"c", "e"}, {"e", "d"}},
	)
	paths, err := FindPaths(n, "a", "d", 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(paths) != 1 {
		t.Fatalf("expected exactly one path, got %d", len(paths))
	}
	if got := len(paths[0]) - 1; got != 2 {
		t.Fatalf("expected a 2-edge path, got %d edges: %v", got, paths[0])
	}
}

func TestFindPaths_InteriorVertexDisjoint(t *testing.T) {
	// Diamond-of-diamonds network with two edge-disjoint but
	// vertex-sharing-tempting routes if chosen greedily.
	n := newNetwork(
		[]string{"start", "a", "b", "c", "d", "end"},
		[][2]string{
			{"start", "a"}, {"a", "end"},
			{"start", "b"}, {"b", "c"}, {"c", "d"}, {"d", "end"},
		},
	)
	paths, err := FindPaths(n, "start", "end", 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	seen := make(map[string]int)
	for _, path := range paths {
		for _, station := range path[1 : len(path)-1] {
			seen[station]++
			if seen[station] > 1 {
				t.Fatalf("station %q used by more than one path: %v", station, paths)
			}
		}
	}
}

func TestFindPaths_JungleMapUsesThreeDisjointRoutes(t *testing.T) {
	// Reproduces the jungle.map topology, where greedy shortest-path-first
	// blocking picks jungle-farms-mountain-treetop-desert (4 edges) first,
	// leaving only two usable routes and forcing 9 turns for 10 trains.
	// The optimal route set is three vertex-disjoint 5-edge routes,
	// yielding 8 turns instead.
	n := newNetwork(
		[]string{
			"jungle", "green_belt", "village", "mountain", "treetop",
			"grasslands", "suburbs", "clouds", "wetlands", "farms",
			"downtown", "metropolis", "industrial", "desert",
		},
		[][2]string{
			{"jungle", "grasslands"}, {"mountain", "treetop"},
			{"clouds", "wetlands"}, {"downtown", "metropolis"},
			{"green_belt", "village"}, {"suburbs", "clouds"},
			{"industrial", "desert"}, {"jungle", "farms"},
			{"village", "mountain"}, {"wetlands", "desert"},
			{"grasslands", "suburbs"}, {"jungle", "green_belt"},
			{"farms", "downtown"}, {"treetop", "desert"},
			{"metropolis", "industrial"}, {"mountain", "wetlands"},
			{"farms", "mountain"},
		},
	)

	paths, err := FindPaths(n, "jungle", "desert", 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(paths) != 3 {
		t.Fatalf("expected 3 routes, got %d: %v", len(paths), paths)
	}
	for _, path := range paths {
		if got := len(path) - 1; got != 5 {
			t.Fatalf("expected every route to have 5 edges, got %d: %v", got, path)
		}
	}
	if turns := turnsFor([]int{5, 5, 5}, 10); turns != 8 {
		t.Fatalf("expected 8 turns for three 5-edge routes and 10 trains, got %d", turns)
	}
}

func TestTurnsFor(t *testing.T) {
	cases := []struct {
		name    string
		lengths []int
		trains  int
		want    int
	}{
		{"readme example: two 2-edge routes, 4 trains", []int{2, 2}, 4, 3},
		{"three 5-edge routes, 10 trains", []int{5, 5, 5}, 10, 8},
		{"one 4-edge and one 5-edge route, 10 trains", []int{4, 5}, 10, 9},
		{"single route, single train", []int{3}, 1, 3},
		{"single route, many trains", []int{3}, 5, 7},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := turnsFor(tc.lengths, tc.trains); got != tc.want {
				t.Fatalf("turnsFor(%v, %d) = %d, want %d", tc.lengths, tc.trains, got, tc.want)
			}
		})
	}
}
