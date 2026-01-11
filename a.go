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


//
//  -- regular bipartite graph coloring --
//


