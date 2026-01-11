package main

import (
	"fmt"
)

func main() {
	var N, S, L, M, K, P int
	fmt.Scan(&N, &S, &L)
	fmt.Scan(&M, &K, &P)
	for range 5 {
		mian(N, S, L, M, K, P)
	}
}

func mian(N, S, L, M, K, P int) {
	var Q int
	fmt.Scan(&Q)
	queries := make([]Query, Q)
	for i := range Q {
		fmt.Scan(&queries[i].a.g, &queries[i].a.l, &queries[i].b.g, &queries[i].b.l)
	}

	if M/P*K/L < S {
		// TODO: 1:3 or 1:7 case,
		// (please think on how to best do it)
		// a viable solution is we add so may inter-leaf edges in the first part that still, the leaf-graph become S-regular (this means adding 7* more edges)
		// then remove these pseudo edges in following stages. 
	}
	graph := NewGraph(N * L, S)
	for _, q := range queries {
		graph.AddEdge(
			q.a.g*L+q.a.l,
			q.b.g*L+q.b.l,
		)
	}

	// into regular graph
	var deficits []int
	for i := range N*L {
		for range graph.d-len(graph.edges[i]) {
			deficits = append(deficits, i)
		}
	}
	mid := len(deficits) / 2
	for i := range mid {
		graph.AddEdge(
			deficits[i],
			deficits[i+mid],
		)
	}
    
	plane_split := kFactor(graph, P)
	for _, plane := range plane_split {

	}
}

// Based on Section 4 of the paper, here is the implementation of the Algorithm for Alternating Walks.This algorithm assumes:Input Graph: The multigraph $G$ (provided by the Graph struct).Input Factor: A matrix representing $2 \times B$, where $B = (A + A^T)/2$. We use $2B$ to perform integer arithmetic on half-integers.Input Cycles: A list of vertex-disjoint odd cycles from the graph $H$ (edges where $B$ is not integral). The first cycle cycles[0] is $C_1$.The algorithm attempts to find an alternating walk from $C_1$ to any other odd cycle $C_k$ ($k > 0$). If found, it returns the index $k$ and the path. If not, it returns -1, indicating an f-barrier exists.
// Label represents the scan status of a vertex in the alternating tree.
type Label int

const (
	LabelNone Label = iota
	LabelS          // Reachable by walk ending in Addition (scan X edges / Subtract)
	LabelT          // Reachable by walk ending in Subtraction (scan X_bar edges / Add)
	LabelST         // Reachable by both (e.g., Base C1 or collapsed blossom)
)

// SolveSection4 executes the Algorithm for Alternating Walks (Section 4).
// g: The multigraph G.
// twoB: The matrix 2*B (integers).
// cycles: List of odd cycles in H. cycles[0] is C1.
// Returns: (k, path) where k is the index of the target cycle reached (k > 0)
// and path is the list of vertices from C1 to Ck. Returns (-1, nil) if f-barrier found.
func SolveSection4(g *Graph, twoB [][]int, cycles [][]int) (int, []int) {
	solver := newSection4Solver(g, twoB, cycles)
	return solver.run()
}

type section4Solver struct { // the state for the blossom algorithm variation.
	n       int
	g       *Graph
	twoB    [][]int // 2 * B
	twoC    [][]int // 2 * C (Capacity/Multiplicity of edges in G)
	cycles  [][]int // Input odd cycles
	inCycle []int   // Map vertex -> cycle index (-1 if none)

	// Tree State
	base  []int   // fa: Union-Find base pointer for blossoms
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
	// "Shrink the vertices of C1... to a single vertex... gets labels S, T"
	// We use the first vertex of C1 as the representative "true base".
	c1 := s.cycles[0]
	root := c1[0]
	for _, v := range c1 {
		s.base[v] = root
		s.label[v] = LabelST // C1 allows scanning both X and X_bar
		s.push(v)
	}
	s.base[root] = root

	// Step 2: Main Loop (Scan unscanned vertices)
	head := 0
	for head < len(s.queue) {
		u := s.queue[head]
		head++
		s.inQ[u] = false

		// We always work with the base of the blossom to determine labels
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

		// Step 7: u is scanned (implicit)
	}

	// Queue empty: F-barrier found
	return -1, nil
}

// scan implements Steps 4 and 5 (and their duals).
// isX=true: Scanning X edges (Subtract). Looking for S->S blossom or S->T growth.
// isX=false: Scanning X_bar edges (Add). Looking for T->T blossom or T->S growth.
func (s *section4Solver) scan(u int, isX bool) (int, []int) {
	// Iterate distinct neighbors (using g.edges directly for multigraph support)
	// We can iterate neighbors; duplicates are fine as check is idempotent.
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

		// Determine target label for blossom detection.
		// X (Subtract): connect S to S. X_bar (Add): connect T to T.
		targetMatch := LabelS
		if !isX {
			targetMatch = LabelT
		}

		if vLabel != LabelNone {
			// Step 4: Blossom Detection
			// If v has compatible label (or ST), shrink.
			if vLabel == LabelST || vLabel == targetMatch {
				s.shrink(u, v)
			}
		} else {
			// Step 5: Grow Tree
			// X: S -> T. X_bar: T -> S.
			newLabel := LabelT
			if !isX {
				newLabel = LabelS
			}

			s.label[v] = newLabel
			s.pred[v] = u
			s.base[v] = v // Initially its own base
			s.push(v)

			// Check if v is in target cycle Ck (k > 0)
			if k := s.inCycle[v]; k > 0 {
				return k, s.constructPath(v)
			}

			// Special Loop Case: "If there is a loop at w in X... give w a label of S as well"
			// This makes w a pseudovertex (ST).
			checkX := (newLabel == LabelS) // If v became S, check X loop. If T, check X_bar.
			if s.hasLoop(v, checkX) {
				s.label[v] = LabelST // Upgrade to ST
				s.push(v)            // Re-scan as ST
			}
		}
	}
	return -1, nil
}

