package redundant_connection

// Time O(N * a(N)), where α is the Inverse Ackermann function, since both Path Compression and Union by rank, making
// the amortized cost per operation nearly O(1). Practically, this is O(N).
// Space O(N), since the parents and rank array

func findRedundantConnection(edges [][]int) []int {
	parents, rank := make([]int, len(edges)+1), make([]int, len(edges)+1)
	for i := range parents {
		parents[i] = i
		rank[i] = 1
	}

	var find func(int) int

	find = func(vertex int) int {
		if parents[vertex] != vertex {
			parents[vertex] = find(parents[vertex])
		}

		return parents[vertex]
	}

	union := func(parent, child int) bool {
		parent1, parent2 := find(parent), find(child)

		if parent1 == parent2 {
			return false
		}

		if rank[parent1] > rank[parent2] {
			parents[parent2] = parent1
			rank[parent1] += rank[parent2]
		} else {
			parents[parent1] = parent2
			rank[parent2] += rank[parent1]
		}

		return true
	}

	for i := range edges {
		if !union(edges[i][0], edges[i][1]) {
			return edges[i]
		}
	}

	return nil
}
