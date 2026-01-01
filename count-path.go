package main

import "fmt"

const showExpectedResult = false
const showHints = false

type Maze struct {
	values        [][]int
	computedPaths map[string]int
	rows, cols    int
}

func NewMaze(vals [][]int) *Maze {
	m := &Maze{
		values:        vals,
		computedPaths: make(map[string]int),
	}
	m.rows = len(vals)
	if m.rows > 0 {
		m.cols = len(vals[0])
	}
	return m
}

func (m *Maze) GetCost(row, col int) int {
	return m.values[row][col]
}

func (m *Maze) IsDestination(row, col int) bool {
	return row == (m.rows-1) && col == (m.cols-1)
}

func (m *Maze) IsLastRow(row int) bool {
	return row == (m.rows - 1)
}

func (m *Maze) IsLastCol(col int) bool {
	return col == (m.cols - 1)
}

func (m *Maze) getKey(row, col, cost int) string {
	return fmt.Sprintf("%d-%d-%d", row, col, cost)
}

func (m *Maze) SetPathCount(row, col, cost, value int) {
	key := m.getKey(row, col, cost)
	m.computedPaths[key] = value
}

func (m *Maze) GetPathCount(row, col, cost int) (int, bool) {
	key := m.getKey(row, col, cost)
	val, ok := m.computedPaths[key]
	return val, ok
}

// Main function to implement
func countPaths(maze *Maze, row int, col int, cost int) int {
	// Base cases
	if row >= maze.rows || col >= maze.cols {
		return 0 // out of bounds
	}

	currentCost := maze.GetCost(row, col)

	if currentCost > cost {
		return 0 // exceeded allowed cost
	}

	if maze.IsDestination(row, col) {
		if currentCost == cost {
			return 1 // reached destination with exact cost
		}
		return 0 // reached destination but cost doesn't match
	}

	// Check memoization
	if val, found := maze.GetPathCount(row, col, cost); found {
		return val
	}

	remainingCost := cost - currentCost

	// Can only move right or down
	pathsFromRight := 0
	if col+1 < maze.cols {
		pathsFromRight = countPaths(maze, row, col+1, remainingCost)
	}

	pathsFromDown := 0
	if row+1 < maze.rows {
		pathsFromDown = countPaths(maze, row+1, col, remainingCost)
	}

	totalPaths := pathsFromRight + pathsFromDown

	// Memoize result
	maze.SetPathCount(row, col, cost, totalPaths)

	return totalPaths
}

func main() {
	cost := 8
	maze := NewMaze([][]int{
		{1, 2, 1},
		{6, 1, 1},
		{4, 3, 3},
	})

	learnerResult := countPaths(maze, 0, 0, cost)
	fmt.Printf("Return: %d\n", learnerResult) // Should print 2
}