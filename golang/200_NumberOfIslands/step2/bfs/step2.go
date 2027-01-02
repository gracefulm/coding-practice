package bfs

// numIslands は、縦横に連結している「1」の塊の数を数えて返します。
// NOTE: 引数の gird には破壊的変更をします。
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
// BFS(Breadth-First Search) を使用します。
func sinkIsland(grid [][]byte, row, col int) {
	directions := [][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	grid[row][col] = '0'
	queue := [][2]int{{row, col}}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		currentRow := current[0]
		currentCol := current[1]
		for _, d := range directions {
			nextRow, nextCol := currentRow+d[0], currentCol+d[1]
			if !(0 <= nextRow && nextRow < len(grid) && 0 <= nextCol && nextCol < len(grid[nextRow])) {
				continue
			}
			if grid[nextRow][nextCol] != '1' {
				continue
			}
			grid[nextRow][nextCol] = '0'
			queue = append(queue, [2]int{nextRow, nextCol})
		}
	}
}
