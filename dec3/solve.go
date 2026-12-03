package main

import( 
  "os"
  "bufio"
  "fmt"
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