// isValidEdge checks if edge (u,v) allows the operation and is NOT in H.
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

// shrink contracts a blossom into a pseudovertex (LCA).
func (s *section4Solver) shrink(u, v int) {
	lca := s.findLCA(u, v)
	if lca == -1 {
		return
	}

	s.collapse(u, lca)
	s.collapse(v, lca)

	// Pseudovertex gets LabelST
	s.label[lca] = LabelST
	s.push(lca)
}

func (s *section4Solver) collapse(start, lca int) {
	curr := s.findBase(start)
	for curr != lca {
		s.base[curr] = lca
		s.push(curr) // Ensure absorbed nodes are scanned
		if s.pred[curr] != -1 {
			curr = s.findBase(s.pred[curr])
		} else {
			break
		}
	}
}

// findLCA finds the Least Common Ancestor in the alternating tree.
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

// constructPath returns the path of tree bases from C1 to target.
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

type Leaf struct {
	g, l int // group, leaf
}
type Query struct {
	a, b Leaf
}

type Graph struct {
	n     int
	d     int // guaranteed d-regular
	edges [][]int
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


func kFactor(graph Graph, k int) *FlowGraph {
	f := kFactorGenGraph(graph, k)
	max_flow = f.Dinic()

	
}

func kFactorGenGraph(graph Graph, k int) {
	p := graph.d / k
	func s(i int) int {
		return i
	}
	func t(i int) int {
		return graph.n + i
	}
	func S(i int) int {
		return 2*graph.n + i
	}
	func T(i int) int {
		return 2*graph.n + p + i
	}
	SS := 2*graph.n + 2*p
	TT := 2*graph.n + 2*p + 1
	f := NewFlowGraph(TT+1, SS, TT)
	for i := range graph.n {
		for _, v := range graph.edges[i] {
			f.AddEdge(s(i), t(v), 1)
		}
	}
	for i := range p {
		f.AddEdge(SS, S(i), n*k)
		f.AddEdge(T(i), TT, n*k)
		for j := range graph.n {
			f.AddEdge(S(i), s(j), k)
			f.AddEdge(t(j), T(i), k)
		}
	}
	return f
}

type FlowEdge struct {
	to   int // The destination vertex
	cap  int // Capacity
	flow int // Current flow
	rev  int // Index of the reverse edge in edges[to]
}
type FlowGraph struct {
	n, s, t int
	edges [][]FlowEdge
	level []int // Level graph for BFS
	ptr   []int // Pointer to next edge to explore (optimization)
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

// adds a directed edge
func (g *FlowGraph) AddEdge(u, v, c int) {
	for i := range g.edges[u] {
		if g.edges[u][i].to == v {
			g.edges[u][i].cap += c
			return
		}
	}

	forward := FlowEdge{
		to:   v,
		cap:  c,
		flow: 0,
		rev:  len(g.edges[v]), // It will be at the end of v's list
	}
	backward := FlowEdge{
		to:   u,
		cap:  0, // Residual capacity starts at 0
		flow: 0,
		rev:  len(g.edges[u]), // It will be at the end of u's list
	}

	g.edges[u] = append(g.edges[u], forward)
	g.edges[v] = append(g.edges[v], backward)
}

// Dinic omitted but already implemented

// bfs builds the level graph by calculating the shortest distance from s
func (g *FlowGraph) bfs(s, t int) bool {
	for i := range g.level {
		g.level[i] = -1
	}
	g.level[s] = 0
	queue := []int{s}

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
	return g.level[t] != -1
}

// dfs finds blocking flow in the level graph
func (g *FlowGraph) dfs(u, t, pushed int) int {
	if pushed == 0 || u == t {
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

		pushedFlow := g.dfs(e.to, t, tr)
		if pushedFlow == 0 {
			continue
		}

		e.flow += pushedFlow
		g.edges[e.to][e.rev].flow -= pushedFlow
		return pushedFlow
	}
	return 0
}

// Dinic computes the maximum flow from s to t
func (g *FlowGraph) Dinic() int {
	maxFlow := 0
	for g.bfs(g.s, g.t) {
		// Reset current edge pointers
		for i := range g.ptr {
			g.ptr[i] = 0
		}
		
		for {
			pushed := g.dfs(g.s, g.t, 1<<30)
			if pushed == 0 {
				break
			}
			maxFlow += pushed
		}
	}
	return maxFlow
}
