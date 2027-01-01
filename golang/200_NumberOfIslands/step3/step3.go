package step3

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

func sinkIsland(grid [][]byte, row, col int) {
	queue := [][2]int{{row, col}}
	grid[row][col] = '0'
	directions := [][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	for 0 < len(queue) {
		current := queue[0]
		queue = queue[1:]
		currentRow, currentCol := current[0], current[1]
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
