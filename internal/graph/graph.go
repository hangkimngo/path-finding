package graph

import (
	"fmt"
	"sort"

	"pathfinder/internal/parser"
)

const infCost = int(1) << 30

// FindPaths returns up to maxTrains station-to-station routes between start
// and end, chosen to minimise the number of turns needed to move maxTrains
// trains across them (see turnsFor).
//
// The returned routes never share an intermediate station: internally this
// is enforced by giving every non-terminal station a unit-capacity node in
// the flow network below, and scheduler.Schedule relies on that invariant to
// avoid two trains ever entering the same station in the same turn. A future
// change to route selection must preserve interior-vertex-disjointness or
// re-introduce an explicit occupancy check in the scheduler.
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

	names := stationNames(n)
	index := make(map[string]int, len(names))
	for i, name := range names {
		index[name] = i
	}

	inNode := func(station int) int { return 2 * station }
	outNode := func(station int) int { return 2*station + 1 }

	g := newMCMFGraph(2 * len(names))
	for i, name := range names {
		cap := 1
		if name == start || name == end {
			cap = maxTrains
		}
		g.addEdge(inNode(i), outNode(i), cap, 0)
	}
	for _, u := range names {
		ui := index[u]
		for _, v := range n.Adjacency[u] {
			vi := index[v]
			g.addEdge(outNode(ui), inNode(vi), 1, 1)
		}
	}

	initialCap := make([]int, len(g.edges))
	for i, e := range g.edges {
		initialCap[i] = e.cap
	}

	source, sink := outNode(index[start]), inNode(index[end])

	var bestPaths [][]string
	bestTurns := infCost

	for k := 0; k < maxTrains; k++ {
		prevEdge, dist, ok := g.shortestAugmentingPath(source, sink)
		if !ok {
			break
		}
		if k > 0 && dist[sink] >= bestTurns {
			break
		}
		g.augment(source, sink, prevEdge)

		nodePaths := g.decomposeFlow(source, sink, initialCap, k+1)
		lengths := make([]int, len(nodePaths))
		namedPaths := make([][]string, len(nodePaths))
		for i, np := range nodePaths {
			namedPaths[i] = nodesToStationPath(np, names)
			lengths[i] = len(namedPaths[i]) - 1
		}

		if turns := turnsFor(lengths, maxTrains); turns < bestTurns {
			bestTurns = turns
			bestPaths = namedPaths
		}
	}

	if bestPaths == nil {
		return nil, fmt.Errorf("no path exists between %s and %s", start, end)
	}

	sort.Slice(bestPaths, func(i, j int) bool {
		return len(bestPaths[i]) < len(bestPaths[j])
	})
	return bestPaths, nil
}

// turnsFor returns the number of turns needed to move trains across routes
// of the given edge-lengths. A route of L edges delivers its j-th train
// (0-indexed) on turn L+j, so by turn T it has delivered max(0, T-L+1)
// trains. turnsFor finds the smallest T for which the routes' combined
// deliveries reach trains.
func turnsFor(lengths []int, trains int) int {
	if len(lengths) == 0 {
		return 0
	}
	minLen := lengths[0]
	for _, l := range lengths[1:] {
		if l < minLen {
			minLen = l
		}
	}
	for t := minLen; ; t++ {
		delivered := 0
		for _, l := range lengths {
			if d := t - l + 1; d > 0 {
				delivered += d
			}
		}
		if delivered >= trains {
			return t
		}
	}
}

