package unionfind

const land = 1

func maxAreaOfIsland(grid [][]int) int {
	numRows, numCols := len(grid), len(grid[0])
	islands := newUnionFind(numRows * numCols)

	maxArea := 0
	for row := range grid {
		for col := range grid[row] {
			if grid[row][col] != land {
				continue
			}
			index := row*numCols + col
			// 左上から順に見るので、上と左だけ調べれば隣接する陸地の組をすべて網羅できる。
			if row > 0 && grid[row-1][col] == land {
				islands.union(index, index-numCols)
			}
			if col > 0 && grid[row][col-1] == land {
				islands.union(index, index-1)
			}
			maxArea = max(maxArea, islands.size(index))
		}
	}
	return maxArea
}

type unionFind struct {
	parents []int
	// sizes[i] は i が根のときだけ、その集合の要素数を表す。
	sizes []int
}

func newUnionFind(n int) *unionFind {
	parents := make([]int, n)
	sizes := make([]int, n)
	for i := range n {
		parents[i] = i
		sizes[i] = 1
	}
	return &unionFind{parents: parents, sizes: sizes}
}

func (u *unionFind) find(x int) int {
	if u.parents[x] != x {
		u.parents[x] = u.find(u.parents[x])
	}
	return u.parents[x]
}

func (u *unionFind) union(x, y int) {
	rootX, rootY := u.find(x), u.find(y)
	if rootX == rootY {
		return
	}
	if u.sizes[rootX] < u.sizes[rootY] {
		rootX, rootY = rootY, rootX
	}
	u.parents[rootY] = rootX
	u.sizes[rootX] += u.sizes[rootY]
}

func (u *unionFind) size(x int) int {
	return u.sizes[u.find(x)]
}
