package dfs

const land = 1

func maxAreaOfIsland(grid [][]int) int {
	visited := make([][]bool, len(grid))
	for row := range grid {
		visited[row] = make([]bool, len(grid[row]))
	}

	maxArea := 0
	for row := range grid {
		for col := range grid[row] {
			maxArea = max(maxArea, calculateArea(grid, visited, row, col))
		}
	}
	return maxArea
}

// calculateArea は (row, col) から到達できる未訪問の陸地の数を返す。
// 範囲外・海・訪問済みのマスなら 0 を返す。
func calculateArea(grid [][]int, visited [][]bool, row, col int) int {
	if !(0 <= row && row < len(grid) && 0 <= col && col < len(grid[row])) {
		return 0
	}
	if visited[row][col] || grid[row][col] != land {
		return 0
	}
	visited[row][col] = true
	return 1 +
		calculateArea(grid, visited, row+1, col) +
		calculateArea(grid, visited, row, col+1) +
		calculateArea(grid, visited, row-1, col) +
		calculateArea(grid, visited, row, col-1)
}
