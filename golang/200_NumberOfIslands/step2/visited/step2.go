package visited

func numIslands(grid [][]byte) int {
	count := 0
	visited := make([][]bool, 0, len(grid))
	for i := range grid {
		visited = append(visited, make([]bool, len(grid[i])))
	}
	for row := range grid {
		for col := range grid[row] {
			if visited[row][col] || grid[row][col] != '1' {
				continue
			}
			count++
			markIsland(grid, visited, row, col)
		}
	}
	return count
}

func markIsland(grid [][]byte, visited [][]bool, row, col int) {
	directions := [][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	queue := [][2]int{{row, col}}
	visited[row][col] = true
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		currentRow, currentCol := current[0], current[1]
		for _, d := range directions {
			newRow, newCol := currentRow+d[0], currentCol+d[1]
			if !(0 <= newRow && newRow < len(grid) && 0 <= newCol && newCol < len(grid[newRow])) {
				continue
			}
			if visited[newRow][newCol] || grid[newRow][newCol] != '1' {
				continue
			}
			visited[newRow][newCol] = true
			queue = append(queue, [2]int{newRow, newCol})
		}
	}
}
