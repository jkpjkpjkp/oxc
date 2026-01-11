package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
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