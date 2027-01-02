package step1

func maxAreaOfIsland(grid [][]int) int {
	visited := make([][]bool, len(grid))
	for row := range grid {
		visited[row] = make([]bool, len(grid[row]))
	}
	maxSize := 0
	for row := range grid {
		for col := range grid[row] {
			if !visited[row][col] && grid[row][col] == 1 {
				size := resolveSizeOfIsland(grid, visited, row, col)
				if maxSize < size {
					maxSize = size
				}
			}
		}
	}
	return maxSize
}

func resolveSizeOfIsland(grid [][]int, visited [][]bool, row, col int) int {
	visited[row][col] = true
	size := 1
	queue := [][2]int{{row, col}}
	directions := [][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		currentRow, currentCol := current[0], current[1]
		for _, d := range directions {
			nextRow, nextCol := currentRow+d[0], currentCol+d[1]
			if !(0 <= nextRow && nextRow < len(grid) && 0 <= nextCol && nextCol < len(grid[nextRow])) {
				continue
			}
			if visited[nextRow][nextCol] || grid[nextRow][nextCol] != 1 {
				continue
			}
			size++
			visited[nextRow][nextCol] = true
			queue = append(queue, [2]int{nextRow, nextCol})
		}
	}
	return size
}
