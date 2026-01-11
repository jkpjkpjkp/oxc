package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"log"
	"math"
)

// Global fast I/O
var reader *bufio.Reader
var writer *bufio.Writer

func main() {
	reader = bufio.NewReader(os.Stdin)
	writer = bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	var N, S, L, M, K, P int
	fmt.Fscan(reader, &N, &S, &L)
	fmt.Fscan(reader, &M, &K, &P)

	for range 5 {
		mian(N, S, L, M, K, P)
	}
}

type Query struct {
	id     int
	ag, al int
	bg, bl int
}

type Edge struct {
	u, v int
	id   int // Query ID, -1 for dummy edges
}
type Graph struct {
	n     int
	edges []Edge
	adj   [][]int
}
func NewGraph(n int) *Graph {
	return &Graph{
		n:     n,
		edges: make([]Edge, 0),
		adj:   make([][]int, n),
	}
}
func (g *Graph) AddEdge(u, v, id int) {
	g.edges = append(g.edges, Edge{u, v, id})
	g.adj[u] = append(g.adj[u], v)
	g.adj[v] = append(g.adj[v], u)
}

type Result struct { // Result struct to store the routing path
	spineA, linkA int
	oxc           int
	spineB, linkB int
}

func mian(N, S, L, M, K, P int) {
	var Q int
	fmt.Fscan(reader, &Q)
	queries := make([]Query, Q)
	for i := 0; i < Q; i++ {
		fmt.Fscan(reader, &queries[i].ag, &queries[i].al, &queries[i].bg, &queries[i].bl)
		queries[i].id = i
	}

	results := make([]Result, Q)

	// ---------------------------------------------------------
	// Step 1: Plane Assignment (P-coloring of Leaf-to-Leaf Graph)
	// ---------------------------------------------------------
	
	// Construct the Leaf-to-Leaf graph
	numLeaves := N * L
	leafGraph := NewGraph(numLeaves)
	for _, q := range queries {
		u := q.ag*L + q.al
		v := q.bg*L + q.bl
		leafGraph.AddEdge(u, v, q.id)
	}

	// Regularize to degree S (or max existing degree if > S)
	// This ensures kFactor works efficiently
	deg := make([]int, numLeaves)
	for _, e := range leafGraph.edges {
		deg[e.u]++
		deg[e.v]++
	}
	
	targetS := S
	// Check if we need to split leaves (capacity check logic from prompt)
	// For this solution, we assume inputs fit or we regularize to max degree
	for _, d := range deg {
		if d > targetS { targetS = d }
	}
	// Ensure evenness for simple pairing
	if targetS%2 != 0 { targetS++ }

	var deficits []int
	for i := 0; i < numLeaves; i++ {
		for k := deg[i]; k < targetS; k++ {
			deficits = append(deficits, i)
		}
	}
	
	// Add dummy edges
	rand.Shuffle(len(deficits), func(i, j int) { deficits[i], deficits[j] = deficits[j], deficits[i] })
	for i := 0; i+1 < len(deficits); i += 2 {
		leafGraph.AddEdge(deficits[i], deficits[i+1], -1)
	}

	// Decompose into P planes
	planeSubgraphs := kFactor(leafGraph, P)

	// ---------------------------------------------------------
	// Step 2 & 3: Process each Plane
	// ---------------------------------------------------------
	
	oxcsPerPlane := M / P
	if oxcsPerPlane == 0 { oxcsPerPlane = 1 }
	spinesPerPlane := S / P
	if spinesPerPlane == 0 { spinesPerPlane = 1 }

	for p, planeG := range planeSubgraphs {
		// Identify real queries assigned to this plane
		var planeEdges []Edge
		for _, e := range planeG.edges {
			if e.id != -1 {
				planeEdges = append(planeEdges, e)
			}
		}

		if len(planeEdges) == 0 { continue }

		// --- Step 2: OXC Assignment ---
		// Build Group-to-Group multigraph
		groupGraph := NewGraph(N)
		for _, e := range planeEdges {
			uGroup := queries[e.id].ag
			vGroup := queries[e.id].bg
			groupGraph.AddEdge(uGroup, vGroup, e.id)
		}

		// Factor into M/P OXCs
		// Just run kFactor directly; the greedy approach handles irregularity well enough
		oxcFactors := kFactor(groupGraph, oxcsPerPlane)

		// Map Query -> OXC Index (local 0..M/P-1)
		queryOXC := make(map[int]int)
		for m, subg := range oxcFactors {
			for _, e := range subg.edges {
				if e.id != -1 {
					queryOXC[e.id] = m
					// Global OXC ID: PlaneOffset + LocalIndex
					results[e.id].oxc = p*oxcsPerPlane + m
				}
			}
		}

		// --- Step 3: Spine Assignment ---
		// We solve for Source and Destination links independently
		// For each Group, we assign flows to Spines/Links.
		
		assignSpines := func(isSource bool) {
			for g := 0; g < N; g++ {
				// 1. Collect flows for this group
				var flows []int
				for _, e := range planeEdges {
					qid := e.id
					var grp, leaf int
					if isSource {
						grp, leaf = queries[qid].ag, queries[qid].al
					} else {
						grp, leaf = queries[qid].bg, queries[qid].bl
					}

					if grp == g {
						flows = append(flows, qid)
						_ = leaf // used below
					}
				}
				
				if len(flows) == 0 { continue }

				// 2. Build Bipartite Graph
				// Left: Leaves (L)
				// Right: OXC Slots (oxcsPerPlane * K)
				// We assign flows to slots based on their assigned OXC
				
				numRight := oxcsPerPlane * K
				bipartite := NewGraph(L + numRight)
				
				// Helper to track used slots per OXC to distribute load
				oxcSlotUsage := make([]int, oxcsPerPlane)
				
				for _, qid := range flows {
					m := queryOXC[qid]
					var leaf int
					if isSource {
						leaf = queries[qid].al
					} else {
						leaf = queries[qid].bl
					}

					// Pick a slot for this OXC (simple round robin among K links)
					linkIdx := oxcSlotUsage[m] % K
					oxcSlotUsage[m]++
					
					// Right node index: (OXC_Index * K) + Link_Index
					rNode := m*K + linkIdx
					
					// Add edge: Leaf -> Slot
					// Note: Add L to rNode to shift index to Right side
					bipartite.AddEdge(leaf, L+rNode, qid)
				}

				// 3. Regularize Bipartite Graph to degree S/P
				// This ensures we can find S/P edge-disjoint factors (Spines)
				// TODO: for bipartite graphs no need to use the (expensive) kFactor routine if time is a constraint. much simpler algs exist
				degL := make([]int, L)
				degR := make([]int, numRight)
				for _, e := range bipartite.edges {
					u, v := e.u, e.v // u < L, v >= L
					degL[u]++
					degR[v-L]++
				}

				defL, defR := []int{}, []int{}
				for i := 0; i < L; i++ {
					for k := degL[i]; k < spinesPerPlane; k++ { defL = append(defL, i) }
				}
				for i := 0; i < numRight; i++ {
					for k := degR[i]; k < spinesPerPlane; k++ { defR = append(defR, i) }
				}
				
				// Match deficits
				lim := len(defL)
				if len(defR) < lim { lim = len(defR) }
				for i := 0; i < lim; i++ {
					bipartite.AddEdge(defL[i], L+defR[i], -1)
				}
				
				// 4. Factor into S/P Spines
				spineFactors := kFactor(bipartite, spinesPerPlane)
				
				for s, subg := range spineFactors {
					for _, e := range subg.edges {
						if e.id != -1 {
							// Recover Link Index from Right Node
							rNode := e.v - L
							if e.u >= L { rNode = e.u - L } // Handle swap
							
							link := rNode % K
							
							// Global Spine ID
							spineID := p*spinesPerPlane + s
							
							if isSource {
								results[e.id].spineA = spineID
								results[e.id].linkA = link
							} else {
								results[e.id].spineB = spineID
								results[e.id].linkB = link
							}
						}
					}
				}
			}
		}

		assignSpines(true)
		assignSpines(false)
	}

	// Output results
	for i := 0; i < Q; i++ {
		fmt.Fprintf(writer, "%d %d %d %d %d\n", 
			results[i].spineA, results[i].linkA, 
			results[i].oxc, 
			results[i].spineB, results[i].linkB)
	}
}

