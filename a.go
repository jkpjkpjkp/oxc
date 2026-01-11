package main

import (
	"fmt"
	"math"
)

// NewFFactorGraph creates a new graph for f-factor computation
func NewFFactorGraph(n, k int) *FFactorGraph {
	return &FFactorGraph{
		n:     n,
		k:     k,
		edges: make([]FEdge, 0),
		adj:   make([][]int, n),
	}
}

// AddEdge adds an edge (or increments multiplicity if it exists)
func (g *FFactorGraph) AddEdge(u, v int) {
	// Check if edge already exists
	for _, idx := range g.adj[u] {
		e := &g.edges[idx]
		if (e.u == u && e.v == v) || (e.u == v && e.v == u) {
			e.multiplicity++
			return
		}
	}
	// New edge
	idx := len(g.edges)
	g.edges = append(g.edges, FEdge{u: u, v: v, multiplicity: 1})
	g.adj[u] = append(g.adj[u], idx)
	if u != v {
		g.adj[v] = append(g.adj[v], idx)
	}
}

// GetCapacity returns the capacity (multiplicity) between u and v
func (g *FFactorGraph) GetCapacity(u, v int) int {
	for _, idx := range g.adj[u] {
		e := g.edges[idx]
		if (e.u == u && e.v == v) || (e.u == v && e.v == u) {
			return e.multiplicity
		}
	}
	return 0
}

// Neighbors returns the list of neighbors of u
func (g *FFactorGraph) Neighbors(u int) []int {
	seen := make(map[int]bool)
	var result []int
	for _, idx := range g.adj[u] {
		e := g.edges[idx]
		neighbor := e.v
		if e.v == u {
			neighbor = e.u
		}
		if !seen[neighbor] {
			seen[neighbor] = true
			result = append(result, neighbor)
		}
	}
	return result
}

// Solve executes the algorithm.
// Returns the symmetric adjacency matrix of the f-factor, or nil if none exists.
func (s *FFactorSolver) Solve() [][]int {
	n := s.g.n
	k := s.g.k

	// Phase 1: Find Directed f-factor using Network Flow [cite: 44]
	A := s.findDirectedFactor()
	if A == nil {
		fmt.Println("No directed f-factor exists.")
		return nil
	}

	// Phase 2: Symmetrize and Fix [cite: 49, 101]
	// We work with DoubledB = A + A^T to keep calculations in integers.
	// In DoubledB:
	// - Even integers correspond to valid integer edges in the f-factor.
	// - Odd integers correspond to 0.5 fractions (which must be eliminated).
	DoubledB := make([][]int, n)
	for i := 0; i < n; i++ {
		DoubledB[i] = make([]int, n)
		for j := 0; j < n; j++ {
			DoubledB[i][j] = A[i][j] + A[j][i]
		}
	}

	if !s.fixParityAndFractions(DoubledB) {
		return nil
	}

	// Convert back to B = DoubledB / 2
	result := make([][]int, n)
	for i := 0; i < n; i++ {
		result[i] = make([]int, n)
		for j := 0; j < n; j++ {
			result[i][j] = DoubledB[i][j] / 2
		}
	}
	return result
}

// SolveToEdgeList returns the f-factor as a list of edges with multiplicities
func (s *FFactorSolver) SolveToEdgeList() []FEdge {
	matrix := s.Solve()
	if matrix == nil {
		return nil
	}
	n := s.g.n
	var result []FEdge
	for i := 0; i < n; i++ {
		for j := i; j < n; j++ {
			if matrix[i][j] > 0 {
				result = append(result, FEdge{u: i, v: j, multiplicity: matrix[i][j]})
			}
		}
	}
	return result
}

