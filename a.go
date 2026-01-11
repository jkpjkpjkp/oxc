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

type Query struct {
	a [2]int
	b [2]int
}

type Graph struct {
	n     int
	k     int // guaranteed k-regular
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
			q.a[0]*L+q.a[1],
			q.b[0]*L+q.b[1],
		)
	}

	// into regular graph
	var deficits []int
	for i := range N*L {
		for range graph.k-len(graph.edges[i]) {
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
    
}