// kFactor decomposes graph into k edge-disjoint subgraphs using a greedy strategy.
// This is sufficient for the "first half" optimization criteria.
func kFactor(g *Graph, k int) []*Graph {
	factors := make([]*Graph, k)
	for i := 0; i < k; i++ {
		factors[i] = NewGraph(g.n)
	}
	if k == 0 { return factors }

	// Track degrees per factor
	degs := make([][]int, g.n)
	for i := range degs {
		degs[i] = make([]int, k)
	}

	// Shuffle edges to improve balance
	indices := make([]int, len(g.edges))
	for i := range indices { indices[i] = i }
	rand.Shuffle(len(indices), func(i, j int) { indices[i], indices[j] = indices[j], indices[i] })

	for _, idx := range indices {
		e := g.edges[idx]
		u, v := e.u, e.v
		
		bestF := -1
		minMax := int(1e9)
		
		// Greedy choice: Minimize max degree of endpoints in the factor
		for i := 0; i < k; i++ {
			d1 := degs[u][i]
			d2 := degs[v][i]
			mx := d1
			if d2 > d1 { mx = d2 }
			
			// Tie-breaker: sum of degrees
			score := mx*100000 + (d1 + d2)
			
			if score < minMax {
				minMax = score
				bestF = i
			}
		}
		
		factors[bestF].AddEdge(u, v, e.id)
		degs[u][bestF]++
		degs[v][bestF]++
	}
	
	return factors
}

