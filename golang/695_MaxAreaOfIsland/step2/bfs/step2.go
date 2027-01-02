package bfs

const land = 1

var directions = [...][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

func maxAreaOfIsland(grid [][]int) int {
	visited := make([][]bool, len(grid))
	for row := range grid {
		visited[row] = make([]bool, len(grid[row]))
	}

	maxArea := 0
	for row := range grid {
		for col := range grid[row] {
			if visited[row][col] || grid[row][col] != land {
				continue
			}
			maxArea = max(maxArea, calculateArea(grid, visited, row, col))
		}
	}
	return maxArea
}

// calculateArea は (row, col) を含む島の面積を返す。
// 数えた陸地は visited に記録する。
func calculateArea(grid [][]int, visited [][]bool, row, col int) int {
	area := 1
	visited[row][col] = true
	queue := [][2]int{{row, col}}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, d := range directions {
			nextRow, nextCol := current[0]+d[0], current[1]+d[1]
			if !(0 <= nextRow && nextRow < len(grid) && 0 <= nextCol && nextCol < len(grid[nextRow])) {
				continue
			}
			if visited[nextRow][nextCol] || grid[nextRow][nextCol] != land {
				continue
			}
			area++
			visited[nextRow][nextCol] = true
			queue = append(queue, [2]int{nextRow, nextCol})
		}
	}
	return area
}