// findDirectedFactor constructs a flow network and solves for a matrix A
// such that row/col sums are k and 0 <= A <= C.
func (s *FFactorSolver) findDirectedFactor() [][]int {
	n := s.g.n
	k := s.g.k

	// Nodes: Source(0), Sink(1), R_i (2..n+1), S_i (n+2..2n+1)
	source := 0
	sink := 1
	rOffset := 2
	sOffset := n + 2
	totalNodes := 2*n + 2

	capacity := make([][]int, totalNodes)
	for i := range capacity {
		capacity[i] = make([]int, totalNodes)
	}

	// Edges: s -> R_i (cap k), S_i -> t (cap k) [cite: 64]
	for i := 0; i < n; i++ {
		capacity[source][rOffset+i] = k
		capacity[sOffset+i][sink] = k
	}

	// Edges: R_i -> S_j (cap C[i][j]) using adjacency list [cite: 64]
	for _, e := range s.g.edges {
		capacity[rOffset+e.u][sOffset+e.v] = e.multiplicity
		if e.u != e.v {
			capacity[rOffset+e.v][sOffset+e.u] = e.multiplicity
		}
	}

	// Calculate Max Flow (Edmonds-Karp implementation)
	flowMatrix, maxFlow := computeMaxFlow(capacity, source, sink, totalNodes)

	if maxFlow < n*k {
		return nil // Flow condition failed
	}

	// Reconstruct Matrix A [cite: 65]
	A := make([][]int, n)
	for i := 0; i < n; i++ {
		A[i] = make([]int, n)
		for j := 0; j < n; j++ {
			A[i][j] = flowMatrix[rOffset+i][sOffset+j]
		}
	}
	return A
}

// fixParityAndFractions iteratively eliminates odd cycles in the graph of fractional edges.
func (s *FFactorSolver) fixParityAndFractions(doubledB [][]int) bool {
	n := s.g.n
	for {
		// 1. Identify "Bad Edges" (H graph) [cite: 102]
		// Off-diagonal: Odd values (fractions).
		// Diagonal: Not divisible by 4 (since loops count as degree 2, in doubled matrix they should be 0 mod 4).
		badEdges := make([][2]int, 0)
		adjH := make(map[int][]int)

		for i := 0; i < n; i++ {
			for j := i; j < n; j++ {
				val := doubledB[i][j]
				isBad := false
				if i == j {
					if val%4 != 0 {
						isBad = true
					}
				} else {
					if val%2 != 0 {
						isBad = true
					}
				}

				if isBad {
					badEdges = append(badEdges, [2]int{i, j})
					adjH[i] = append(adjH[i], j)
					if i != j {
						adjH[j] = append(adjH[j], i)
					}
				}
			}
		}

		if len(badEdges) == 0 {
			break // Success: No bad edges left
		}

		// 2. Find a cycle in H [cite: 107]
		cycle := findCycle(n, adjH, badEdges)
		if len(cycle) == 0 {
			// Should not happen if badEdges exist (Eulerian-like properties preserve degrees in H)
			fmt.Println("Error: Bad edges exist but no cycle found.")
			return false
		}

		if len(cycle)%2 == 0 {
			// Even cycle: Eliminate immediately [cite: 104]
			applyAlternatingCycle(doubledB, cycle)
		} else {
			// Odd cycle: Must pair with another odd cycle via an alternating walk [cite: 130]
			c1Nodes := make(map[int]bool)
			c1Edges := make(map[[2]int]bool)
			for _, edge := range cycle {
				c1Nodes[edge[0]] = true
				c1Nodes[edge[1]] = true
				// Store normalized edge for quick lookup
				u, v := edge[0], edge[1]
				if u > v {
					u, v = v, u
				}
				c1Edges[[2]int{u, v}] = true
			}

			// Find path to another odd component
			path, c2StartNode := s.findAlternatingPath(doubledB, c1Nodes, c1Edges)
			if path == nil {
				fmt.Println("No f-factor exists (f-barrier found).")
				return false
			}

			// Apply adjustments
			applyPathAdjustment(doubledB, s.g, cycle, path, c2StartNode)
		}
	}
	return true
}

// --- Helper Functions for Graph Logic ---