// ============================================================================
// PART 1: Graph Data Structures
// ============================================================================

// Graph represents a d-regular multigraph.
type Graph struct {
	n     int
	d     int
	edges [][]int // Adjacency list
}

func NewGraph(n, d int) *Graph {
	return &Graph{
		n:     n,
		d:     d,
		edges: make([][]int, n),
	}
}

func (g *Graph) AddEdge(u, v int) {
	g.edges[u] = append(g.edges[u], v)
	g.edges[v] = append(g.edges[v], u)
}

// RemoveEdge removes a single instance of edge (u, v) from the graph.
func (g *Graph) RemoveEdge(u, v int) {
	removeOne := func(slice []int, val int) []int {
		for i, x := range slice {
			if x == val {
				// Remove preserving order isn't strictly necessary but clean
				return append(slice[:i], slice[i+1:]...)
			}
		}
		return slice
	}
	g.edges[u] = removeOne(g.edges[u], v)
	g.edges[v] = removeOne(g.edges[v], u)
}

// Copy creates a deep copy of the graph structure.
func (g *Graph) Copy() *Graph {
	c := NewGraph(g.n, g.d)
	for u := 0; u < g.n; u++ {
		c.edges[u] = make([]int, len(g.edges[u]))
		copy(c.edges[u], g.edges[u])
	}
	return c
}

// ============================================================================
// PART 2: Network Flow (Dinic's Algorithm)
// ============================================================================

type FlowEdge struct {
	to   int
	cap  int
	flow int
	rev  int // Index of the reverse edge in edges[to]
}

type FlowGraph struct {
	n, s, t int
	edges   [][]FlowEdge
	level   []int // Level graph for BFS
	ptr     []int // Pointer to next edge to explore (optimization)
}

func NewFlowGraph(n, s, t int) *FlowGraph {
	return &FlowGraph{
		n:     n,
		s:     s,
		t:     t,
		edges: make([][]FlowEdge, n),
		level: make([]int, n),
		ptr:   make([]int, n),
	}
}

func (g *FlowGraph) AddEdge(u, v, c int) {
	forward := FlowEdge{to: v, cap: c, flow: 0, rev: len(g.edges[v])}
	backward := FlowEdge{to: u, cap: 0, flow: 0, rev: len(g.edges[u])}
	g.edges[u] = append(g.edges[u], forward)
	g.edges[v] = append(g.edges[v], backward)
}

// bfs builds the level graph
func (g *FlowGraph) bfs() bool {
	for i := range g.level {
		g.level[i] = -1
	}
	g.level[g.s] = 0
	queue := []int{g.s}

	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]

		for _, e := range g.edges[u] {
			if e.cap-e.flow > 0 && g.level[e.to] == -1 {
				g.level[e.to] = g.level[u] + 1
				queue = append(queue, e.to)
			}
		}
	}
	return g.level[g.t] != -1
}

