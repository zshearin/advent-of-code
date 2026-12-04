package main

import (
	"bufio"
	"fmt"
	"os"
)

func buildArrayOfArraysFromInput(path string) ([][]bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var grid [][]bool
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		row := make([]bool, len(line))
		for col := 0; col < len(line); col++ {
			switch line[col] {
			case '#':
				row[col] = true
			case '.':
				row[col] = false
			default:
				return nil, fmt.Errorf("invalid char at index: %d %d", len(grid)+1, col+1)
			}
		}
		grid = append(grid, row)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return grid, nil
}
