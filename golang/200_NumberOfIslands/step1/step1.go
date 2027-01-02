package step1

// numIslands は、島の数を返します。
// 引数のgridに破壊的な変更を加えることに注意してください。
func numIslands(grid [][]byte) int {
	count := 0
	for row := range grid {
		for col := range grid[row] {
			if grid[row][col] == '1' {
				count++
				sinkIsland(grid, row, col)
			}
		}
	}
	return count
}

// sinkIsland は (row, col) とつながっている陸をすべて '0' にする。
// 一度数えた島を numIslands が二重に数えないようにするためです。
// DFS(Depth-First Search) を使用します。
func sinkIsland(grid [][]byte, row, col int) {
	if !(0 <= row && row < len(grid)) {
		return
	}
	if !(0 <= col && col < len(grid[row])) {
		return
	}
	if grid[row][col] != '1' {
		return
	}
	grid[row][col] = '0'
	sinkIsland(grid, row-1, col)
	sinkIsland(grid, row+1, col)
	sinkIsland(grid, row, col-1)
	sinkIsland(grid, row, col+1)
}