// dfs finds blocking flow in the level graph
func (g *FlowGraph) dfs(u, pushed int) int {
	if pushed == 0 || u == g.t {
		return pushed
	}

	for ; g.ptr[u] < len(g.edges[u]); g.ptr[u]++ {
		idx := g.ptr[u]
		e := &g.edges[u][idx]

		if g.level[u]+1 != g.level[e.to] || e.cap-e.flow == 0 {
			continue
		}

		tr := pushed
		if e.cap-e.flow < tr {
			tr = e.cap - e.flow
		}

		pushedFlow := g.dfs(e.to, tr)
		if pushedFlow == 0 {
			continue
		}

		g.edges[u][idx].flow += pushedFlow
		g.edges[e.to][e.rev].flow -= pushedFlow
		return pushedFlow
	}
	return 0
}

// Dinic computes the maximum flow from s to t
func (g *FlowGraph) Dinic() int {
	maxFlow := 0
	for g.bfs() {
		for i := range g.ptr {
			g.ptr[i] = 0
		}
		for {
			pushed := g.dfs(g.s, math.MaxInt32)
			if pushed == 0 {
				break
			}
			maxFlow += pushed
		}
	}
	return maxFlow
}

// ============================================================================
// PART 3: Anstee's Algorithm (Section 4 Solver)
// ============================================================================

// Label represents the scan status of a vertex in the alternating tree.
type Label int

const (
	LabelNone Label = iota
	LabelS          // Reachable by walk ending in Addition (scan X edges / Subtract)
	LabelT          // Reachable by walk ending in Subtraction (scan X_bar edges / Add)
	LabelST         // Reachable by both (e.g., Base C1 or collapsed blossom)
)

// SolveSection4 executes the Algorithm for Alternating Walks (Section 4).
// Returns: (k, path, solver) where k is the index of the target cycle reached.
// The solver is returned to access labels for path reconstruction.
func SolveSection4(g *Graph, twoB [][]int, cycles [][]int) (int, []int, *section4Solver) {
	solver := newSection4Solver(g, twoB, cycles)
	k, path := solver.run()
	return k, path, solver
}

type section4Solver struct {
	n       int
	g       *Graph
	twoB    [][]int // 2 * B
	twoC    [][]int // 2 * C (Capacity/Multiplicity of edges in G)
	cycles  [][]int // Input odd cycles
	inCycle []int   // Map vertex -> cycle index (-1 if none)

	// Tree State
	base  []int   // Union-Find base pointer for blossoms
	pred  []int   // Predecessor in the alternating tree
	label []Label // Current label
	queue []int   // Queue for BFS
	inQ   []bool  // Optimization for queue membership
}

func newSection4Solver(g *Graph, twoB [][]int, cycles [][]int) *section4Solver {
	n := g.n
	// Pre-calculate 2*Capacity matrix for O(1) lookups
	twoC := make([][]int, n)
	for i := 0; i < n; i++ {
		twoC[i] = make([]int, n)
	}
	for u, neighbors := range g.edges {
		for _, v := range neighbors {
			twoC[u][v] += 2 // Each edge adds 2 to capacity 2*C
		}
	}

	s := &section4Solver{
		n:       n,
		g:       g,
		twoB:    twoB,
		twoC:    twoC,
		cycles:  cycles,
		inCycle: make([]int, n),
		base:    make([]int, n),
		pred:    make([]int, n),
		label:   make([]Label, n),
		queue:   make([]int, 0),
		inQ:     make([]bool, n),
	}

	for i := 0; i < n; i++ {
		s.inCycle[i] = -1
		s.base[i] = i
		s.pred[i] = -1
		s.label[i] = LabelNone
	}

	// Map vertices to cycle indices
	for k, cycle := range cycles {
		for _, v := range cycle {
			s.inCycle[v] = k
		}
	}

	return s
}