// findCycle finds a cycle in the subgraph H defined by adj.
func findCycle(n int, adj map[int][]int, allBadEdges [][2]int) [][2]int {
	// Priority check for self-loops (cycle of length 1)
	for _, edge := range allBadEdges {
		if edge[0] == edge[1] {
			return [][2]int{{edge[0], edge[0]}}
		}
	}

	visited := make(map[int]bool)
	parent := make(map[int]int)

	var cycleEdges [][2]int

	// DFS
	for i := 0; i < n; i++ {
		if _, exists := adj[i]; !exists || visited[i] {
			continue
		}

		stack := []struct{ u, p int }{{i, -1}}
		visited[i] = true
		parent = make(map[int]int) // reset parent for new component

		found := false
		for len(stack) > 0 {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			u, p := top.u, top.p

			neighbors := adj[u]
			for _, v := range neighbors {
				if v == p {
					continue
				}
				if visited[v] {
					// Cycle detected
					// Reconstruct path u -> ... -> v
					curr := u
					for curr != v {
						pr := parent[curr]
						cycleEdges = append(cycleEdges, [2]int{curr, pr})
						curr = pr
					}
					cycleEdges = append(cycleEdges, [2]int{v, u})
					found = true
					break
				} else {
					visited[v] = true
					parent[v] = u
					stack = append(stack, struct{ u, p int }{v, u})
				}
			}
			if found {
				break
			}
		}
		if found {
			return cycleEdges
		}
	}
	return nil
}

// applyAlternatingCycle adds +2, -2... to the doubled matrix along the cycle.
func applyAlternatingCycle(doubledB [][]int, cycle [][2]int) {
	sign := 1
	for _, edge := range cycle {
		u, v := edge[0], edge[1]
		doubledB[u][v] += 2 * sign
		if u != v {
			doubledB[v][u] += 2 * sign
		}
		sign *= -1
	}
}

// PathStep represents a step in the alternating path search.
type PathStep struct {
	u, v, adjustment int
}

// findAlternatingPath BFS to find a path from any node in C1 to a node in another odd cycle (C2).
func (s *FFactorSolver) findAlternatingPath(doubledB [][]int, c1Nodes map[int]bool, c1Edges map[[2]int]bool) ([]PathStep, int) {
	n := s.g.n
	type State struct {
		u      int
		action int // +2 or -2
	}
	type QueueItem struct {
		state State
		path  []PathStep
	}

	queue := []QueueItem{}
	visited := make(map[State]bool)

	// Initialize with all nodes in C1
	for u := range c1Nodes {
		// We can start by attempting to ADD or SUBTRACT from an outgoing edge
		states := []State{{u, 2}, {u, -2}}
		for _, st := range states {
			visited[st] = true
			queue = append(queue, QueueItem{state: st, path: []PathStep{}})
		}
	}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		u := curr.state.u
		action := curr.state.action
		path := curr.path

		// Check if u belongs to another odd cycle (C2)
		// Condition: u is part of a bad edge that is NOT in C1
		for v := 0; v < n; v++ {
			val := doubledB[u][v]
			isBad := false
			if u == v {
				if val%4 != 0 {
					isBad = true
				}
			} else {
				if val%2 != 0 {
					isBad = true
				}
			}

			if isBad {
				// Check if this edge is in C1
				normEdge := [2]int{u, v}
				if u > v {
					normEdge = [2]int{v, u}
				}
				if !c1Edges[normEdge] {
					// Found C2!
					return path, u
				}
			}
		}

		// BFS Expansion - iterate over neighbors using adjacency list
		for v := 0; v < n; v++ {
			// Can we move from u to v with 'action'?
			validMove := false
			currentVal := doubledB[u][v]
			limitVal := 2 * s.g.GetCapacity(u, v)

			if action == 2 {
				// Add 2: Allowed if space exists
				if currentVal <= limitVal-2 {
					validMove = true
				}
			} else {
				// Subtract 2: Allowed if value exists
				if currentVal >= 2 {
					validMove = true
				}
			}

			if validMove {
				nextAction := -action
				nextState := State{v, nextAction}
				if !visited[nextState] {
					visited[nextState] = true
					newPath := make([]PathStep, len(path))
					copy(newPath, path)
					newPath = append(newPath, PathStep{u, v, action})
					queue = append(queue, QueueItem{state: nextState, path: newPath})
				}
			}
		}
	}

	return nil, -1
}