func stationNames(n *parser.Network) []string {
	names := make([]string, 0, len(n.Stations))
	for name := range n.Stations {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// nodesToStationPath collapses a walk over in(station)/out(station) node
// pairs into the ordered list of station names it visits, deduplicating the
// consecutive in/out pair belonging to the same station.
func nodesToStationPath(nodes []int, names []string) []string {
	out := make([]string, 0, len(nodes)/2+1)
	last := -1
	for _, node := range nodes {
		station := node / 2
		if station != last {
			out = append(out, names[station])
			last = station
		}
	}
	return out
}

// mcmfEdge is one directed arc of a min-cost max-flow residual graph. Edges
// are always added in forward/reverse pairs, at indices i and i^1.
type mcmfEdge struct {
	to, cap, cost int
}

type mcmfGraph struct {
	edges []mcmfEdge
	adj   [][]int
}

func newMCMFGraph(nodes int) *mcmfGraph {
	return &mcmfGraph{adj: make([][]int, nodes)}
}

func (g *mcmfGraph) addEdge(from, to, cap, cost int) {
	fwd := len(g.edges)
	g.adj[from] = append(g.adj[from], fwd)
	g.edges = append(g.edges, mcmfEdge{to: to, cap: cap, cost: cost})

	rev := len(g.edges)
	g.adj[to] = append(g.adj[to], rev)
	g.edges = append(g.edges, mcmfEdge{to: from, cap: 0, cost: -cost})
}

// shortestAugmentingPath finds a minimum-cost path from source to sink in
// the current residual graph using SPFA (queue-based Bellman-Ford), since
// residual graphs contain negative-cost reverse edges. The successive
// shortest paths invariant guarantees no negative cycles ever appear.
func (g *mcmfGraph) shortestAugmentingPath(source, sink int) (prevEdge []int, dist []int, ok bool) {
	n := len(g.adj)
	dist = make([]int, n)
	inQueue := make([]bool, n)
	prevEdge = make([]int, n)
	for i := range dist {
		dist[i] = infCost
		prevEdge[i] = -1
	}
	dist[source] = 0

	queue := []int{source}
	inQueue[source] = true
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		inQueue[u] = false

		for _, ei := range g.adj[u] {
			e := g.edges[ei]
			if e.cap <= 0 {
				continue
			}
			if nd := dist[u] + e.cost; nd < dist[e.to] {
				dist[e.to] = nd
				prevEdge[e.to] = ei
				if !inQueue[e.to] {
					queue = append(queue, e.to)
					inQueue[e.to] = true
				}
			}
		}
	}
	return prevEdge, dist, dist[sink] < infCost
}

// augment pushes flow along the path recorded in prevEdge, by the
// bottleneck residual capacity on that path.
func (g *mcmfGraph) augment(source, sink int, prevEdge []int) int {
	bottleneck := infCost
	for v := sink; v != source; {
		ei := prevEdge[v]
		if e := g.edges[ei]; e.cap < bottleneck {
			bottleneck = e.cap
		}
		v = g.edges[ei^1].to
	}
	for v := sink; v != source; {
		ei := prevEdge[v]
		g.edges[ei].cap -= bottleneck
		g.edges[ei^1].cap += bottleneck
		v = g.edges[ei^1].to
	}
	return bottleneck
}

// decomposeFlow splits the flow currently pushed from source to sink into k
// simple node-walks, one per unit of flow. initialCap is a snapshot of every
// edge's capacity taken before any augmentation.
func (g *mcmfGraph) decomposeFlow(source, sink int, initialCap []int, k int) [][]int {
	remaining := make([]int, len(g.edges))
	for i, e := range g.edges {
		remaining[i] = initialCap[i] - e.cap
	}

	maxSteps := 2*len(g.adj) + 4
	paths := make([][]int, 0, k)
	for p := 0; p < k; p++ {
		node := source
		path := []int{node}
		for steps := 0; node != sink; steps++ {
			if steps > maxSteps {
				// Flow conservation guarantees this cannot happen; bail
				// defensively rather than loop forever.
				return paths
			}
			found := -1
			for _, ei := range g.adj[node] {
				if remaining[ei] > 0 {
					found = ei
					break
				}
			}
			if found == -1 {
				return paths
			}
			remaining[found]--
			node = g.edges[found].to
			path = append(path, node)
		}
		paths = append(paths, path)
	}
	return paths
}
