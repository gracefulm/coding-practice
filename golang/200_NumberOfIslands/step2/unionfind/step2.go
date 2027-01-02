package unionfind

type UnionFind struct {
	parent []int
	size   []int
}

func NewUnionFind(n int) *UnionFind {
	uf := &UnionFind{
		parent: make([]int, n),
		size:   make([]int, n),
	}
	for i := range uf.parent {
		uf.parent[i] = i
		uf.size[i] = 1
	}
	return uf
}

func (uf *UnionFind) Find(x int) int {
	for uf.parent[x] != x {
		// 自分自身が親でないなら、木を浅くして経路を半減しつつ親を探す
		uf.parent[x] = uf.parent[uf.parent[x]]
		x = uf.parent[x]
	}
	return x
}

// 別グループを併合できたときだけ true を返す
func (uf *UnionFind) Union(a, b int) bool {
	ra, rb := uf.Find(a), uf.Find(b)
	if ra == rb {
		return false
	}
	if uf.size[ra] < uf.size[rb] {
		ra, rb = rb, ra
	}
	uf.parent[rb] = ra
	uf.size[ra] += uf.size[rb]
	return true
}

func numIslands(grid [][]byte) int {
	numRows, numCols := len(grid), len(grid[0])
	uf := NewUnionFind(numRows * numCols)
	count := 0
	for row := range numRows {
		for col := range grid[row] {
			if grid[row][col] != '1' {
				continue
			}
			count++
			id := row*numCols + col
			// 上と左は相手側から見てもらえるので、下と右だけをチェックする
			if row+1 < numRows && grid[row+1][col] == '1' && uf.Union(id, id+numCols) {
				count--
			}
			if col+1 < numCols && grid[row][col+1] == '1' && uf.Union(id, id+1) {
				count--
			}
		}
	}
	return count
}