func applyPathAdjustment(doubledB [][]int, g *FFactorGraph, c1Cycle [][2]int, path []PathStep, c2StartNode int) {
	if len(path) == 0 {
		return
	}

	// 1. Apply to Path
	startNodePath := path[0].u
	// firstAdj := path[0].adjustment

	endNodePath := path[len(path)-1].v
	// lastAdj := path[len(path)-1].adjustment

	for _, step := range path {
		doubledB[step.u][step.v] += step.adjustment
		if step.u != step.v {
			doubledB[step.v][step.u] += step.adjustment
		}
	}

	// 2. Fix C1 (Cycle 1)
	fixCycleParity(doubledB, c1Cycle, startNodePath)

	// 3. Fix C2 (Cycle 2)
	// We need to identify the edges of C2 connected to endNodePath
	c2Edges := getBadComponentEdges(doubledB, len(doubledB), endNodePath, c1Cycle)
	fixCycleParity(doubledB, c2Edges, endNodePath)
}

func getBadComponentEdges(doubledB [][]int, n int, startNode int, excludeCycle [][2]int) [][2]int {
	// Exclude set
	exclude := make(map[[2]int]bool)
	for _, e := range excludeCycle {
		u, v := e[0], e[1]
		if u > v {
			u, v = v, u
		}
		exclude[[2]int{u, v}] = true
	}

	// BFS to find connected component of bad edges
	visited := make(map[int]bool)
	queue := []int{startNode}
	visited[startNode] = true
	var edges [][2]int

	// Note: We need a full traversal to find the cycle edges.
	// Since we are looking for the component, standard BFS works.
	processedEdges := make(map[[2]int]bool)

	// We'll just grab all reachable bad edges
	idx := 0
	for idx < len(queue) {
		u := queue[idx]
		idx++

		for v := 0; v < n; v++ {
			val := doubledB[u][v]
			isBad := false
			if u == v {
				if val%4 != 0 {
					isBad = true
				}
			} else {
				if val%2 != 0 {
					isBad = true
				}
			}

			if isBad {
				norm := [2]int{u, v}
				if u > v {
					norm = [2]int{v, u}
				}

				if !exclude[norm] {
					if !processedEdges[norm] {
						processedEdges[norm] = true
						edges = append(edges, [2]int{u, v})
						if !visited[v] {
							visited[v] = true
							queue = append(queue, v)
						}
					}
				}
			}
		}
	}
	
	// Extract just the cycle from these edges
	adj := make(map[int][]int)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], e[1])
		if e[0] != e[1] {
			adj[e[1]] = append(adj[e[1]], e[0])
		}
	}
	return findCycle(n, adj, edges)
}

func fixCycleParity(doubledB [][]int, cycle [][2]int, targetNode int) {
	// Order the cycle starting from targetNode
	ordered := make([][2]int, 0, len(cycle))
	tempCycle := make([][2]int, len(cycle))
	copy(tempCycle, cycle)

	curr := targetNode

	// Greedy reconstruction of the cycle path
	for len(tempCycle) > 0 {
		found := false
		for i, edge := range tempCycle {
			u, v := edge[0], edge[1]
			if u == curr {
				ordered = append(ordered, [2]int{u, v})
				curr = v
				// remove i
				tempCycle[i] = tempCycle[len(tempCycle)-1]
				tempCycle = tempCycle[:len(tempCycle)-1]
				found = true
				break
			} else if v == curr {
				ordered = append(ordered, [2]int{v, u})
				curr = u
				// remove i
				tempCycle[i] = tempCycle[len(tempCycle)-1]
				tempCycle = tempCycle[:len(tempCycle)-1]
				found = true
				break
			}
		}
		if !found {
			// Disconnected parts? Should not happen if it's a valid cycle component
			break
		}
	}

	// Apply +1, -1, +1...
	// We want to add 1 to the first edge (u->v) so u sees +1
	s := 1
	for _, edge := range ordered {
		u, v := edge[0], edge[1]
		doubledB[u][v] += s
		if u != v {
			doubledB[v][u] += s
		}
		s *= -1
	}
}

