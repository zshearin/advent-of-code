package main

import( 
  "os"
  "fmt"
)

func checkRotations(x int, y int, grid [][]bool) int {
  return -1
}

func computeSquaresWithThisTopLeftCorner(x int, y int, grid [][]bool) int {
  count := 0 
  for i := 1; i < len(grid) - x ; i++ {
    if x+i >= len(grid) || y +i  >= len(grid) {
      continue
    }
    if grid[x+i][y] == true &&
        grid[x][y+i] == true  &&
        grid[x+i][y+i] == true {
      count = count +1
    }
     
  }  
  return count 
}


func main() {
  grid, err := buildArrayOfArraysFromInput("input.txt")
  if err != nil {
    fmt.Fprintln(os.Stderr, err)
    return
  }

  total := 0
  
  // -1 on length because last row and column can't have a square that's top left corner starts there
  for i := 0; i < len(grid)-1; i++ {
    inner := grid[i]
    for j := 0; j < len(inner)-1; j++ {
      if grid[i][j] == true {
        countForHere := computeSquaresWithThisTopLeftCorner(i,j,grid)
        total = total + countForHere
      }
    } 
  }

  fmt.Println(total)
}