func (s *section4Solver) run() (int, []int) {
	if len(s.cycles) == 0 {
		return -1, nil
	}

	// Step 1: Initialization
	c1 := s.cycles[0]
	root := c1[0]
	for _, v := range c1 {
		s.base[v] = root
		s.label[v] = LabelST // C1 allows scanning both X and X_bar
		s.push(v)
	}
	s.base[root] = root

	head := 0
	for head < len(s.queue) {
		u := s.queue[head]
		head++
		s.inQ[u] = false

		uBase := s.findBase(u)
		uLabel := s.label[uBase]

		// Step 3: If u has label S (or ST), do Steps 4 & 5 (Scan X / Subtract)
		if uLabel == LabelS || uLabel == LabelST {
			if k, path := s.scan(u, true); k != -1 {
				return k, path
			}
		}

		// Step 6: If u has label T (or ST), do Steps 4 & 5 Dual (Scan X_bar / Add)
		if uLabel == LabelT || uLabel == LabelST {
			if k, path := s.scan(u, false); k != -1 {
				return k, path
			}
		}
	}
	return -1, nil
}

func (s *section4Solver) scan(u int, isX bool) (int, []int) {
	for _, v := range s.g.edges[u] {
		// Check validity: Edge must allow op and NOT be in H.
		if !s.isValidEdge(u, v, isX) {
			continue
		}

		vBase := s.findBase(v)
		uBase := s.findBase(u)
		if vBase == uBase {
			continue // Internal blossom edge
		}

		vLabel := s.label[vBase]
		targetMatch := LabelS
		if !isX {
			targetMatch = LabelT
		}

		if vLabel != LabelNone {
			// Step 4: Blossom Detection
			if vLabel == LabelST || vLabel == targetMatch {
				s.shrink(u, v)
			}
		} else {
			// Step 5: Grow Tree
			newLabel := LabelT
			if !isX {
				newLabel = LabelS
			}

			s.label[v] = newLabel
			s.pred[v] = u
			s.base[v] = v
			s.push(v)

			// Check if v is in target cycle Ck (k > 0)
			if k := s.inCycle[v]; k > 0 {
				return k, s.constructPath(v)
			}

			// Special Loop Case
			checkX := (newLabel == LabelS)
			if s.hasLoop(v, checkX) {
				s.label[v] = LabelST
				s.push(v)
			}
		}
	}
	return -1, nil
}

func (s *section4Solver) isValidEdge(u, v int, isX bool) bool {
	val := s.twoB[u][v]
	// H Check: B not integral => 2*B is odd.
	if val%2 != 0 {
		return false
	}
	// Loop H Check: b_ii not even => 2*b_ii not divisible by 4.
	if u == v && val%4 != 0 {
		return false
	}

	if isX {
		// X (Subtract 1): b_uv >= 1 => 2*b_uv >= 2.
		return val >= 2
	} else {
		// X_bar (Add 1): c_uv - b_uv >= 1 => 2*c_uv - 2*b_uv >= 2.
		return (s.twoC[u][v] - val) >= 2
	}
}

func (s *section4Solver) hasLoop(v int, isX bool) bool {
	return s.isValidEdge(v, v, isX)
}

func (s *section4Solver) shrink(u, v int) {
	lca := s.findLCA(u, v)
	if lca == -1 {
		return
	}
	s.collapse(u, lca)
	s.collapse(v, lca)
	s.label[lca] = LabelST
	s.push(lca)
}

func (s *section4Solver) collapse(start, lca int) {
	curr := s.findBase(start)
	for curr != lca {
		s.base[curr] = lca
		s.push(curr)
		if s.pred[curr] != -1 {
			curr = s.findBase(s.pred[curr])
		} else {
			break
		}
	}
}

func (s *section4Solver) findLCA(u, v int) int {
	path := make(map[int]bool)

	curr := s.findBase(u)
	for {
		path[curr] = true
		if s.pred[curr] == -1 {
			break // Reached root (C1)
		}
		curr = s.findBase(s.pred[curr])
	}

	curr = s.findBase(v)
	for {
		if path[curr] {
			return curr
		}
		if s.pred[curr] == -1 {
			break
		}
		curr = s.findBase(s.pred[curr])
	}
	return -1
}

func (s *section4Solver) findBase(u int) int {
	if s.base[u] == u {
		return u
	}
	s.base[u] = s.findBase(s.base[u])
	return s.base[u]
}

func (s *section4Solver) push(u int) {
	if !s.inQ[u] {
		s.queue = append(s.queue, u)
		s.inQ[u] = true
	}
}