// --- Max Flow Helpers (Edmonds-Karp) ---

func computeMaxFlow(cap [][]int, s, t, n int) ([][]int, int) {
	flow := make([][]int, n)
	for i := range flow {
		flow[i] = make([]int, n)
	}
	maxFlow := 0

	for {
		parent := make([]int, n)
		for i := range parent {
			parent[i] = -1
		}
		queue := []struct{ u, flow int }{{s, math.MaxInt32}}
		parent[s] = s

		pathFlow := 0
		pathEnd := -1

		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]
			u := curr.u
			if u == t {
				pathFlow = curr.flow
				pathEnd = t
				break
			}
			for v := 0; v < n; v++ {
				if parent[v] == -1 && cap[u][v]-flow[u][v] > 0 {
					parent[v] = u
					newFlow := curr.flow
					if cap[u][v]-flow[u][v] < newFlow {
						newFlow = cap[u][v] - flow[u][v]
					}
					queue = append(queue, struct{ u, flow int }{v, newFlow})
				}
			}
			if pathEnd != -1 {
				break
			}
		}

		if pathEnd == -1 {
			break
		}

		maxFlow += pathFlow
		curr := t
		for curr != s {
			prev := parent[curr]
			flow[prev][curr] += pathFlow
			flow[curr][prev] -= pathFlow
			curr = prev
		}
	}
	return flow, maxFlow
}

func test_f_factor_solver() {
	// Example Graph:
	// 0 -- 1
	// |  / |
	// 2 -- 3
	// Target k=2 (Find a 2-factor / Cycle Cover)
	k := 2
	n := 4

	g := NewFFactorGraph(n, k)
	// Add edges based on the original adjacency matrix
	g.AddEdge(0, 1)
	g.AddEdge(0, 2)
	g.AddEdge(1, 2)
	g.AddEdge(1, 3)
	g.AddEdge(2, 3)

	solver := &FFactorSolver{g: g}

	result := solver.Solve()

	if result != nil {
		fmt.Println("Found f-factor (Adjacency Matrix):")
		for _, row := range result {
			fmt.Println(row)
		}
		// Verify degrees
		fmt.Printf("Verifying degrees (Target %d):\n", k)
		for i, row := range result {
			deg := 0
			for j, val := range row {
				if i == j {
					deg += 2 * val // Loops count as 2
				} else {
					deg += val
				}
			}
			fmt.Printf("Node %d: %d\n", i, deg)
		}
	} else {
		fmt.Println("No f-factor found.")
	}
}



func main() {
	var N, S, L, M, K, P int
	fmt.Scan(&N, &S, &L)
	fmt.Scan(&M, &K, &P)
	for range 5 {
		mian(N, S, L, M, K, P)
	}
}

type Query struct {
	a [2]int
	b [2]int
}

type Graph struct {
	n     int
	k     int  // guaranteed k-regular
	edges [][]int
}

func NewGraph(n, k int) *Graph {
	return &Graph{
		n:     n,
		k:     k,
		edges: make([][]int, n),
	}
}

func (g *Graph) AddEdge(u, v int) {
	g.edges[u] = append(g.edges[u], v)
	g.edges[v] = append(g.edges[v], u)
}

func mian(N, S, L, M, K, P int) {
	var Q int
	fmt.Scan(&Q)
	queries := make([]Query, Q)
	for i := range Q {
		fmt.Scan(&queries[i].a[0], &queries[i].a[1], &queries[i].b[0], &queries[i].b[1])
	}

	if M/P*K/L < S {
		// TODO: split leaf into pseudo leafs
	}
	graph := NewGraph(N * L, M/P*K/L)
	for _, q := range queries {
		graph.AddEdge(
			q.a[0]*L + q.a[1],
			q.b[0]*L + q.b[1],
		)
	}


}