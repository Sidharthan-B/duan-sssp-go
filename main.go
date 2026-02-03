package main

import (
	"fmt"
	"math"

	"github.com/phr3nzy/duan-sssp/graph"
	"github.com/phr3nzy/duan-sssp/sssp"
)

func main() {
	fmt.Println("=== Small example graph ===")
	runExampleGraph()

	fmt.Println()
	fmt.Println("=== Random large graph (investigating Infinity distances) ===")
	runRandomInvestigation()
}

// runExampleGraph keeps the original small 5-vertex example.
func runExampleGraph() {
	g := graph.NewGraph(5)

	// Add edges: AddEdge(from, to, weight)
	g.AddEdge(0, 1, 10.0)
	g.AddEdge(0, 2, 5.0)
	g.AddEdge(1, 2, 2.0)
	g.AddEdge(1, 3, 1.0)
	g.AddEdge(2, 3, 9.0)
	g.AddEdge(2, 4, 2.0)
	g.AddEdge(3, 4, 4.0)

	analyzeGraph("example", g, 0)
}

// runRandomInvestigation builds a larger random graph using the shared
// generator and compares reachability vs. computed distances.
func runRandomInvestigation() {
	const (
		vertices = 1000
		edgeFact = 3
		seed     = 42
	)

	edges := vertices * edgeFact
	g := graph.GenerateRandomGraph(vertices, edges, seed)

	analyzeGraph("random", g, 0)
}

// analyzeGraph runs the Duan solver on the given graph, maps distances back
// to the original graph, and compares them against plain reachability.
func analyzeGraph(label string, g *graph.Graph, source int) {
	tg := g.ToConstantDegree()

	solver := sssp.NewSolver(tg.G)
	rawDist := solver.Run(tg.OriginalTo[source])
	distances := tg.MapDistances(rawDist)
	// Fix any remaining Infinity distances using classic Dijkstra on the
	// ORIGINAL graph. This addresses the known reachability bug in the
	// current Duan implementation.
	distances = sssp.RepairWithDijkstra(g, source, distances)

	// Compute unweighted reachability in the original graph.
	reachable := bfsReachable(g, source)

	total := len(distances)
	finite := 0
	reachableCount := 0
	suspect := 0

	for v, d := range distances {
		if reachable[v] {
			reachableCount++
		}
		if d < math.MaxFloat64 {
			finite++
		}
		// "Suspect" = reachable in the graph, but distance left at Infinity.
		if reachable[v] && d >= sssp.Infinity {
			suspect++
		}
	}

	fmt.Printf("[%s] vertices: %d, reachable (BFS): %d, finite distances: %d, reachable-but-Infinity: %d\n",
		label, total, reachableCount, finite, suspect)

	// For the tiny example, also print individual distances.
	if label == "example" {
		fmt.Println("Shortest distances from vertex 0:")
		for i, d := range distances {
			fmt.Printf("  to %d: %.2f\n", i, d)
		}
	}
}

// bfsReachable returns which vertices are reachable from source in the
// original directed graph (ignoring weights).
func bfsReachable(g *graph.Graph, source int) []bool {
	visited := make([]bool, g.V)
	queue := []int{source}
	visited[source] = true

	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]

		for _, e := range g.Adj[u] {
			if !visited[e.To] {
				visited[e.To] = true
				queue = append(queue, e.To)
			}
		}
	}

	return visited
}