func (s *section4Solver) constructPath(target int) []int {
	path := []int{}
	curr := target
	for {
		path = append(path, curr)
		p := s.pred[curr]
		if p == -1 {
			break // Hit C1 (root has pred -1)
		}
		curr = p
	}
	// Reverse to C1 -> Ck
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

// ============================================================================
// PART 4: Factorization Logic (Phases 1, 2, 3)
// ============================================================================

// FactorGraph factors g into d/k k-regular graphs.
func FactorGraph(g *Graph, k int) ([]*Graph, error) {
	if g.d%k != 0 {
		return nil, fmt.Errorf("d (%d) is not divisible by k (%d)", g.d, k)
	}

	numFactors := g.d / k
	factors := make([]*Graph, 0, numFactors)

	// Operate on the graph directly by removing edges as we find factors.
	// This ensures 'SolveSection4' sees the correct residual capacity 'twoC'.
	for i := 0; i < numFactors; i++ {
		edges, err := FindKFactor(g, k)
		if err != nil {
			return nil, fmt.Errorf("failed to find factor %d: %v", i+1, err)
		}

		// Create the factor graph
		factor := NewGraph(g.n, k)
		for _, e := range edges {
			u, v := e[0], e[1]
			factor.AddEdge(u, v)
			// Remove from original graph to prep for next iteration
			g.RemoveEdge(u, v)
		}
		factors = append(factors, factor)
	}
	return factors, nil
}

// FindKFactor implements the flow + symmetrization phases to find one factor.
func FindKFactor(g *Graph, k int) ([][2]int, error) {
	n := g.n

	// 1. Phase 1: Directed Factor via Flow
	// S -> u_Left (cap k) | u_Left -> v_Right (cap 1) | v_Right -> T (cap k)
	sNode, tNode := 2*n, 2*n+1
	fg := NewFlowGraph(2*n+2, sNode, tNode)

	for i := 0; i < n; i++ {
		fg.AddEdge(sNode, i, k)
		fg.AddEdge(n+i, tNode, k)
		for _, v := range g.edges[i] {
			fg.AddEdge(i, n+v, 1) // Directed capacity u -> v
		}
	}

	maxFlow := fg.Dinic()
	if maxFlow != n*k {
		return nil, fmt.Errorf("no directed factor found (maxflow=%d, want=%d)", maxFlow, n*k)
	}

	// Build 2*B Matrix (A + A^T)
	twoB := make([][]int, n)
	for i := 0; i < n; i++ {
		twoB[i] = make([]int, n)
	}
	for u := 0; u < n; u++ {
		for _, e := range fg.edges[u] {
			if e.to >= n && e.to < 2*n && e.flow > 0 {
				v := e.to - n
				twoB[u][v] += e.flow // flow u->v contributes to A_uv
				twoB[v][u] += e.flow // contributes to A_vu (symmetric view)
			}
		}
	}

	// 2. Phase 2: Symmetrization (Eliminate Odd Cycles in H)
	for {
		// Identify cycles in H (where 2B is odd).
		// Even cycles are eliminated immediately inside this function.
		cycles := getOddCycles(n, twoB)
		if len(cycles) == 0 {
			break
		}

		// Use Solver to connect C1 to some Ck
		kIdx, path, solver := SolveSection4(g, twoB, cycles)
		if kIdx == -1 {
			return nil, fmt.Errorf("f-barrier found")
		}

		// Apply alternating path operations
		startOp, endOp := applyPathWithLabels(twoB, path, solver)

		// Fix the cycle parity at the endpoints
		fixOddCycle(twoB, cycles[0], path[0], startOp)
		fixOddCycle(twoB, cycles[kIdx], path[len(path)-1], endOp)
	}

	// 3. Extract Edges (2B is now even everywhere)
	var result [][2]int
	for u := 0; u < n; u++ {
		for v := u; v < n; v++ {
			if twoB[u][v]%2 != 0 {
				return nil, fmt.Errorf("matrix 2B is not even after symmetrization")
			}
			count := twoB[u][v] / 2
			for c := 0; c < count; c++ {
				result = append(result, [2]int{u, v})
			}
		}
	}
	return result, nil
}

// getOddCycles finds disjoint odd cycles in H. Even cycles are fixed immediately.
func getOddCycles(n int, twoB [][]int) [][]int {
	oddCycles := [][]int{}
	visited := make([]bool, n)

	// Helper: immediately fix even cycle by alternating +2/-2
	fixEven := func(cycle []int) {
		op := 2
		for i := 0; i < len(cycle); i++ {
			u, v := cycle[i], cycle[(i+1)%len(cycle)]
			twoB[u][v] += op
			twoB[v][u] += op
			op = -op
		}
	}

	for i := 0; i < n; i++ {
		if !visited[i] {
			// DFS to find a cycle
			path := []int{}
			pos := make(map[int]int)

			var dfs func(u, p int) bool
			dfs = func(u, p int) bool {
				if idx, ok := pos[u]; ok {
					// Cycle detected
					cycle := append([]int{}, path[idx:]...)
					if len(cycle)%2 == 0 {
						fixEven(cycle)
						// H changed, restart search is safest
						return true
					} else {
						// Found odd cycle, save and stop this branch
						oddCycles = append(oddCycles, cycle)
						for _, node := range cycle {
							visited[node] = true
						}
						return false
					}
				}
				if visited[u] {
					return false
				}

				pos[u] = len(path)
				path = append(path, u)
				visited[u] = true // Mark temporarily visited for this path

				for v := 0; v < n; v++ {
					if v == p {
						continue
					}
					// Edge in H?
					isH := (twoB[u][v]%2 != 0) || (u == v && twoB[u][v]%4 != 0)
					if isH {
						if dfs(v, u) {
							return true
						}
					}
				}

				delete(pos, u)
				path = path[:len(path)-1]
				visited[u] = false // Backtrack
				return false
			}

			// Check if node has any H edges
			hasH := false
			for v := 0; v < n; v++ {
				if (twoB[i][v]%2 != 0) || (i == v && twoB[i][v]%4 != 0) {
					hasH = true
					break
				}
			}
			if hasH {
				if dfs(i, -1) {
					// If we fixed an even cycle, we should restart cleanly
					// to avoid state issues.
					return getOddCycles(n, twoB)
				}
			}
		}
	}
	return oddCycles
}

// applyPathWithLabels applies the alternating operations along the path.
// It uses the solver labels to determine if an edge was traversed via Add or Sub.
func applyPathWithLabels(twoB [][]int, path []int, s *section4Solver) (startOp, endOp int) {
	firstOp := 0
	lastOp := 0

	for i := 0; i < len(path)-1; i++ {
		u, v := path[i], path[i+1]
		
		// If label[v] is T, we arrived at v via Subtract (X edge). Op = -2.
		// If label[v] is S, we arrived at v via Add (X_bar edge). Op = +2.
		// Note: u might be in a blossom, but v's label is set by the scan step from u's base.
		
		op := 0
		if s.label[v] == LabelT {
			op = -2
		} else {
			op = 2
		}

		if i == 0 {
			firstOp = op
		}
		if i == len(path)-2 {
			lastOp = op
		}

		twoB[u][v] += op
		twoB[v][u] += op
	}
	
	if len(path) == 2 {
		lastOp = firstOp
	}
	
	// Return half-ops for cycle fixing (+/- 1)
	return firstOp / 2, lastOp / 2
}

func fixOddCycle(twoB [][]int, cycle []int, joinRoot int, pathOp int) {
	// Rotate cycle to start at joinRoot
	idx := 0
	for i, v := range cycle {
		if v == joinRoot {
			idx = i
			break
		}
	}
	rotated := append(cycle[idx:], cycle[:idx]...)

	// The edge leaving the cycle had operation `pathOp` * 2 (+/- 2).
	// To maintain degree at joinRoot, the cycle edges incident to joinRoot
	// must sum to -pathOp*2.
	// In the alternating cycle, the two incident edges have sum 0 (one +2, one -2)
	// relative to the degree.
	// Actually, we are fixing parities.
	// We apply +/- 1 to B (so +/- 2 to 2B).
	// The net change at joinRoot from cycle edges must counteract the path change.
	// Op for first edge in cycle = -pathOp.
	
	op := -pathOp

	for i := 0; i < len(rotated); i++ {
		u, v := rotated[i], rotated[(i+1)%len(rotated)]
		
		if u == v {
			// Loop in H: 2B is 2 mod 4.
			// We add +/- 2 to 2B.
			twoB[u][u] += op * 2
		} else {
			val := op * 2
			twoB[u][v] += val
			twoB[v][u] += val
			op = -op
		}
	}
}