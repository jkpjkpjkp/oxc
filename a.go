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

func mian(N, S, L, M, K, P int) {
	var Q int
	fmt.Scan(&Q)
	queries := make([]Query, Q)
	for i := range Q {
		fmt.Scan(&queries[i].a.g, &queries[i].a.l, &queries[i].b.g, &queries[i].b.l)
	}

	if M/P*K/L < S {
		// TODO: split leaf into pseudo leafs
	}
	graph := NewGraph(N * L, M/P*K/L)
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
    

}

func kFactor(graph Graph, k int) {
	
}

type FlowEdge struct {
	v, c int
	back *FlowEdge
}
type FlowGraph struct {
	n     int
	edges [][]FlowEdge
}

func (g *FlowGraph) AddEdge(u, v, c int) {
	edge := FlowEdge{
		v: v,
		c: c,
	}
	back := FlowEdge{
		v: u,
		c: 0,
	}
	edge.back = &back
	back.back = &edge
	g.edges[u] = append(g.edges[u], edge)
	g.edges[v] = append(g.edges[v], back)
}

func dinic(g *FlowGraph, s, t int) int {
	// TODO: implement
	return 0
}
